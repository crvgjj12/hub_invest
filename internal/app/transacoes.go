package app

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crvgjj12/hub_invest/internal/domain"
	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

// ErroDeRegra indica violação de regra de negócio do domínio (não do formato).
var ErrRegraDeNegocio = errors.New("regra de negócio violada")

// Transacao é a visão de transação usada pela API.
type Transacao struct {
	ID               uuid.UUID
	Tipo             string
	Status           string
	Valor            int64
	Descricao        *string
	Data             time.Time
	Competencia      string
	ContaID          *uuid.UUID
	CartaoID         *uuid.UUID
	CategoriaID      *uuid.UUID
	ContaDestinoID   *uuid.UUID
	FaturaID         *uuid.UUID
	EstornoDeID      *uuid.UUID
	RecorrenciaID    *uuid.UUID
	PlanoParceladoID *uuid.UUID
	Observacao       *string
	Necessidade      *string
	CentroID         *uuid.UUID
	Tags             []string
	TagsDetalhe      []TagLancamento
	Divisao          []ParteDivisao
	// Cobrança (contas a pagar/receber). Zero = sem encargo; só a exportação
	// LGPD preenche na leitura.
	PagoEm         *time.Time
	AgendadaPara   *time.Time
	MultaBp        int
	JurosMesBp     int
	EncargosAtraso int64
	// ExcluidaEm: lixeira. Só a exportação LGPD preenche.
	ExcluidaEm   *time.Time
	CriadaEm     time.Time
	AtualizadaEm time.Time
}

// TagLancamento é uma tag ligada a um lançamento, com o id dela.
type TagLancamento struct {
	ID   uuid.UUID
	Nome string
}

// TransacaoEntrada são os campos aceitos na criação.
type TransacaoEntrada struct {
	Tipo           string
	Valor          int64
	Data           string
	Competencia    string
	Status         string
	Descricao      *string
	ContaID        *uuid.UUID
	CartaoID       *uuid.UUID
	CategoriaID    *uuid.UUID
	ContaDestinoID *uuid.UUID
	EstornoDeID    *uuid.UUID
	Observacao     *string
	Necessidade    *string
	CentroID       *uuid.UUID
	Tags           []string
	Divisao        []ParteDivisao
}

// TransacaoEdicao são os campos aceitos na edição.
type TransacaoEdicao struct {
	Valor       *int64
	Data        *string
	Competencia *string
	Status      *string
	Descricao   *string
	CategoriaID *uuid.UUID
	Observacao  *string
	Necessidade Opcional[string]
	CentroID    Opcional[uuid.UUID]
	Tags        *[]string
	Divisao     *[]ParteDivisao
}

// FiltrosTransacao são os filtros da listagem.
type FiltrosTransacao struct {
	Competencia *string
	ContaID     *uuid.UUID
	CartaoID    *uuid.UUID
	CategoriaID *uuid.UUID
	Status      *string
	Tipo        *string
}

// TransacoesService implementa os casos de uso de transações.
type TransacoesService struct {
	pool *pgxpool.Pool
}

// NovoTransacoesService cria o serviço.
func NovoTransacoesService(pool *pgxpool.Pool) *TransacoesService {
	return &TransacoesService{pool: pool}
}

