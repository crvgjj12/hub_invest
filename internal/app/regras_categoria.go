package app

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crvgjj12/hub_invest/internal/domain"
	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

// RegraCategoria é a visão de regra usada pela API (contrato CategoryRule).
type RegraCategoria struct {
	ID          uuid.UUID
	Padrao      string
	CategoriaID uuid.UUID
	CriadaEm    time.Time
}

// RegraEntrada são os campos aceitos na criação.
type RegraEntrada struct {
	Padrao      string
	CategoriaID uuid.UUID
}

// RegraEdicao são os campos aceitos na edição. Nil significa "não mexer".
type RegraEdicao struct {
	Padrao      *string
	CategoriaID *uuid.UUID
}

// SugestaoRegra é uma sugestão de regra a partir de correções repetidas (R5).
type SugestaoRegra struct {
	Padrao      string
	CategoriaID uuid.UUID
	Correcoes   int
}

// CandidatoDuplicado é a transação que se quer verificar antes de gravar (R6).
type CandidatoDuplicado struct {
	Tipo      string
	Valor     int64
	Data      string
	Descricao string
	ContaID   *uuid.UUID
	CartaoID  *uuid.UUID
}

// RegrasCategoriaService implementa regras de categorização e duplicados.
type RegrasCategoriaService struct {
	pool *pgxpool.Pool
}

// NovoRegrasCategoriaService cria o serviço.
func NovoRegrasCategoriaService(pool *pgxpool.Pool) *RegrasCategoriaService {
	return &RegrasCategoriaService{pool: pool}
}

// Listar devolve as regras do usuário, por padrão.
func (s *RegrasCategoriaService) Listar(ctx context.Context, userID string) ([]RegraCategoria, error) {
	var saida []RegraCategoria
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		linhas, err := sqldb.New(tx).ListCategoryRules(ctx)
		if err != nil {
			return err
		}
		saida = make([]RegraCategoria, 0, len(linhas))
		for _, l := range linhas {
			saida = append(saida, regraDeLinha(l))
		}
		return nil
	})
	return saida, err
}

// Criar grava a regra: padrão único por usuário (409) e categoria do usuário
// não apagada (404).
func (s *RegrasCategoriaService) Criar(ctx context.Context, userID string, in RegraEntrada) (*RegraCategoria, error) {
	padrao, err := validarPadrao(in.Padrao)
	if err != nil {
		return nil, err
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("%w: user_id", ErrCampoInvalido)
	}

	var saida *RegraCategoria
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		if err := conferirCategoria(ctx, q, in.CategoriaID); err != nil {
			return err
		}
		l, err := q.CreateCategoryRule(ctx, sqldb.CreateCategoryRuleParams{
			UserID: uid, PatternNorm: padrao, CategoryID: in.CategoriaID,
		})
		if err != nil {
			return classificarErroBanco(err, nil)
		}
		r := regraDeLinha(l)
		saida = &r
		return nil
	})
	return saida, err
}

// Editar altera padrão e/ou categoria. Corpo vazio é 400.
func (s *RegrasCategoriaService) Editar(ctx context.Context, userID string, id uuid.UUID, in RegraEdicao) (*RegraCategoria, error) {
	if in.Padrao == nil && in.CategoriaID == nil {
		return nil, fmt.Errorf("%w: informe padrão ou categoria", ErrCampoInvalido)
	}
	params := sqldb.UpdateCategoryRuleParams{ID: id}
	if in.Padrao != nil {
		padrao, err := validarPadrao(*in.Padrao)
		if err != nil {
			return nil, err
		}
		params.PatternNorm = pgtype.Text{String: padrao, Valid: true}
	}

	var saida *RegraCategoria
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		if in.CategoriaID != nil {
			if err := conferirCategoria(ctx, q, *in.CategoriaID); err != nil {
				return err
			}
			params.CategoryID = pgtype.UUID{Bytes: *in.CategoriaID, Valid: true}
		}
		l, err := q.UpdateCategoryRule(ctx, params)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNaoEncontrado
			}
			return classificarErroBanco(err, nil)
		}
		r := regraDeLinha(l)
		saida = &r
		return nil
	})
	return saida, err
}

// Apagar remove a regra do usuário.
func (s *RegrasCategoriaService) Apagar(ctx context.Context, userID string, id uuid.UUID) error {
	return store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		n, err := sqldb.New(tx).DeleteCategoryRule(ctx, id)
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNaoEncontrado
		}
		return nil
	})
}

