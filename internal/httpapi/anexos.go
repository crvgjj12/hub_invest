package httpapi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/domain"
	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

const (
	maxAnexosPorLancamento = 3
	cotaAnexosBytes        = 50 * 1024 * 1024
	margemMultipartBytes   = 1 << 20
)

var (
	errLimiteAnexos = errors.New("limite de 3 anexos por lançamento atingido")
	errCotaAnexos   = errors.New("cota de 50 MB de anexos do usuário atingida")
)

// AnexoMeta representa os metadados de um anexo sem o conteúdo binário.
type AnexoMeta struct {
	ID          uuid.UUID
	ContentType string
	Size        int64
	CreatedAt   time.Time
}

// AnexoConteudo representa o anexo completo para download.
type AnexoConteudo struct {
	AnexoMeta
	Content []byte
}

// AnexoStore define a persistência de anexos (D116: hoje Postgres, amanhã Storage).
type AnexoStore interface {
	Listar(ctx context.Context, userID string, txID uuid.UUID) ([]AnexoMeta, error)
	Salvar(ctx context.Context, userID string, txID uuid.UUID, mime string, content []byte) (AnexoMeta, error)
	Baixar(ctx context.Context, userID string, txID, attID uuid.UUID) (AnexoConteudo, error)
	Apagar(ctx context.Context, userID string, txID, attID uuid.UUID) error
}

// PostgresAnexoStore implementa AnexoStore no Postgres com RLS via store.WithUser.
type PostgresAnexoStore struct {
	pool *pgxpool.Pool
}

// NovoPostgresAnexoStore cria o store de anexos no Postgres.
func NovoPostgresAnexoStore(pool *pgxpool.Pool) *PostgresAnexoStore {
	return &PostgresAnexoStore{pool: pool}
}

func (p *PostgresAnexoStore) Listar(ctx context.Context, userID string, txID uuid.UUID) ([]AnexoMeta, error) {
	var saida []AnexoMeta
	err := store.WithUser(ctx, p.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		if _, err := q.GetTransaction(ctx, txID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return app.ErrNaoEncontrado
			}
			return err
		}
		rows, err := q.ListarAnexos(ctx, txID)
		if err != nil {
			return err
		}
		saida = make([]AnexoMeta, 0, len(rows))
		for _, r := range rows {
			saida = append(saida, AnexoMeta{
				ID:          r.ID,
				ContentType: r.Mime,
				Size:        int64(r.SizeBytes),
				CreatedAt:   r.CreatedAt,
			})
		}
		return nil
	})
	return saida, err
}

func (p *PostgresAnexoStore) Salvar(ctx context.Context, userID string, txID uuid.UUID, mime string, content []byte) (AnexoMeta, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return AnexoMeta{}, fmt.Errorf("%w: user_id", app.ErrCampoInvalido)
	}
	sum := sha256.Sum256(content)
	hashHex := hex.EncodeToString(sum[:])

	var saida AnexoMeta
	err = store.WithUser(ctx, p.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		// Antes de qualquer leitura de limite; o lock cai no commit/rollback.
		if err := q.TravarAnexosDoUsuario(ctx, uid.String()); err != nil {
			return err
		}
		// Libera a cota antes de contar; upload recusado desfaz a purga.
		if _, err := q.PurgarAnexosDeExcluidos(ctx); err != nil {
			return err
		}
		if _, err := q.GetTransaction(ctx, txID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return app.ErrNaoEncontrado
			}
			return err
		}
		qtd, err := q.ContarAnexosDoLancamento(ctx, txID)
		if err != nil {
			return err
		}
		if qtd >= maxAnexosPorLancamento {
			return errLimiteAnexos
		}
		soma, err := q.SomaBytesDoUsuario(ctx)
		if err != nil {
			return err
		}
		if soma+int64(len(content)) > cotaAnexosBytes {
			return errCotaAnexos
		}
		row, err := q.InserirAnexo(ctx, sqldb.InserirAnexoParams{
			UserID:        uid,
			TransactionID: txID,
			Mime:          mime,
			SizeBytes:     int32(len(content)),
			Sha256:        hashHex,
			Content:       content,
		})
		if err != nil {
			return err
		}
		saida = AnexoMeta{
			ID:          row.ID,
			ContentType: row.Mime,
			Size:        int64(row.SizeBytes),
			CreatedAt:   row.CreatedAt,
		}
		return nil
	})
	return saida, err
}

func (p *PostgresAnexoStore) Baixar(ctx context.Context, userID string, txID, attID uuid.UUID) (AnexoConteudo, error) {
	var saida AnexoConteudo
	err := store.WithUser(ctx, p.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		if _, err := q.GetTransaction(ctx, txID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return app.ErrNaoEncontrado
			}
			return err
		}
		row, err := q.LerAnexo(ctx, attID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return app.ErrNaoEncontrado
			}
			return err
		}
		if row.TransactionID != txID {
			return app.ErrNaoEncontrado
		}
		saida = AnexoConteudo{
			AnexoMeta: AnexoMeta{
				ID:          row.ID,
				ContentType: row.Mime,
				Size:        int64(row.SizeBytes),
				CreatedAt:   row.CreatedAt,
			},
			Content: row.Content,
		}
		return nil
	})
	return saida, err
}