// CriarTransacao valida com o domínio e grava.
//
// A validação usa `domain.Transaction`, que é a mesma regra usada pelo cálculo
// de saldo. Duas validações diferentes seriam duas verdades.
func (s *TransacoesService) CriarTransacao(ctx context.Context, userID string, in TransacaoEntrada) (*Transacao, error) {
	if err := validarEntradaTransacao(in); err != nil {
		return nil, err
	}

	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("%w: user_id", ErrCampoInvalido)
	}

	// Datas e competência.
	data, err := time.Parse("2006-01-02", in.Data)
	if err != nil {
		return nil, fmt.Errorf("%w: data deve ser YYYY-MM-DD", ErrCampoInvalido)
	}
	competencia := in.Competencia
	if competencia == "" {
		competencia = data.Format("2006-01")
	}

	status := in.Status
	if status == "" {
		status = "posted"
	}

	// Valida com o domínio: conta ou cartão, transferência com contas
	// distintas, estorno sem valor negativo.
	txDom := domain.Transaction{
		Kind:   domain.Kind(in.Tipo),
		Amount: domain.Cents(in.Valor),
		Status: domain.Status(status),
	}
	if in.ContaID != nil {
		txDom.AccountID = in.ContaID.String()
	}
	if in.CartaoID != nil {
		txDom.CardID = in.CartaoID.String()
	}
	if in.ContaDestinoID != nil {
		txDom.TransferAccountID = in.ContaDestinoID.String()
	}
	if err := txDom.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrRegraDeNegocio, err)
	}

	obsNorm, err := validarObservacao(in.Observacao)
	if err != nil {
		return nil, err
	}
	necNorm, err := validarNecessidadeApp(in.Necessidade)
	if err != nil {
		return nil, err
	}
	tagsNorm, err := normalizarTagsApp(in.Tags)
	if err != nil {
		return nil, err
	}
	if len(in.Divisao) > 0 {
		if err := validarDivisaoApp(in.Tipo, in.Valor, in.CategoriaID != nil, in.Divisao); err != nil {
			return nil, err
		}
	}

	var saida *Transacao
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)

		if err := validarCentroAtivo(ctx, q, in.CentroID); err != nil {
			return err
		}

		// Estorno não pode passar do valor original.
		//
		// A leitura do original usa `FOR UPDATE`: sem a trava, dois estornos
		// simultâneos leem o mesmo "já estornado" e a soma ultrapassa o
		// original. Com a trava, o segundo espera o primeiro commitar e lê o
		// valor atualizado. O `SomaEstornos` roda na mesma transação, então
		// enxerga o que o primeiro gravou.
		if in.EstornoDeID != nil {
			original, err := q.GetTransactionForUpdate(ctx, *in.EstornoDeID)
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return fmt.Errorf("%w: estorno de transação inexistente", ErrCampoInvalido)
				}
				return err
			}
			if original.Kind != "expense" && original.Kind != "income" {
				return fmt.Errorf("%w: só despesa ou receita pode ser estornada", ErrRegraDeNegocio)
			}
			jaEstornado, err := q.SomaEstornos(ctx, pgtype.UUID{Bytes: original.ID, Valid: true})
			if err != nil {
				return err
			}
			if jaEstornado+in.Valor > original.Amount {
				return fmt.Errorf("%w: estorno de %d passa do original já estornado (%d de %d)",
					ErrRegraDeNegocio, in.Valor, jaEstornado, original.Amount)
			}
		}

		// R4: só preenche quando o usuário não escolheu categoria. A regra
		// nunca troca uma escolha explícita. Com divisão, não aplica regra.
		if in.CategoriaID == nil && len(in.Divisao) == 0 && in.Descricao != nil && *in.Descricao != "" {
			categoria, err := aplicarRegraTx(ctx, q, *in.Descricao)
			if err != nil {
				return err
			}
			in.CategoriaID = categoria
		}

		l, err := q.CreateTransaction(ctx, sqldb.CreateTransactionParams{
			UserID:            uid,
			AccountID:         uuidPg(in.ContaID),
			CardID:            uuidPg(in.CartaoID),
			CategoryID:        uuidPg(in.CategoriaID),
			TransferAccountID: uuidPg(in.ContaDestinoID),
			RefundOfID:        uuidPg(in.EstornoDeID),
			Kind:              in.Tipo,
			Status:            status,
			Amount:            in.Valor,
			Description:       textoPg(in.Descricao),
			OccurredOn:        data,
			Competencia:       competencia,
		})
		if err != nil {
			return classificarErroBanco(err, camposDeTransacao())
		}
		t := transacaoDeCampos(
			l.ID, l.Kind, l.Status, l.Amount, l.Description, l.OccurredOn, l.Competencia,
			l.AccountID, l.CardID, l.CategoryID, l.TransferAccountID,
			l.InvoiceID, l.RefundOfID, l.RecurrenceID, l.InstallmentPlanID,
			l.CreatedAt, l.UpdatedAt,
		)
		if obsNorm != nil || necNorm != nil || in.CentroID != nil {
			if _, err := q.SetTransactionLancamentos(ctx, sqldb.SetTransactionLancamentosParams{
				ID:           l.ID,
				Notes:        textoPgLimpo(obsNorm),
				Necessity:    textoPgLimpo(necNorm),
				CostCenterID: uuidPg(in.CentroID),
			}); err != nil {
				return err
			}
		}
		if len(tagsNorm) > 0 {
			if err := gravarTagsTx(ctx, q, uid, l.ID, tagsNorm); err != nil {
				return err
			}
		}
		if len(in.Divisao) > 0 {
			if err := gravarSplitsTx(ctx, q, uid, l.ID, in.Divisao); err != nil {
				return err
			}
		}
		if err := completarLancamentos(ctx, q, []*Transacao{&t}); err != nil {
			return err
		}
		saida = &t
		return nil
	})
	return saida, err
}

