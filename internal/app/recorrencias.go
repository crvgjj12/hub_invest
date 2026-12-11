package app

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crvgjj12/hub_invest/internal/domain"
	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

// Recorrência (B07): uma regra que gera uma transação por competência.
//
// Cada ocorrência é uma linha de app.transactions com status `planned` e
// `recurrence_id` preenchido. Confirmar a ocorrência a passa para `posted`, sem
// criar outra linha. A geração é idempotente: o índice único
// (user_id, recurrence_id, competencia) é o alvo do ON CONFLICT.

// Recorrencia é a visão de recorrência usada pela API.
type Recorrencia struct {
	ID                uuid.UUID
	Kind              string
	Valor             int64
	DiaDoMes          int
	ContaID           *uuid.UUID
	CartaoID          *uuid.UUID
	CategoriaID       *uuid.UUID
	Descricao         *string
	InicioCompetencia string
	FimCompetencia    *string
	Ativa             bool
	CriadaEm          time.Time
	AtualizadaEm      time.Time
}

// RecorrenciaEntrada são os campos aceitos na criação.
type RecorrenciaEntrada struct {
	Kind              string
	Valor             int64
	DiaDoMes          int
	ContaID           *uuid.UUID
	CartaoID          *uuid.UUID
	CategoriaID       *uuid.UUID
	Descricao         *string
	InicioCompetencia string
	FimCompetencia    *string
}

// RecorrenciaEdicao são os campos aceitos na edição. Nil significa "não muda".
// Conta, cartão, tipo e início não são editáveis: mudá-los reescreveria o
// histórico da série.
type RecorrenciaEdicao struct {
	Ativa          *bool
	Valor          *int64
	DiaDoMes       *int
	CategoriaID    *uuid.UUID
	Descricao      *string
	FimCompetencia *string
}

// RecorrenciasService implementa os casos de uso de recorrência.
type RecorrenciasService struct {
	pool  *pgxpool.Pool
	agora func() time.Time
}

// NovoRecorrenciasService cria o serviço com o relógio do sistema.
func NovoRecorrenciasService(pool *pgxpool.Pool) *RecorrenciasService {
	return &RecorrenciasService{pool: pool, agora: time.Now}
}

// NovoRecorrenciasServiceComRelogio permite fixar "hoje" (testes).
func NovoRecorrenciasServiceComRelogio(pool *pgxpool.Pool, agora func() time.Time) *RecorrenciasService {
	return &RecorrenciasService{pool: pool, agora: agora}
}

// tipoParaKind traduz o tipo pedido na API para a natureza da transação gerada.
//
// Aceita as naturezas de transação: income, expense, refund e transfer. fixa e
// variavel NÃO são tipos de recorrência: são natureza de categoria (D51 A).
// Mandar uma delas aqui é erro de campo, com a indicação do lugar certo.
func tipoParaKind(tipo string) (domain.Kind, error) {
	switch domain.Kind(tipo) {
	case domain.KindIncome, domain.KindExpense, domain.KindRefund, domain.KindTransfer:
		return domain.Kind(tipo), nil
	case "fixa", "variavel":
		return "", fmt.Errorf("%w: %q é natureza da categoria, não tipo de recorrência", ErrCampoInvalido, tipo)
	}
	return "", fmt.Errorf("%w: tipo %q", ErrCampoInvalido, tipo)
}

