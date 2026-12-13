package app

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crvgjj12/hub_invest/internal/domain"
	"github.com/crvgjj12/hub_invest/internal/importacao/csv"
	"github.com/crvgjj12/hub_invest/internal/importacao/ofx"
	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

// LimiteExtratoBytes e o teto do contentText aceito na previa (contrato).
const LimiteExtratoBytes = 5_000_000

// LinhaPrevia e uma linha do extrato ja normalizada, com o resultado do dedupe.
type LinhaPrevia struct {
	Numero              int
	Data                time.Time
	Valor               domain.Cents
	Tipo                domain.Kind
	Descricao           string
	Fitid               string
	CategoriaID         *uuid.UUID
	CategoriaSugeridaID *uuid.UUID
	Duplicada           bool
	AvisoManual         bool
}

// PreviaImportacao devolve o que seria importado, sem gravar nada.
type PreviaImportacao struct {
	HashArquivo   string
	Formato       string
	Linhas        []LinhaPrevia
	Novas         int
	Duplicadas    int
	AvisosManuais int
}

// ItemConfirmacao e um lancamento escolhido pelo usuario na previa.
type ItemConfirmacao struct {
	Data         time.Time
	Valor        domain.Cents
	Tipo         domain.Kind
	Descricao    string
	Fitid        string
	CategoriaID  *uuid.UUID
	LembrarRegra bool
}

// EntradaPrevia e o pedido de previa.
type EntradaPrevia struct {
	AlvoTipo    string
	AlvoID      uuid.UUID
	Formato     string
	NomeArquivo string
	Conteudo    string
	PerfilID    *uuid.UUID
}

// EntradaConfirmacao e o pedido de confirmacao.
type EntradaConfirmacao struct {
	AlvoTipo    string
	AlvoID      uuid.UUID
	Formato     string
	NomeArquivo string
	PerfilID    *uuid.UUID
	Itens       []ItemConfirmacao
}

// LoteImportacao e um lote gravado (visao de aplicacao).
type LoteImportacao struct {
	ID                 uuid.UUID
	AlvoTipo           string
	AlvoID             uuid.UUID
	Formato            string
	NomeArquivo        string
	ContagemItens      int
	ContagemDuplicados int
	CriadoEm           time.Time
	DesfeitoEm         *time.Time
}

// ImportacaoLotesService implementa previa, confirmacao e undo de lotes (HX12-04).
type ImportacaoLotesService struct {
	pool *pgxpool.Pool
}

// NovoImportacaoLotesService cria o servico com o pool do banco.
func NovoImportacaoLotesService(pool *pgxpool.Pool) *ImportacaoLotesService {
	return &ImportacaoLotesService{pool: pool}
}

// linhaExtrato e o formato neutro dos dois parsers.
type linhaExtrato struct {
	Data        time.Time
	Valor       domain.Cents
	Tipo        domain.Kind
	Descricao   string
	Fitid       string
	CategoriaID *uuid.UUID
}