// ObterTransacao devolve uma transação pelo id.
func (s *TransacoesService) ObterTransacao(ctx context.Context, userID string, id uuid.UUID) (*Transacao, error) {
	var saida *Transacao
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		l, err := q.GetTransaction(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNaoEncontrado
			}
			return err
		}
		t := transacaoDeCampos(
			l.ID, l.Kind, l.Status, l.Amount, l.Description, l.OccurredOn, l.Competencia,
			l.AccountID, l.CardID, l.CategoryID, l.TransferAccountID,
			l.InvoiceID, l.RefundOfID, l.RecurrenceID, l.InstallmentPlanID,
			l.CreatedAt, l.UpdatedAt,
		)
		if err := completarLancamentos(ctx, q, []*Transacao{&t}); err != nil {
			return err
		}
		saida = &t
		return nil
	})
	return saida, err
}

// ListarTransacoes devolve uma página de transações.
func (s *TransacoesService) ListarTransacoes(ctx context.Context, userID string, pagina Pagina, filtros FiltrosTransacao) ([]Transacao, *ProximoCursor, error) {
	if err := validarLimiteExplicito(pagina.Limite); err != nil {
		return nil, nil, err
	}
	limite := normalizarLimite(pagina.Limite)
	if limite < 0 || limite >= math.MaxInt32 {
		return nil, nil, fmt.Errorf("%w: limite de pagina fora da faixa", ErrRegraDeNegocio)
	}

	cursorData, cursorCriada, cursorID, err := decodificarCursorTransacao(pagina.Cursor)
	if err != nil {
		return nil, nil, err
	}

	params := sqldb.ListTransactionsParams{
		CursorData:   cursorData,
		CursorCriada: cursorCriada,
		CursorID:     cursorID,
		Competencia:  textoPg(filtros.Competencia),
		AccountID:    uuidPg(filtros.ContaID),
		CardID:       uuidPg(filtros.CartaoID),
		CategoryID:   uuidPg(filtros.CategoriaID),
		Status:       textoPg(filtros.Status),
		Kind:         textoPg(filtros.Tipo),
		Limite:       int32(limite) + 1,
	}

	var saida []Transacao
	var proximo *ProximoCursor
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		linhas, err := q.ListTransactions(ctx, params)
		if err != nil {
			return err
		}
		saida = make([]Transacao, 0, len(linhas))
		ptrs := make([]*Transacao, 0, len(linhas))
		for _, l := range linhas {
			saida = append(saida, transacaoDeCampos(
				l.ID, l.Kind, l.Status, l.Amount, l.Description, l.OccurredOn, l.Competencia,
				l.AccountID, l.CardID, l.CategoryID, l.TransferAccountID,
				l.InvoiceID, l.RefundOfID, l.RecurrenceID, l.InstallmentPlanID,
				l.CreatedAt, l.UpdatedAt,
			))
			ptrs = append(ptrs, &saida[len(saida)-1])
		}
		return completarLancamentos(ctx, q, ptrs)
	})
	if err != nil {
		return nil, nil, err
	}

	if len(saida) > limite {
		saida = saida[:limite]
		ultima := saida[len(saida)-1]
		proximo = &ProximoCursor{
			Cursor:  codificarCursorTransacao(ultima.Data, ultima.CriadaEm, ultima.ID),
			TemMais: true,
		}
	}
	return saida, proximo, nil
}