// CriarRecorrencia valida, grava e já gera as ocorrências até o horizonte.
func (s *RecorrenciasService) CriarRecorrencia(ctx context.Context, userID string, in RecorrenciaEntrada) (*Recorrencia, error) {
	if _, err := uuid.Parse(userID); err != nil {
		return nil, fmt.Errorf("%w: user_id", ErrCampoInvalido)
	}
	kind, err := tipoParaKind(in.Kind)
	if err != nil {
		return nil, err
	}
	// Transferência precisa de conta de destino; o contrato da recorrência não tem.
	if kind == domain.KindTransfer {
		return nil, fmt.Errorf("%w: transferência não pode ser recorrente (não há conta de destino)", ErrRegraDeNegocio)
	}
	inicio, err := parseCompetencia(in.InicioCompetencia)
	if err != nil {
		return nil, fmt.Errorf("%w: início deve ser YYYY-MM", ErrCampoInvalido)
	}
	var fim *string
	if in.FimCompetencia != nil {
		if _, err := parseCompetencia(*in.FimCompetencia); err != nil {
			return nil, fmt.Errorf("%w: fim deve ser YYYY-MM", ErrCampoInvalido)
		}
		fim = in.FimCompetencia
	}

	regra := domain.Recurrence{
		Kind:     kind,
		Valor:    domain.Cents(in.Valor),
		Dia:      in.DiaDoMes,
		ContaID:  uuidTexto(in.ContaID),
		CartaoID: uuidTexto(in.CartaoID),
		Inicio:   inicio,
	}
	if fim != nil {
		c, _ := parseCompetencia(*fim)
		regra.Fim = c
	}
	if err := regra.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrRegraDeNegocio, err)
	}

	var saida *Recorrencia
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		linha, err := q.CriarRecorrencia(ctx, sqldb.CriarRecorrenciaParams{
			UserID:      uuid.MustParse(userID),
			AccountID:   uuidPgOpc(in.ContaID),
			CardID:      uuidPgOpc(in.CartaoID),
			CategoryID:  uuidPgOpc(in.CategoriaID),
			Kind:        string(kind),
			Amount:      in.Valor,
			Description: textoPg(in.Descricao),
			DayOfMonth:  int32(in.DiaDoMes),
			StartComp:   in.InicioCompetencia,
			EndComp:     textoPg(fim),
		})
		if err != nil {
			return classificarErroBanco(err, camposDeRecorrencia())
		}
		if _, err := s.gerar(ctx, q, linha, s.hoje()); err != nil {
			return err
		}
		r := recorrenciaDeLinha(linha)
		saida = &r
		return nil
	})
	if err != nil {
		return nil, err
	}
	return saida, nil
}

// ObterRecorrencia devolve uma recorrência do usuário.
func (s *RecorrenciasService) ObterRecorrencia(ctx context.Context, userID string, id uuid.UUID) (*Recorrencia, error) {
	var saida *Recorrencia
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		linha, err := sqldb.New(tx).ObterRecorrencia(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrado
		}
		if err != nil {
			return err
		}
		r := recorrenciaDeLinha(linha)
		saida = &r
		return nil
	})
	if err != nil {
		return nil, err
	}
	return saida, nil
}

// ListarRecorrencias devolve uma página, ordenada por (criada desc, id desc).
func (s *RecorrenciasService) ListarRecorrencias(ctx context.Context, userID string, pagina Pagina) ([]Recorrencia, *ProximoCursor, error) {
	if err := validarLimiteExplicito(pagina.Limite); err != nil {
		return nil, nil, err
	}
	limite := normalizarLimite(pagina.Limite)
	criada, cursorID, err := decodificarCursorRecorrencia(pagina.Cursor)
	if err != nil {
		return nil, nil, err
	}

	var linhas []sqldb.AppRecurrence
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		var err error
		linhas, err = sqldb.New(tx).ListarRecorrencias(ctx, sqldb.ListarRecorrenciasParams{
			CursorCriada: criada,
			CursorID:     cursorID,
			Limite:       int32(limite + 1), // uma a mais para saber se há próxima página
		})
		return err
	})
	if err != nil {
		return nil, nil, err
	}

	temMais := len(linhas) > limite
	if temMais {
		linhas = linhas[:limite]
	}
	out := make([]Recorrencia, 0, len(linhas))
	for _, l := range linhas {
		out = append(out, recorrenciaDeLinha(l))
	}
	prox := &ProximoCursor{TemMais: temMais}
	if temMais && len(out) > 0 {
		ultima := linhas[len(linhas)-1]
		prox.Cursor = codificarCursorRecorrencia(ultima.CreatedAt, ultima.ID)
	}
	return out, prox, nil
}