// Previa processa OFX/CSV e devolve as linhas com dedupe e aviso manual.
func (s *ImportacaoLotesService) Previa(ctx context.Context, userID string, in EntradaPrevia) (*PreviaImportacao, error) {
	if err := validarEntradaExtrato(in.AlvoTipo, in.Formato, in.NomeArquivo); err != nil {
		return nil, err
	}
	if len(in.Conteudo) > LimiteExtratoBytes {
		return nil, fmt.Errorf("%w: extrato maior que 5 MB", ErrCampoInvalido)
	}
	if in.Formato == "csv" && in.PerfilID == nil {
		return nil, fmt.Errorf("%w: perfilId obrigatorio para csv", ErrCampoInvalido)
	}
	origem := origemDoFormato(in.Formato)

	saida := &PreviaImportacao{HashArquivo: hashDoArquivo(in.Conteudo), Formato: in.Formato}
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		if _, err := validarAlvo(ctx, q, in.AlvoTipo, in.AlvoID); err != nil {
			return err
		}
		linhas, err := lerExtrato(ctx, q, in)
		if err != nil {
			return err
		}
		hashes := make([]string, 0, len(linhas))
		for _, l := range linhas {
			hashes = append(hashes, hashDoItem(in.Formato, in.AlvoID, l))
		}
		existentes, err := q.ExistemImportedItems(ctx, sqldb.ExistemImportedItemsParams{
			Origem: origem,
			Hashes: hashes,
		})
		if err != nil {
			return err
		}
		jaImportados := make(map[string]bool, len(existentes))
		for _, h := range existentes {
			jaImportados[h] = true
		}

		// HX12-06: regras do HX2 carregadas uma vez; cada linha recebe a
		// categoria sugerida. Sem regra, a sugestao fica nil (nao e' erro).
		regras, err := regrasAtivasTx(ctx, q)
		if err != nil {
			return err
		}

		saida.Linhas = make([]LinhaPrevia, 0, len(linhas))
		for i, l := range linhas {
			item := LinhaPrevia{
				Numero:      i + 1,
				Data:        l.Data,
				Valor:       l.Valor,
				Tipo:        l.Tipo,
				Descricao:   l.Descricao,
				CategoriaID: nil,
			}
			if regra, achou := domain.CasarRegra(l.Descricao, regras); achou {
				sugerida := regra.CategoriaID
				item.CategoriaSugeridaID = &sugerida
			}
			if l.Fitid != "" {
				fitid := l.Fitid
				item.Fitid = fitid
			}
			item.Duplicada = jaImportados[hashDoItem(in.Formato, in.AlvoID, l)]
			if item.Duplicada {
				saida.Duplicadas++
			} else {
				// Aviso nao bloqueante: manual parecido no mesmo alvo.
				conta, cartao := alvoColunas(in.AlvoTipo, in.AlvoID)
				item.AvisoManual, err = q.ExisteManualParecido(ctx, sqldb.ExisteManualParecidoParams{
					Valor:     int64(l.Valor),
					Data:      l.Data,
					AccountID: conta,
					CardID:    cartao,
				})
				if err != nil {
					return err
				}
				saida.Novas++
			}
			if item.AvisoManual {
				saida.AvisosManuais++
			}
			saida.Linhas = append(saida.Linhas, item)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return saida, nil
}

// Confirmar grava o lote e as transacoes em uma so transacao.
func (s *ImportacaoLotesService) Confirmar(ctx context.Context, userID string, in EntradaConfirmacao) (*LoteImportacao, error) {
	if err := validarEntradaExtrato(in.AlvoTipo, in.Formato, in.NomeArquivo); err != nil {
		return nil, err
	}
	if len(in.Itens) == 0 {
		return nil, fmt.Errorf("%w: informe ao menos um item", ErrCampoInvalido)
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("%w: user_id", ErrCampoInvalido)
	}
	nomes := make([]string, 0, len(in.Itens))
	itens := make([]linhaExtrato, 0, len(in.Itens))
	for _, it := range in.Itens {
		l, err := normalizarItemConfirmado(it)
		if err != nil {
			return nil, err
		}
		itens = append(itens, l)
	}
	_ = nomes

	var saida *LoteImportacao
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		cartaoDom, err := validarAlvo(ctx, q, in.AlvoTipo, in.AlvoID)
		if err != nil {
			return err
		}
		conta, cartao := alvoColunasPG(in.AlvoTipo, in.AlvoID)
		lote, err := q.CreateImportBatch(ctx, sqldb.CreateImportBatchParams{
			UserID:        uid,
			TargetKind:    in.AlvoTipo,
			AccountID:     conta,
			CardID:        cartao,
			Format:        in.Formato,
			FileName:      pgtype.Text{String: in.NomeArquivo, Valid: in.NomeArquivo != ""},
			ImportedCount: 0,
			SkippedCount:  0,
		})
		if err != nil {
			return classificarErroBanco(err, nil)
		}

		importados, pulados := 0, 0
		var inicio, fim time.Time
		for idx, l := range itens {
			if inicio.IsZero() || l.Data.Before(inicio) {
				inicio = l.Data
			}
			if fim.IsZero() || l.Data.After(fim) {
				fim = l.Data
			}
			hash := hashDoItem(in.Formato, in.AlvoID, l)
			item, err := q.InsertImportedItem(ctx, sqldb.InsertImportedItemParams{
				UserID:   uid,
				Origem:   origemDoFormato(in.Formato),
				ItemHash: hash,
				BatchID:  pgtype.UUID{Bytes: lote.ID, Valid: true},
			})
			if errors.Is(err, pgx.ErrNoRows) {
				pulados++
				continue
			}
			if err != nil {
				return classificarErroBanco(err, nil)
			}

			txID, err := criarTransacaoDoExtrato(ctx, q, uid, in.AlvoTipo, in.AlvoID, cartaoDom, l)
			if err != nil {
				return classificarErroBanco(err, camposDeTransacao())
			}
			if _, err := q.SetImportedItemTransacao(ctx, sqldb.SetImportedItemTransacaoParams{
				TransactionID: pgtype.UUID{Bytes: txID, Valid: true},
				ID:            item.ID,
				BatchID:       pgtype.UUID{Bytes: lote.ID, Valid: true},
			}); err != nil {
				return err
			}
			importados++

			// HX12-06: o usuario corrigiu/escolheu a categoria e pediu para
			// lembrar: vira regra do HX2 (o mesmo casamento da proxima previa).
			if it := in.Itens[idx]; it.LembrarRegra && l.CategoriaID != nil {
				padrao := padraoDeDescricao(l.Descricao)
				// HX12-06: o check da 00016 exige 3..80; padrao curto nao vira
				// regra (antes a importacao inteira era desfeita pelo banco).
				if n := len([]rune(padrao)); n >= 3 {
					if _, err := q.UpsertCategoryRule(ctx, sqldb.UpsertCategoryRuleParams{
						UserID:      uid,
						PatternNorm: padrao,
						CategoryID:  *l.CategoriaID,
					}); err != nil {
						return classificarErroBanco(err, nil)
					}
				}
			}
		}

		if _, err := q.UpdateImportBatchCounts(ctx, sqldb.UpdateImportBatchCountsParams{
			ImportedCount: int32(importados),
			SkippedCount:  int32(pulados),
			PeriodStart:   pgtype.Date{Time: inicio, Valid: !inicio.IsZero()},
			PeriodEnd:     pgtype.Date{Time: fim, Valid: !fim.IsZero()},
			ID:            lote.ID,
		}); err != nil {
			return err
		}
		atual, err := q.GetImportBatch(ctx, lote.ID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNaoEncontrado
			}
			return err
		}
		saida = loteDeBanco(atual)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return saida, nil
}