// EditarTransacao aplica só os campos enviados.
func (s *TransacoesService) EditarTransacao(ctx context.Context, userID string, id uuid.UUID, in TransacaoEdicao) (*Transacao, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("%w: user_id", ErrCampoInvalido)
	}

	obsNorm, err := validarObservacao(in.Observacao)
	if err != nil {
		return nil, err
	}
	if in.Necessidade.Presente {
		if _, err := validarNecessidadeApp(in.Necessidade.Valor); err != nil {
			return nil, err
		}
	}
	var tagsNorm []string
	if in.Tags != nil {
		tagsNorm, err = normalizarTagsApp(*in.Tags)
		if err != nil {
			return nil, err
		}
	}

	var saida *Transacao
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)

		atual, err := q.GetTransactionForUpdate(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNaoEncontrado
			}
			return err
		}

		splitsAtuais, err := q.ListTransactionSplits(ctx, id)
		if err != nil {
			return err
		}
		temDivisao := len(splitsAtuais) > 0

		if in.CategoriaID != nil && temDivisao {
			return errValidacao("divisao_soma_diferente", "splits", "não é possível definir categoria em lançamento dividido")
		}
		if in.Divisao != nil {
			novoValor := atual.Amount
			if in.Valor != nil {
				novoValor = *in.Valor
			}
			if err := validarDivisaoApp(atual.Kind, novoValor, in.CategoriaID != nil, *in.Divisao); err != nil {
				return err
			}
		} else if in.Valor != nil && *in.Valor != atual.Amount && temDivisao {
			return errValidacao("divisao_soma_diferente", "splits", "alteração de valor exige nova divisão")
		}

		if in.CentroID.Presente {
			if err := validarCentroAtivo(ctx, q, in.CentroID.Valor); err != nil {
				return err
			}
		}

		// R5: trocar a categoria registra a correção para sugerir uma regra.
		if in.CategoriaID != nil {
			antiga := ptrUUID(atual.CategoryID)
			if (antiga == nil || *antiga != *in.CategoriaID) && atual.Description.Valid {
				if padrao := padraoDeDescricao(atual.Description.String); len([]rune(padrao)) >= 3 {
					if _, err := q.UpsertCategoryCorrection(ctx, sqldb.UpsertCategoryCorrectionParams{
						UserID: uid, PatternNorm: padrao, ToCategoryID: *in.CategoriaID,
					}); err != nil {
						return err
					}
				}
			}
		}

		params := sqldb.UpdateTransactionParams{ID: id}
		if in.Valor != nil {
			if *in.Valor <= 0 {
				return fmt.Errorf("%w: valor deve ser positivo", ErrCampoInvalido)
			}
			params.Amount = pgtype.Int8{Int64: *in.Valor, Valid: true}
		}
		if in.Data != nil {
			d, err := time.Parse("2006-01-02", *in.Data)
			if err != nil {
				return fmt.Errorf("%w: data deve ser YYYY-MM-DD", ErrCampoInvalido)
			}
			params.OccurredOn = pgtype.Date{Time: d, Valid: true}
		}
		if in.Competencia != nil {
			params.Competencia = pgtype.Text{String: *in.Competencia, Valid: true}
		}
		if in.Status != nil {
			params.Status = pgtype.Text{String: *in.Status, Valid: true}
		}
		if in.Descricao != nil {
			params.Description = pgtype.Text{String: *in.Descricao, Valid: true}
		}
		if in.CategoriaID != nil {
			params.CategoryID = uuidPg(in.CategoriaID)
		}

		l, err := q.UpdateTransaction(ctx, params)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNaoEncontrado
			}
			return classificarErroBanco(err, camposDeTransacao())
		}

		if in.Observacao != nil || in.Necessidade.Presente || in.CentroID.Presente {
			campos, err := q.ListLancamentoCampos(ctx, []uuid.UUID{id})
			if err != nil {
				return err
			}
			var notesPg, necPg pgtype.Text
			var centroPg pgtype.UUID
			if len(campos) > 0 {
				notesPg = campos[0].Notes
				necPg = campos[0].Necessity
				centroPg = campos[0].CostCenterID
			}
			if in.Observacao != nil {
				notesPg = textoPgLimpo(obsNorm)
			}
			if in.Necessidade.Presente {
				necPg = textoPgLimpo(in.Necessidade.Valor)
			}
			if in.CentroID.Presente {
				centroPg = uuidPg(in.CentroID.Valor)
			}
			if _, err := q.SetTransactionLancamentos(ctx, sqldb.SetTransactionLancamentosParams{
				ID:           id,
				Notes:        notesPg,
				Necessity:    necPg,
				CostCenterID: centroPg,
			}); err != nil {
				return err
			}
		}
		if in.Tags != nil {
			if err := gravarTagsTx(ctx, q, uid, id, tagsNorm); err != nil {
				return err
			}
		}
		if in.Divisao != nil {
			if err := gravarSplitsTx(ctx, q, uid, id, *in.Divisao); err != nil {
				return err
			}
			l.CategoryID = pgtype.UUID{}
		}

		t := transacaoDeCampos(
			l.ID, l.Kind, l.Status, l.Amount, l.Description, l.OccurredOn, l.Competencia,
			l.AccountID, l.CardID, l.CategoryID, l.TransferAccountID,
			l.InvoiceID, l.RefundOfID, l.RecurrenceID, l.InstallmentPlanID,
			l.CreatedAt, l.UpdatedAt,
		)
		if err := completarLancamentos(ctx, q, []*Transacao{&t}); err != nil {
			return err
		}
		saida = &t
		return nil
	})
	return saida, err
}