// EditarRecorrencia altera a regra e as ocorrências ainda `planned`. As `posted`
// não mudam.
func (s *RecorrenciasService) EditarRecorrencia(ctx context.Context, userID string, id uuid.UUID, in RecorrenciaEdicao) (*Recorrencia, error) {
	if in.FimCompetencia != nil {
		if _, err := parseCompetencia(*in.FimCompetencia); err != nil {
			return nil, fmt.Errorf("%w: fim deve ser YYYY-MM", ErrCampoInvalido)
		}
	}

	var saida *Recorrencia
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		atual, err := q.ObterRecorrenciaParaAtualizar(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrado
		}
		if err != nil {
			return err
		}

		// Valida a regra FINAL (atual + mudanças) antes de gravar.
		final, err := dominioDeLinha(atual)
		if err != nil {
			return err
		}
		if in.Valor != nil {
			final.Valor = domain.Cents(*in.Valor)
		}
		if in.DiaDoMes != nil {
			final.Dia = *in.DiaDoMes
		}
		if in.FimCompetencia != nil {
			c, _ := parseCompetencia(*in.FimCompetencia)
			final.Fim = c
		}
		if err := final.Validate(); err != nil {
			return fmt.Errorf("%w: %v", ErrRegraDeNegocio, err)
		}

		linha, err := q.AtualizarRecorrencia(ctx, sqldb.AtualizarRecorrenciaParams{
			ID:          id,
			Active:      pgBoolOpc(in.Ativa),
			Amount:      pgInt8Opc(in.Valor),
			DayOfMonth:  pgInt4Opc(in.DiaDoMes),
			Description: textoPg(in.Descricao),
			CategoryID:  uuidPgOpc(in.CategoriaID),
			EndComp:     textoPg(in.FimCompetencia),
		})
		if err != nil {
			return classificarErroBanco(err, camposDeRecorrencia())
		}

		if in.Valor != nil || in.Descricao != nil || in.CategoriaID != nil {
			if _, err := q.AtualizarOcorrenciasPlanejadas(ctx, sqldb.AtualizarOcorrenciasPlanejadasParams{
				Amount:       pgInt8Opc(in.Valor),
				Description:  textoPg(in.Descricao),
				CategoryID:   uuidPgOpc(in.CategoriaID),
				RecurrenceID: pgtype.UUID{Bytes: id, Valid: true},
			}); err != nil {
				return classificarErroBanco(err, camposDeRecorrencia())
			}
		}
		if in.DiaDoMes != nil {
			if _, err := q.AjustarDiaOcorrenciasPlanejadas(ctx, sqldb.AjustarDiaOcorrenciasPlanejadasParams{
				Dia:          int32(*in.DiaDoMes),
				RecurrenceID: pgtype.UUID{Bytes: id, Valid: true},
			}); err != nil {
				return err
			}
		}

		r := recorrenciaDeLinha(linha)
		saida = &r
		return nil
	})
	if err != nil {
		return nil, err
	}
	return saida, nil
}

// ExcluirRecorrencia marca a recorrência e as `planned` a partir de hoje com
// deleted_at. As `posted` ficam. Excluir não libera a competência: uma geração
// posterior não recria a ocorrência excluída.
func (s *RecorrenciasService) ExcluirRecorrencia(ctx context.Context, userID string, id uuid.UUID) error {
	return store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		n, err := q.ExcluirRecorrencia(ctx, id)
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNaoEncontrado
		}
		_, err = q.ExcluirOcorrenciasPlanejadasFuturas(ctx, sqldb.ExcluirOcorrenciasPlanejadasFuturasParams{
			RecurrenceID: pgtype.UUID{Bytes: id, Valid: true},
			Competencia:  s.hoje().String(),
		})
		return err
	})
}