func (p *PostgresAnexoStore) Apagar(ctx context.Context, userID string, txID, attID uuid.UUID) error {
	return store.WithUser(ctx, p.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		if _, err := q.GetTransaction(ctx, txID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return app.ErrNaoEncontrado
			}
			return err
		}
		n, err := q.ApagarAnexo(ctx, sqldb.ApagarAnexoParams{
			ID:            attID,
			TransactionID: txID,
		})
		if err != nil {
			return err
		}
		if n == 0 {
			return app.ErrNaoEncontrado
		}
		return nil
	})
}

func extensaoAnexo(mime string) string {
	switch mime {
	case "application/pdf":
		return "pdf"
	case "image/jpeg":
		return "jpg"
	case "image/png":
		return "png"
	default:
		return "bin"
	}
}

func attachmentDeMeta(m AnexoMeta) Attachment {
	return Attachment{
		Id:          openapi_types.UUID(m.ID),
		Filename:    "comprovante." + extensaoAnexo(m.ContentType),
		ContentType: AttachmentContentType(m.ContentType),
		Size:        int(m.Size),
		CreatedAt:   m.CreatedAt,
	}
}

func responderErroAnexo(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, app.ErrNaoEncontrado):
		WriteError(w, http.StatusNotFound, "nao_encontrado", "recurso não encontrado")
	case errors.Is(err, errLimiteAnexos):
		WriteError(w, http.StatusUnprocessableEntity, "limite_anexos", "lançamento atingiu o limite de 3 anexos")
	case errors.Is(err, errCotaAnexos):
		WriteError(w, http.StatusUnprocessableEntity, "cota_anexos", "cota de 50 MB de anexos atingida")
	default:
		WriteError(w, http.StatusInternalServerError, "erro_interno", "erro interno do servidor")
	}
}

func (s *Server) ListTransactionAttachments(w http.ResponseWriter, r *http.Request, id Id) {
	if s.anexos == nil {
		notImplemented(w)
		return
	}
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "autenticação obrigatória")
		return
	}
	lista, err := s.anexos.Listar(r.Context(), userID, uuid.UUID(id))
	if err != nil {
		responderErroAnexo(w, err)
		return
	}
	items := make([]Attachment, 0, len(lista))
	for _, m := range lista {
		items = append(items, attachmentDeMeta(m))
	}
	writeJSON(w, http.StatusOK, AttachmentList{Items: items})
}

func (s *Server) UploadTransactionAttachment(w http.ResponseWriter, r *http.Request, id Id) {
	if s.anexos == nil {
		notImplemented(w)
		return
	}
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "autenticação obrigatória")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, domain.MaxAnexoBytes+margemMultipartBytes)
	mr, err := r.MultipartReader()
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			WriteError(w, http.StatusRequestEntityTooLarge, "arquivo_grande", "arquivo excede o limite de 5 MB")
			return
		}
		WriteError(w, http.StatusBadRequest, codigoCorpoInvalido, "requisição multipart inválida")
		return
	}

	var data []byte
	var achou bool
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				WriteError(w, http.StatusRequestEntityTooLarge, "arquivo_grande", "arquivo excede o limite de 5 MB")
				return
			}
			WriteError(w, http.StatusBadRequest, codigoCorpoInvalido, "erro ao ler arquivo multipart")
			return
		}
		if part.FormName() != "file" {
			_ = part.Close()
			continue
		}
		lido, err := io.ReadAll(io.LimitReader(part, domain.MaxAnexoBytes+1))
		_ = part.Close()
		if err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				WriteError(w, http.StatusRequestEntityTooLarge, "arquivo_grande", "arquivo excede o limite de 5 MB")
				return
			}
			WriteError(w, http.StatusBadRequest, codigoCorpoInvalido, "erro ao ler arquivo")
			return
		}
		data = lido
		achou = true
		break
	}
	if !achou {
		WriteError(w, http.StatusBadRequest, "campo_ausente", "campo file é obrigatório")
		return
	}
	if int64(len(data)) > domain.MaxAnexoBytes {
		WriteError(w, http.StatusRequestEntityTooLarge, "arquivo_grande", "arquivo excede o limite de 5 MB")
		return
	}

	mime, err := domain.TipoAnexo(data, int64(len(data)))
	if err != nil {
		WriteError(w, http.StatusUnprocessableEntity, "anexo_invalido", "arquivo deve ser PDF, JPEG ou PNG válido")
		return
	}

	meta, err := s.anexos.Salvar(r.Context(), userID, uuid.UUID(id), mime, data)
	if err != nil {
		responderErroAnexo(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, attachmentDeMeta(meta))
}

func (s *Server) GetTransactionAttachment(w http.ResponseWriter, r *http.Request, id Id, attId AttachmentId) {
	if s.anexos == nil {
		notImplemented(w)
		return
	}
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "autenticação obrigatória")
		return
	}
	anexo, err := s.anexos.Baixar(r.Context(), userID, uuid.UUID(id), uuid.UUID(attId))
	if err != nil {
		responderErroAnexo(w, err)
		return
	}
	w.Header().Set("Content-Type", anexo.ContentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="comprovante.%s"`, extensaoAnexo(anexo.ContentType)))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(anexo.Content)
}

func (s *Server) DeleteTransactionAttachment(w http.ResponseWriter, r *http.Request, id Id, attId AttachmentId) {
	if s.anexos == nil {
		notImplemented(w)
		return
	}
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "autenticação obrigatória")
		return
	}
	if err := s.anexos.Apagar(r.Context(), userID, uuid.UUID(id), uuid.UUID(attId)); err != nil {
		responderErroAnexo(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