// ListarLotes devolve os lotes do usuario, mais novo primeiro.
func (s *ImportacaoLotesService) ListarLotes(ctx context.Context, userID string, pagina Pagina) ([]LoteImportacao, *ProximoCursor, error) {
	limite := normalizarLimite(pagina.Limite)
	if err := validarLimiteExplicito(pagina.Limite); err != nil {
		return nil, nil, err
	}
	criada, cursorID, err := decodificarCursorLote(pagina.Cursor)
	if err != nil {
		return nil, nil, err
	}
	var saida []LoteImportacao
	var proximo *ProximoCursor
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		linhas, err := sqldb.New(tx).ListImportBatches(ctx, sqldb.ListImportBatchesParams{
			IncluirDesfeitos: true,
			CursorCriada:     criada,
			CursorID:         cursorID,
			Limite:           int32(limite + 1),
		})
		if err != nil {
			return err
		}
		temMais := len(linhas) > limite
		if temMais {
			linhas = linhas[:limite]
		}
		saida = make([]LoteImportacao, 0, len(linhas))
		for _, l := range linhas {
			saida = append(saida, *loteDeBanco(l))
		}
		if temMais && len(linhas) > 0 {
			ultimo := linhas[len(linhas)-1]
			proximo = &ProximoCursor{
				Cursor:  codificarCursor(ultimo.CreatedAt.UTC().Format(time.RFC3339Nano), ultimo.ID),
				TemMais: true,
			}
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return saida, proximo, nil
}

// DesfazerLote marca o lote e remove so o que ele criou. Segunda chamada da 409.
func (s *ImportacaoLotesService) DesfazerLote(ctx context.Context, userID string, id uuid.UUID) (*LoteImportacao, error) {
	var saida *LoteImportacao
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		// Serializa dois undos do mesmo lote: o segundo espera este lock e ja'
		// enxerga undone_at (sem ele, os dois liam "nao desfeito" e corriam).
		if _, err := tx.Exec(ctx,
			"select id from app.import_batches where id = $1 for update", id); err != nil {
			return err
		}
		lote, err := q.GetImportBatch(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNaoEncontrado
			}
			return err
		}
		if lote.UndoneAt.Valid {
			return fmt.Errorf("%w: lote ja desfeito", ErrConflito)
		}
		if _, err := q.UndoImportBatch(ctx, id); err != nil {
			return err
		}
		if _, err := q.SoftDeleteTransactionsOfBatch(ctx, pgtype.UUID{Bytes: id, Valid: true}); err != nil {
			return err
		}
		if _, err := q.DeleteImportedItemsOfBatch(ctx, pgtype.UUID{Bytes: id, Valid: true}); err != nil {
			return err
		}
		atual, err := q.GetImportBatch(ctx, id)
		if err != nil {
			return err
		}
		saida = loteDeBanco(atual)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return saida, nil
}