// GerarOcorrencias gera as ocorrências que faltam até o horizonte. Pode ser
// chamada de novo sem efeito colateral: a geração repetida não cria duplicata
// nem altera ocorrência `posted`. Devolve quantas linhas foram criadas.
func (s *RecorrenciasService) GerarOcorrencias(ctx context.Context, userID string, id uuid.UUID) (int, error) {
	var criadas int
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		// Trava a recorrência: duas gerações simultâneas não leem o mesmo "depois".
		linha, err := q.ObterRecorrenciaParaAtualizar(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrado
		}
		if err != nil {
			return err
		}
		criadas, err = s.gerar(ctx, q, linha, s.hoje())
		return err
	})
	return criadas, err
}

// DefinirEncargos (recorrência) grava multa e juros que as ocorrências geradas
// DEPOIS da mudança herdam (R7). As já geradas não mudam.
func (s *RecorrenciasService) DefinirEncargos(ctx context.Context, userID string, id uuid.UUID, lateFeeBp, interestMonthBp int) error {
	if err := validarEncargos(lateFeeBp, interestMonthBp); err != nil {
		return err
	}
	return store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		n, err := sqldb.New(tx).SetRecurrenceCharges(ctx, sqldb.SetRecurrenceChargesParams{
			LateFeeBp:       int32(lateFeeBp),
			InterestMonthBp: int32(interestMonthBp),
			ID:              id,
		})
		if err != nil {
			return classificarErroBanco(err, camposDeRecorrencia())
		}
		if n == 0 {
			return ErrNaoEncontrado
		}
		return nil
	})
}

// gerar cria as ocorrências faltantes. Precisa rodar com a recorrência travada
// (FOR UPDATE) na mesma transação.
func (s *RecorrenciasService) gerar(ctx context.Context, q *sqldb.Queries, linha sqldb.AppRecurrence, hoje domain.Calendar) (int, error) {
	if !linha.Active {
		return 0, nil
	}
	regra, err := dominioDeLinha(linha)
	if err != nil {
		return 0, err
	}
	resumo, err := q.ResumoOcorrencias(ctx, pgtype.UUID{Bytes: linha.ID, Valid: true})
	if err != nil {
		return 0, err
	}
	var depois domain.Calendar
	if resumo.Ultima != "" {
		depois, err = parseCompetencia(resumo.Ultima)
		if err != nil {
			return 0, err
		}
	}
	competencias, err := regra.Competencias(hoje, depois, int(resumo.Total))
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrRegraDeNegocio, err)
	}

	criadas := 0
	for _, c := range competencias {
		dia, err := regra.DataDaCompetencia(c)
		if err != nil {
			return criadas, fmt.Errorf("%w: %v", ErrRegraDeNegocio, err)
		}
		n, err := q.InserirOcorrencia(ctx, sqldb.InserirOcorrenciaParams{
			UserID:       linha.UserID,
			AccountID:    linha.AccountID,
			CardID:       linha.CardID,
			CategoryID:   linha.CategoryID,
			RecurrenceID: pgtype.UUID{Bytes: linha.ID, Valid: true},
			Kind:         linha.Kind,
			Amount:       linha.Amount,
			Description:  linha.Description,
			OccurredOn:   time.Date(c.Year, c.Month, dia, 0, 0, 0, 0, time.UTC),
			Competencia:  c.String(),
			// R7: a ocorrência herda os encargos configurados agora na
			// recorrência; as já geradas ficam com os seus.
			LateFeeBp:       linha.LateFeeBp,
			InterestMonthBp: linha.InterestMonthBp,
		})
		if err != nil {
			return criadas, classificarErroBanco(err, camposDeRecorrencia())
		}
		criadas += int(n)
	}
	return criadas, nil
}