// Sugestoes devolve padrões com 3 ou mais correções, sem regra e sem dispensa.
func (s *RegrasCategoriaService) Sugestoes(ctx context.Context, userID string) ([]SugestaoRegra, error) {
	var saida []SugestaoRegra
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		correcoes, err := q.ListPendingCategoryCorrections(ctx)
		if err != nil {
			return err
		}
		regras, err := q.ListCategoryRules(ctx)
		if err != nil {
			return err
		}
		existentes := make(map[string]bool, len(regras))
		for _, r := range regras {
			existentes[r.PatternNorm] = true
		}

		// O banco guarda a contagem agregada; o domínio recebe uma correção por
		// ocorrência para aplicar o próprio limiar e a própria ordem.
		lista := make([]domain.Correcao, 0, len(correcoes))
		for _, c := range correcoes {
			for i := 0; i < int(c.Count); i++ {
				lista = append(lista, domain.Correcao{PatternNorm: c.PatternNorm, CategoriaID: c.ToCategoryID})
			}
		}
		for _, sug := range domain.SugestoesDeRegra(lista, existentes, map[string]bool{}) {
			saida = append(saida, SugestaoRegra{
				Padrao: sug.Pattern, CategoriaID: sug.CategoriaID, Correcoes: sug.Correcoes,
			})
		}
		return nil
	})
	return saida, err
}

// Dispensar marca a sugestão como dispensada (idempotente).
func (s *RegrasCategoriaService) Dispensar(ctx context.Context, userID, padrao string, categoriaID uuid.UUID) error {
	padrao, err := validarPadrao(padrao)
	if err != nil {
		return err
	}
	return store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		_, err := sqldb.New(tx).DismissCategoryCorrection(ctx, sqldb.DismissCategoryCorrectionParams{
			PatternNorm: padrao, ToCategoryID: categoriaID,
		})
		return err
	})
}

// AplicarRegra devolve a categoria que a regra indica para a descrição.
// Exportado para a importação (HX12-06) usar o mesmo casamento.
func (s *RegrasCategoriaService) AplicarRegra(ctx context.Context, userID, descricao string) (*uuid.UUID, error) {
	var saida *uuid.UUID
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		id, err := aplicarRegraTx(ctx, sqldb.New(tx), descricao)
		saida = id
		return err
	})
	return saida, err
}