func validarEntradaExtrato(alvoTipo, formato, nomeArquivo string) error {
	if alvoTipo != "account" && alvoTipo != "card" {
		return fmt.Errorf("%w: alvo deve ser account ou card", ErrCampoInvalido)
	}
	if formato != "ofx" && formato != "csv" {
		return fmt.Errorf("%w: formato deve ser ofx ou csv", ErrCampoInvalido)
	}
	if len(nomeArquivo) > 160 {
		// O contrato aceita 200, mas a 00015 limita a coluna file_name a 160.
		return fmt.Errorf("%w: nome do arquivo longo demais", ErrCampoInvalido)
	}
	return nil
}

func validarAlvo(ctx context.Context, q *sqldb.Queries, alvoTipo string, alvoID uuid.UUID) (*domain.Card, error) {
	if alvoTipo == "card" {
		c, err := q.GetCard(ctx, alvoID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrNaoEncontrado
			}
			return nil, err
		}
		return &domain.Card{ClosingDay: int(c.ClosingDay), DueDay: int(c.DueDay)}, nil
	}
	if _, err := q.GetAccount(ctx, alvoID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNaoEncontrado
		}
		return nil, err
	}
	return nil, nil
}

func lerExtrato(ctx context.Context, q *sqldb.Queries, in EntradaPrevia) ([]linhaExtrato, error) {
	if in.Formato == "csv" {
		perfil, err := q.GetImportProfile(ctx, *in.PerfilID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrNaoEncontrado
			}
			return nil, err
		}
		linhas, err := csv.Parse(perfilDoBanco(perfil), strings.NewReader(in.Conteudo))
		if err != nil {
			logarErroDeExtrato(err)
			return nil, erroDeExtrato(err)
		}
		saida := make([]linhaExtrato, 0, len(linhas))
		for _, l := range linhas {
			saida = append(saida, linhaExtrato{
				Data: l.Data, Valor: l.Valor, Tipo: l.Kind,
				Descricao: l.Descricao, Fitid: l.Fitid,
			})
		}
		return saida, nil
	}
	linhas, err := ofx.Parse(strings.NewReader(in.Conteudo))
	if err != nil {
		logarErroDeExtrato(err)
		return nil, erroDeExtrato(err)
	}
	saida := make([]linhaExtrato, 0, len(linhas))
	for _, l := range linhas {
		saida = append(saida, linhaExtrato{
			Data: l.Data, Valor: l.Valor, Tipo: l.Kind,
			Descricao: l.Descricao, Fitid: l.FITID,
		})
	}
	return saida, nil
}