// ConfirmarOcorrencia passa a ocorrência da competência de `planned` para
// `posted`. Se já estiver `posted`, devolve a mesma transação. Competência sem
// ocorrência viva é não encontrada.
func (s *RecorrenciasService) ConfirmarOcorrencia(ctx context.Context, userID string, id uuid.UUID, competencia string) (*Transacao, error) {
	if !competenciaValida(competencia) {
		return nil, fmt.Errorf("%w: competência deve ser YYYY-MM", ErrCampoInvalido)
	}
	var saida *Transacao
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		if _, err := q.ObterRecorrencia(ctx, id); errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrado
		} else if err != nil {
			return err
		}
		chave := sqldb.ConfirmarOcorrenciaParams{
			RecurrenceID: pgtype.UUID{Bytes: id, Valid: true},
			Competencia:  competencia,
		}
		linha, err := q.ConfirmarOcorrencia(ctx, chave)
		if err == nil {
			saida = transacaoDeConfirmacao(linha)
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return classificarErroBanco(err, camposDeRecorrencia())
		}
		// Zero linhas: já estava `posted` (ou não existe). Lê a mesma transação.
		atual, err := q.ObterOcorrenciaPorCompetencia(ctx, sqldb.ObterOcorrenciaPorCompetenciaParams{
			RecurrenceID: chave.RecurrenceID,
			Competencia:  competencia,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrado
		}
		if err != nil {
			return err
		}
		saida = transacaoDeObter(atual)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return saida, nil
}

// hoje é a competência corrente, pelo relógio injetado.
func (s *RecorrenciasService) hoje() domain.Calendar {
	t := s.agora()
	return domain.Calendar{Year: t.Year(), Month: t.Month()}
}

// Cursor de recorrência: (criada, id), como o de transação, em base64 opaco.

func codificarCursorRecorrencia(criada time.Time, id uuid.UUID) string {
	bruto := criada.UTC().Format(time.RFC3339Nano) + "\x00" + id.String()
	return base64.RawURLEncoding.EncodeToString([]byte(bruto))
}

func decodificarCursorRecorrencia(cursor string) (pgtype.Timestamptz, pgtype.UUID, error) {
	if strings.TrimSpace(cursor) == "" {
		return pgtype.Timestamptz{}, pgtype.UUID{}, nil
	}
	bruto, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return pgtype.Timestamptz{}, pgtype.UUID{}, ErrCursorInvalido
	}
	partes := strings.SplitN(string(bruto), "\x00", 2)
	if len(partes) != 2 {
		return pgtype.Timestamptz{}, pgtype.UUID{}, ErrCursorInvalido
	}
	criada, err := time.Parse(time.RFC3339Nano, partes[0])
	if err != nil {
		return pgtype.Timestamptz{}, pgtype.UUID{}, ErrCursorInvalido
	}
	id, err := uuid.Parse(partes[1])
	if err != nil {
		return pgtype.Timestamptz{}, pgtype.UUID{}, ErrCursorInvalido
	}
	return pgtype.Timestamptz{Time: criada, Valid: true}, pgtype.UUID{Bytes: id, Valid: true}, nil
}

// parseCompetencia lê YYYY-MM para o calendário do domínio.
func parseCompetencia(s string) (domain.Calendar, error) {
	if !competenciaValida(s) {
		return domain.Calendar{}, ErrCampoInvalido
	}
	t, err := time.Parse("2006-01", s)
	if err != nil {
		return domain.Calendar{}, ErrCampoInvalido
	}
	return domain.Calendar{Year: t.Year(), Month: t.Month()}, nil
}

// dominioDeLinha reconstrói a regra do domínio a partir da linha gravada.
func dominioDeLinha(l sqldb.AppRecurrence) (domain.Recurrence, error) {
	inicio, err := parseCompetencia(l.StartComp)
	if err != nil {
		return domain.Recurrence{}, err
	}
	r := domain.Recurrence{
		Kind:     domain.Kind(l.Kind),
		Valor:    domain.Cents(l.Amount),
		Dia:      int(l.DayOfMonth),
		ContaID:  uuidTextoPg(l.AccountID),
		CartaoID: uuidTextoPg(l.CardID),
		Inicio:   inicio,
	}
	if l.EndComp.Valid {
		fim, err := parseCompetencia(l.EndComp.String)
		if err != nil {
			return domain.Recurrence{}, err
		}
		r.Fim = fim
	}
	return r, nil
}