// VerificarDuplicadas devolve até 5 transações parecidas. Só avisa (R6).
func (s *RegrasCategoriaService) VerificarDuplicadas(ctx context.Context, userID string, cand CandidatoDuplicado) ([]Transacao, error) {
	switch cand.Tipo {
	case "income", "expense", "refund", "transfer":
	default:
		return nil, fmt.Errorf("%w: tipo %q", ErrCampoInvalido, cand.Tipo)
	}
	if cand.Valor <= 0 || cand.Valor > limiarJSSeguro {
		return nil, fmt.Errorf("%w: valor fora da faixa", ErrCampoInvalido)
	}
	data, err := time.Parse("2006-01-02", cand.Data)
	if err != nil {
		return nil, fmt.Errorf("%w: data deve ser YYYY-MM-DD", ErrCampoInvalido)
	}
	if (cand.ContaID == nil) == (cand.CartaoID == nil) {
		return nil, fmt.Errorf("%w: informe só uma conta ou um cartão", ErrCampoInvalido)
	}

	tipoCand := domain.CandidatoDuplicado{
		Kind: cand.Tipo, Amount: domain.Cents(cand.Valor), Data: data,
		DescricaoNorm: domain.NormalizarDescricao(cand.Descricao),
		AccountID:     cand.ContaID, CardID: cand.CartaoID,
	}

	type achado struct {
		linha   sqldb.ListDuplicateCandidatesRow
		distDia int
		mesma   bool
	}
	var achados []achado
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		linhas, err := sqldb.New(tx).ListDuplicateCandidates(ctx, sqldb.ListDuplicateCandidatesParams{
			Kind:      cand.Tipo,
			Amount:    cand.Valor,
			De:        data.AddDate(0, 0, -1),
			Ate:       data.AddDate(0, 0, 1),
			AccountID: uuidPg(cand.ContaID),
			CardID:    uuidPg(cand.CartaoID),
		})
		if err != nil {
			return err
		}
		for _, l := range linhas {
			linha := domain.CandidatoDuplicado{
				Kind: l.Kind, Amount: domain.Cents(l.Amount), Data: l.OccurredOn,
				DescricaoNorm: descricaoDe(l.Description),
				AccountID:     ptrUUID(l.AccountID), CardID: ptrUUID(l.CardID),
			}
			if !domain.PareceDuplicada(tipoCand, linha) {
				continue
			}
			achados = append(achados, achado{
				linha:   l,
				distDia: diasDeDiferenca(data, l.OccurredOn),
				mesma:   domain.NormalizarDescricao(descricaoDe(l.Description)) == tipoCand.DescricaoNorm,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.SliceStable(achados, func(i, j int) bool {
		if achados[i].mesma != achados[j].mesma {
			return achados[i].mesma
		}
		return achados[i].distDia < achados[j].distDia
	})
	saida := make([]Transacao, 0, len(achados))
	for i, a := range achados {
		if i == 5 {
			break
		}
		saida = append(saida, transacaoDeLinhaDuplicada(a.linha))
	}
	return saida, nil
}

// aplicarRegraTx casa a descrição com as regras do usuário dentro da transação
// já aberta. Devolve nil quando nenhuma regra casa.
// regrasAtivasTx carrega as regras do usuario uma vez, para casar varias
// descricoes sem uma consulta por linha (a importacao manda muitos itens).
func regrasAtivasTx(ctx context.Context, q *sqldb.Queries) ([]domain.RegraCategoria, error) {
	linhas, err := q.ListCategoryRulesAtivas(ctx)
	if err != nil {
		return nil, err
	}
	regras := make([]domain.RegraCategoria, 0, len(linhas))
	for _, l := range linhas {
		regras = append(regras, domain.RegraCategoria{
			ID:                 l.ID,
			PadraoNorm:         l.PatternNorm,
			CategoriaID:        l.CategoryID,
			CriadaEm:           l.CreatedAt,
			CategoriaArquivada: l.CategoriaArquivada.Bool,
		})
	}
	return regras, nil
}

func aplicarRegraTx(ctx context.Context, q *sqldb.Queries, descricao string) (*uuid.UUID, error) {
	descricao = domain.NormalizarDescricao(descricao)
	if descricao == "" {
		return nil, nil
	}
	regras, err := regrasAtivasTx(ctx, q)
	if err != nil {
		return nil, err
	}
	regra, achou := domain.CasarRegra(descricao, regras)
	if !achou {
		return nil, nil
	}
	id := regra.CategoriaID
	return &id, nil
}

// conferirCategoria recusa categoria inexistente ou apagada (404), sem dizer
// se é de outro usuário.
func conferirCategoria(ctx context.Context, q *sqldb.Queries, id uuid.UUID) error {
	_, err := q.GetCategory(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNaoEncontrado
	}
	return err
}

// validarPadrao normaliza e exige 3..80 caracteres, como o banco.
func validarPadrao(s string) (string, error) {
	p := domain.NormalizarDescricao(s)
	if n := len([]rune(p)); n < 3 || n > 80 {
		return "", fmt.Errorf("%w: padrão deve ter de 3 a 80 caracteres", ErrCampoInvalido)
	}
	return p, nil
}

// padraoDeDescricao normaliza a descrição e corta em 80 para a correção (R5).
func padraoDeDescricao(s string) string {
	p := domain.NormalizarDescricao(s)
	if r := []rune(p); len(r) > 80 {
		p = string(r[:80])
	}
	return p
}

func regraDeLinha(l sqldb.AppCategoryRule) RegraCategoria {
	return RegraCategoria{ID: l.ID, Padrao: l.PatternNorm, CategoriaID: l.CategoryID, CriadaEm: l.CreatedAt}
}

func transacaoDeLinhaDuplicada(l sqldb.ListDuplicateCandidatesRow) Transacao {
	return transacaoDeCampos(
		l.ID, l.Kind, l.Status, l.Amount, l.Description, l.OccurredOn, l.Competencia,
		l.AccountID, l.CardID, l.CategoryID, l.TransferAccountID,
		l.InvoiceID, l.RefundOfID, l.RecurrenceID, l.InstallmentPlanID,
		l.CreatedAt, l.UpdatedAt,
	)
}

func diasDeDiferenca(a, b time.Time) int {
	da := time.Date(a.Year(), a.Month(), a.Day(), 0, 0, 0, 0, time.UTC)
	db := time.Date(b.Year(), b.Month(), b.Day(), 0, 0, 0, 0, time.UTC)
	d := int(da.Sub(db) / (24 * time.Hour))
	if d < 0 {
		return -d
	}
	return d
}