func perfilDoBanco(p sqldb.GetImportProfileRow) csv.Perfil {
	perfil := csv.Perfil{
		Delimiter:  p.Delimiter,
		Encoding:   p.Encoding,
		DecimalSep: p.DecimalSep,
		SkipRows:   int(p.SkipRows),
	}
	if p.DateFormat.Valid {
		perfil.DateFormat = p.DateFormat.String
	}
	if p.DateNome.Valid {
		perfil.DateNome = p.DateNome.String
	}
	if p.DescNome.Valid {
		perfil.DescNome = p.DescNome.String
	}
	if p.AmountNome.Valid {
		perfil.AmountNome = p.AmountNome.String
	}
	if p.DebitNome.Valid {
		perfil.DebitNome = p.DebitNome.String
	}
	if p.CreditNome.Valid {
		perfil.CreditNome = p.CreditNome.String
	}
	if p.KindNome.Valid {
		perfil.KindNome = p.KindNome.String
	}
	if p.FitidNome.Valid {
		perfil.FitidNome = p.FitidNome.String
	}
	return perfil
}

// erroDeExtrato esconde o texto cru do parser: a mensagem pode citar uma linha
// do extrato (PII) e o R8 proibe eco de entrada.
func erroDeExtrato(err error) error {
	if errors.Is(err, io.EOF) {
		return fmt.Errorf("%w: extrato vazio", ErrCampoInvalido)
	}
	return fmt.Errorf("%w: extrato invalido", ErrCampoInvalido)
}

// logarErroDeExtrato registra so a causa fixa do parser (R8): o erro cru pode
// carregar o valor lido do extrato, entao nunca vai para o log.
func logarErroDeExtrato(err error) {
	causas := []struct {
		marca error
		nome  string
	}{
		{csv.ErrValor, "valor"},
		{csv.ErrData, "data"},
		{csv.ErrTipo, "tipo"},
		{csv.ErrCampos, "campos"},
		{csv.ErrColuna, "coluna"},
		{csv.ErrPerfil, "perfil"},
		{csv.ErrSemLinhas, "sem_linhas"},
		{csv.ErrTamanho, "tamanho"},
		{csv.ErrValorZerado, "valor_zerado"},
		{io.EOF, "vazio"},
	}
	causa := "desconhecida"
	for _, c := range causas {
		if errors.Is(err, c.marca) {
			causa = c.nome
			break
		}
	}
	slog.Warn("extrato recusado", slog.String("causa", causa))
}

func normalizarItemConfirmado(it ItemConfirmacao) (linhaExtrato, error) {
	valor := int64(it.Valor)
	tipo := string(it.Tipo)
	if valor < 0 {
		if tipo != "" && tipo != string(domain.KindExpense) {
			return linhaExtrato{}, fmt.Errorf("%w: valor negativo com tipo %q", ErrCampoInvalido, tipo)
		}
		tipo = string(domain.KindExpense)
		valor = -valor
	}
	if valor == 0 {
		return linhaExtrato{}, fmt.Errorf("%w: valor deve ser positivo", ErrCampoInvalido)
	}
	if tipo == "" {
		tipo = string(domain.KindIncome)
	}
	if tipo != string(domain.KindIncome) && tipo != string(domain.KindExpense) {
		return linhaExtrato{}, fmt.Errorf("%w: tipo %q", ErrCampoInvalido, tipo)
	}
	if it.Data.IsZero() || it.Data.Year() < 1900 {
		return linhaExtrato{}, fmt.Errorf("%w: data obrigatoria", ErrCampoInvalido)
	}
	return linhaExtrato{
		Data: it.Data, Valor: domain.Cents(valor), Tipo: domain.Kind(tipo),
		Descricao: it.Descricao, Fitid: strings.TrimSpace(it.Fitid),
		CategoriaID: it.CategoriaID,
	}, nil
}