// camposDeRecorrencia mapeia as referências da recorrência para os campos do
// contrato, pelo trecho do nome da constraint.
func camposDeRecorrencia() map[string]string {
	return map[string]string{
		"account":  "accountId",
		"card":     "cardId",
		"category": "categoryId",
	}
}

func recorrenciaDeLinha(l sqldb.AppRecurrence) Recorrencia {
	r := Recorrencia{
		ID:                l.ID,
		Kind:              l.Kind,
		Valor:             l.Amount,
		DiaDoMes:          int(l.DayOfMonth),
		ContaID:           uuidDePg(l.AccountID),
		CartaoID:          uuidDePg(l.CardID),
		CategoriaID:       uuidDePg(l.CategoryID),
		InicioCompetencia: l.StartComp,
		Ativa:             l.Active,
		CriadaEm:          l.CreatedAt,
		AtualizadaEm:      l.UpdatedAt,
	}
	if l.Description.Valid {
		d := l.Description.String
		r.Descricao = &d
	}
	if l.EndComp.Valid {
		f := l.EndComp.String
		r.FimCompetencia = &f
	}
	return r
}

func transacaoDeConfirmacao(l sqldb.ConfirmarOcorrenciaRow) *Transacao {
	return &Transacao{
		ID: l.ID, Tipo: l.Kind, Status: l.Status, Valor: l.Amount,
		Descricao: textoDePg(l.Description), Data: l.OccurredOn, Competencia: l.Competencia,
		ContaID: uuidDePg(l.AccountID), CartaoID: uuidDePg(l.CardID), CategoriaID: uuidDePg(l.CategoryID),
		ContaDestinoID: uuidDePg(l.TransferAccountID), FaturaID: uuidDePg(l.InvoiceID),
		EstornoDeID: uuidDePg(l.RefundOfID), RecorrenciaID: uuidDePg(l.RecurrenceID),
		PlanoParceladoID: uuidDePg(l.InstallmentPlanID),
		CriadaEm:         l.CreatedAt, AtualizadaEm: l.UpdatedAt,
	}
}

func transacaoDeObter(l sqldb.ObterOcorrenciaPorCompetenciaRow) *Transacao {
	return &Transacao{
		ID: l.ID, Tipo: l.Kind, Status: l.Status, Valor: l.Amount,
		Descricao: textoDePg(l.Description), Data: l.OccurredOn, Competencia: l.Competencia,
		ContaID: uuidDePg(l.AccountID), CartaoID: uuidDePg(l.CardID), CategoriaID: uuidDePg(l.CategoryID),
		ContaDestinoID: uuidDePg(l.TransferAccountID), FaturaID: uuidDePg(l.InvoiceID),
		EstornoDeID: uuidDePg(l.RefundOfID), RecorrenciaID: uuidDePg(l.RecurrenceID),
		PlanoParceladoID: uuidDePg(l.InstallmentPlanID),
		CriadaEm:         l.CreatedAt, AtualizadaEm: l.UpdatedAt,
	}
}

// Conversores pequenos entre ponteiros do serviço e os tipos do pgx.

func uuidPgOpc(u *uuid.UUID) pgtype.UUID {
	if u == nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *u, Valid: true}
}

func uuidTexto(u *uuid.UUID) string {
	if u == nil {
		return ""
	}
	return u.String()
}

func uuidTextoPg(u pgtype.UUID) string {
	if !u.Valid {
		return ""
	}
	return uuid.UUID(u.Bytes).String()
}

func uuidDePg(u pgtype.UUID) *uuid.UUID {
	if !u.Valid {
		return nil
	}
	id := uuid.UUID(u.Bytes)
	return &id
}

func textoDePg(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	s := t.String
	return &s
}

func pgInt8Opc(v *int64) pgtype.Int8 {
	if v == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *v, Valid: true}
}

func pgInt4Opc(v *int) pgtype.Int4 {
	if v == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: int32(*v), Valid: true}
}

func pgBoolOpc(v *bool) pgtype.Bool {
	if v == nil {
		return pgtype.Bool{}
	}
	return pgtype.Bool{Bool: *v, Valid: true}
}