// ExcluirTransacao faz soft delete.
func (s *TransacoesService) ExcluirTransacao(ctx context.Context, userID string, id uuid.UUID) error {
	return store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		n, err := sqldb.New(tx).SoftDeleteTransaction(ctx, id)
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNaoEncontrado
		}
		return nil
	})
}

// validarEntradaTransacao valida formato antes do domínio.
func validarEntradaTransacao(in TransacaoEntrada) error {
	switch in.Tipo {
	case "income", "expense", "refund", "transfer":
	default:
		return fmt.Errorf("%w: tipo %q", ErrCampoInvalido, in.Tipo)
	}
	if in.Valor <= 0 {
		return fmt.Errorf("%w: valor deve ser positivo", ErrCampoInvalido)
	}
	if in.Valor > limiarJSSeguro {
		return fmt.Errorf("%w: valor fora do inteiro seguro", ErrCampoInvalido)
	}
	if in.Data == "" {
		return fmt.Errorf("%w: data é obrigatória", ErrCampoInvalido)
	}
	if in.Competencia != "" && !competenciaValida(in.Competencia) {
		return fmt.Errorf("%w: competência deve ser YYYY-MM", ErrCampoInvalido)
	}
	if in.Status != "" && in.Status != "planned" && in.Status != "posted" {
		return fmt.Errorf("%w: status deve ser planned ou posted", ErrCampoInvalido)
	}
	return nil
}

func competenciaValida(s string) bool {
	if len(s) != 7 || s[4] != '-' {
		return false
	}
	for i, c := range s {
		if i == 4 {
			continue
		}
		if c < '0' || c > '9' {
			return false
		}
	}
	mes := s[5:]
	return mes >= "01" && mes <= "12"
}

func transacaoDeCampos(
	id uuid.UUID,
	kind, status string,
	amount int64,
	desc pgtype.Text,
	data time.Time,
	comp string,
	conta, cartao, categoria, destino, fatura, estorno, recorrencia, plano pgtype.UUID,
	criada, atualizada time.Time,
) Transacao {
	t := Transacao{
		ID:               id,
		Tipo:             kind,
		Status:           status,
		Valor:            amount,
		Descricao:        textoParaPtr(desc),
		Data:             data,
		Competencia:      comp,
		ContaID:          ptrUUID(conta),
		CartaoID:         ptrUUID(cartao),
		CategoriaID:      ptrUUID(categoria),
		ContaDestinoID:   ptrUUID(destino),
		FaturaID:         ptrUUID(fatura),
		EstornoDeID:      ptrUUID(estorno),
		RecorrenciaID:    ptrUUID(recorrencia),
		PlanoParceladoID: ptrUUID(plano),
		CriadaEm:         criada,
		AtualizadaEm:     atualizada,
	}
	return t
}

func uuidPg(id *uuid.UUID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *id, Valid: true}
}

func textoPg(s *string) pgtype.Text {
	if s == nil || *s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

func ptrUUID(p pgtype.UUID) *uuid.UUID {
	if !p.Valid {
		return nil
	}
	v := uuid.UUID(p.Bytes)
	return &v
}