func criarTransacaoDoExtrato(ctx context.Context, q *sqldb.Queries, uid uuid.UUID, alvoTipo string, alvoID uuid.UUID, cartaoDom *domain.Card, l linhaExtrato) (uuid.UUID, error) {
	conta, cartao := alvoColunasPG(alvoTipo, alvoID)
	comp := l.Data.Format("2006-01")
	var faturaID pgtype.UUID
	if alvoTipo == "card" && cartaoDom != nil {
		ref, err := domain.InvoiceFor(*cartaoDom, domain.Purchase{Date: l.Data})
		if err != nil {
			return uuid.Nil, fmt.Errorf("%w: %v", ErrRegraDeNegocio, err)
		}
		comp = ref.Competencia.String()
		fechamento, vencimento, err := datasDaFatura(*cartaoDom, ref.Competencia)
		if err != nil {
			return uuid.Nil, err
		}
		inv, err := q.UpsertInvoice(ctx, sqldb.UpsertInvoiceParams{
			UserID:      uid,
			CardID:      alvoID,
			Competencia: comp,
			ClosingDate: fechamento,
			DueDate:     vencimento,
		})
		if err != nil {
			return uuid.Nil, err
		}
		faturaID = pgtype.UUID{Bytes: inv.ID, Valid: true}
	}
	criada, err := q.CreateTransaction(ctx, sqldb.CreateTransactionParams{
		UserID:      uid,
		AccountID:   conta,
		CardID:      cartao,
		CategoryID:  uuidPg(l.CategoriaID),
		InvoiceID:   faturaID,
		Kind:        string(l.Tipo),
		Status:      "posted",
		Amount:      int64(l.Valor),
		Description: pgtype.Text{String: l.Descricao, Valid: l.Descricao != ""},
		OccurredOn:  l.Data,
		Competencia: comp,
	})
	if err != nil {
		return uuid.Nil, err
	}
	return criada.ID, nil
}

func alvoColunas(alvoTipo string, alvoID uuid.UUID) (uuid.UUID, uuid.UUID) {
	if alvoTipo == "card" {
		return uuid.Nil, alvoID
	}
	return alvoID, uuid.Nil
}

func alvoColunasPG(alvoTipo string, alvoID uuid.UUID) (pgtype.UUID, pgtype.UUID) {
	if alvoTipo == "card" {
		return pgtype.UUID{}, pgtype.UUID{Bytes: alvoID, Valid: true}
	}
	return pgtype.UUID{Bytes: alvoID, Valid: true}, pgtype.UUID{}
}

func origemDoFormato(formato string) string {
	if formato == "ofx" {
		return "ofx"
	}
	return "csv"
}

func hashDoArquivo(conteudo string) string {
	soma := sha256.Sum256([]byte(conteudo))
	return hex.EncodeToString(soma[:])
}

// hashDoItem segue o R4: OFX por FITID, CSV por SHA-256 do conteudo normalizado.
func hashDoItem(formato string, alvoID uuid.UUID, l linhaExtrato) string {
	if formato == "ofx" && l.Fitid != "" {
		return "ofx:" + alvoID.String() + ":" + l.Fitid
	}
	base := strings.Join([]string{
		alvoID.String(),
		l.Data.Format("2006-01-02"),
		strconv.FormatInt(int64(l.Valor), 10),
		normalizarDescricao(l.Descricao),
	}, "|")
	soma := sha256.Sum256([]byte(base))
	return "csv:" + hex.EncodeToString(soma[:])
}

func normalizarDescricao(descricao string) string {
	return strings.Join(strings.Fields(strings.ToLower(descricao)), " ")
}

func decodificarCursorLote(cursor string) (pgtype.Timestamptz, pgtype.UUID, error) {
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
	return pgtype.Timestamptz{Time: criada, Valid: true},
		pgtype.UUID{Bytes: id, Valid: true}, nil
}

func loteDeBanco(l sqldb.AppImportBatch) *LoteImportacao {
	saida := &LoteImportacao{
		ID:                 l.ID,
		AlvoTipo:           l.TargetKind,
		Formato:            l.Format,
		NomeArquivo:        l.FileName.String,
		ContagemItens:      int(l.ImportedCount),
		ContagemDuplicados: int(l.SkippedCount),
		CriadoEm:           l.CreatedAt,
	}
	if l.AccountID.Valid {
		saida.AlvoID = uuid.UUID(l.AccountID.Bytes)
	} else if l.CardID.Valid {
		saida.AlvoID = uuid.UUID(l.CardID.Bytes)
	}
	if l.UndoneAt.Valid {
		t := l.UndoneAt.Time
		saida.DesfeitoEm = &t
	}
	return saida
}
