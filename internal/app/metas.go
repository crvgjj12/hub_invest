package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crvgjj12/hub_invest/internal/domain"
	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

// MetasService implementa o CRUD de metas/cofrinhos e o registro atomico de
// contribuicoes (HX6-03). Contribuicao e virtual: nunca movimenta o saldo de
// app.accounts, so o current_amount da meta.
type MetasService struct {
	pool  *pgxpool.Pool
	agora func() time.Time
}

// NovoMetasService cria o servico com o pool do banco.
func NovoMetasService(pool *pgxpool.Pool) *MetasService {
	return &MetasService{pool: pool, agora: time.Now}
}

// ComRelogio troca o relogio (testes). O relogio decide os meses restantes.
func (s *MetasService) ComRelogio(agora func() time.Time) *MetasService {
	s.agora = agora
	return s
}

// Meta e a visao de meta usada pela API, com os numeros derivados do dominio.
type Meta struct {
	ID                  uuid.UUID
	ContaID             *uuid.UUID
	Tipo                string
	Nome                string
	ValorAlvo           int64
	ValorAtual          int64
	Prazo               *string // YYYY-MM-DD
	MesesReserva        *int
	PassoArredondamento int64
	MensalNecessario    int64
	ProgressoBp         int64
	Marcos              []int
	ProximoMarco        *int
	CriadaEm            time.Time
	AtualizadaEm        time.Time
}

// MetaEntrada sao os campos aceitos na criacao.
type MetaEntrada struct {
	ContaID             *uuid.UUID
	Tipo                string
	Nome                string
	ValorAlvo           int64
	Prazo               *string // YYYY-MM-DD
	MesesReserva        *int
	PassoArredondamento int64
}

// MetaEdicao sao os campos aceitos na edicao. Nil significa "nao mexer".
type MetaEdicao struct {
	ContaID             *uuid.UUID
	Nome                *string
	ValorAlvo           *int64
	Prazo               *string
	MesesReserva        *int
	PassoArredondamento *int64
}

// ContribuicaoEntrada e o aporte/resgate de uma meta.
type ContribuicaoEntrada struct {
	Tipo  string // deposit, withdraw, rounding
	Valor int64
	Data  string // YYYY-MM-DD
	Nota  *string
}

// Contribuicao e um aporte/resgate ja gravado.
type Contribuicao struct {
	ID       uuid.UUID
	MetaID   uuid.UUID
	Tipo     string
	Valor    int64
	Data     time.Time
	Nota     *string
	CriadaEm time.Time
}

func camposDeMeta() map[string]string {
	return map[string]string{"account": "accountId"}
}

// Listar devolve as metas ativas com mensal necessario e marcos calculados.
func (s *MetasService) Listar(ctx context.Context, userID string) ([]Meta, error) {
	var saida []Meta
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		linhas, err := sqldb.New(tx).ListGoals(ctx)
		if err != nil {
			return err
		}
		saida = make([]Meta, 0, len(linhas))
		for _, l := range linhas {
			saida = append(saida, s.metaDeLinha(l.ID, l.AccountID, l.Kind, l.Name,
				l.TargetAmount, l.CurrentAmount, l.Deadline, l.EmergencyMonths,
				int64(l.RoundingStepCents), l.CreatedAt, l.UpdatedAt))
		}
		return nil
	})
	return saida, err
}

// Criar valida e cria a meta. Segunda reserva ativa vira 409.
func (s *MetasService) Criar(ctx context.Context, userID string, in MetaEntrada) (*Meta, error) {
	if err := validarMetaEntrada(in); err != nil {
		return nil, err
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("%w: user_id", ErrCampoInvalido)
	}
	prazo, err := dataOpcional(in.Prazo)
	if err != nil {
		return nil, err
	}

	var saida *Meta
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		if err := conferirContaDaMeta(ctx, q, in.ContaID); err != nil {
			return err
		}
		if in.Tipo == "emergency_fund" {
			if _, err := q.GetActiveEmergencyFund(ctx); err == nil {
				return fmt.Errorf("%w: reserva de emergência já existe", ErrConflito)
			} else if !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
		}
		l, err := q.CreateGoal(ctx, sqldb.CreateGoalParams{
			UserID:            uid,
			AccountID:         uuidOpcional(in.ContaID),
			Kind:              in.Tipo,
			Name:              in.Nome,
			TargetAmount:      in.ValorAlvo,
			Deadline:          prazo,
			EmergencyMonths:   intOpcional(in.MesesReserva),
			RoundingStepCents: int32(in.PassoArredondamento),
		})
		if err != nil {
			return classificarErroBanco(err, camposDeMeta())
		}
		m := s.metaDeLinha(l.ID, l.AccountID, l.Kind, l.Name, l.TargetAmount,
			l.CurrentAmount, l.Deadline, l.EmergencyMonths,
			int64(l.RoundingStepCents), l.CreatedAt, l.UpdatedAt)
		saida = &m
		return nil
	})
	return saida, err
}

// Atualizar aplica so os campos enviados.
func (s *MetasService) Atualizar(ctx context.Context, userID string, metaID uuid.UUID, in MetaEdicao) (*Meta, error) {
	if err := validarMetaEdicao(in); err != nil {
		return nil, err
	}
	var prazo pgtype.Date
	if in.Prazo != nil {
		d, err := time.Parse("2006-01-02", *in.Prazo)
		if err != nil {
			return nil, fmt.Errorf("%w: prazo deve ser YYYY-MM-DD", ErrCampoInvalido)
		}
		prazo = pgtype.Date{Time: d, Valid: true}
	}

	var saida *Meta
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		if err := conferirContaDaMeta(ctx, q, in.ContaID); err != nil {
			return err
		}
		params := sqldb.UpdateGoalParams{ID: metaID, Deadline: prazo}
		if in.Nome != nil {
			params.Name = pgtype.Text{String: *in.Nome, Valid: true}
		}
		if in.ValorAlvo != nil {
			params.TargetAmount = pgtype.Int8{Int64: *in.ValorAlvo, Valid: true}
		}
		if in.MesesReserva != nil {
			params.EmergencyMonths = pgtype.Int4{Int32: int32(*in.MesesReserva), Valid: true}
		}
		if in.PassoArredondamento != nil {
			params.RoundingStepCents = pgtype.Int4{Int32: int32(*in.PassoArredondamento), Valid: true}
		}
		if in.ContaID != nil {
			params.AccountID = uuidOpcional(in.ContaID)
		}
		l, err := q.UpdateGoal(ctx, params)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNaoEncontrado
			}
			return classificarErroBanco(err, camposDeMeta())
		}
		m := s.metaDeLinha(l.ID, l.AccountID, l.Kind, l.Name, l.TargetAmount,
			l.CurrentAmount, l.Deadline, l.EmergencyMonths,
			int64(l.RoundingStepCents), l.CreatedAt, l.UpdatedAt)
		saida = &m
		return nil
	})
	return saida, err
}

// Excluir faz o soft delete da meta.
func (s *MetasService) Excluir(ctx context.Context, userID string, metaID uuid.UUID) error {
	return store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		n, err := sqldb.New(tx).SoftDeleteGoal(ctx, metaID)
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNaoEncontrado
		}
		return nil
	})
}

// ListarContribuicoes devolve os aportes/resgates da meta, mais novo primeiro.
func (s *MetasService) ListarContribuicoes(ctx context.Context, userID string, metaID uuid.UUID) ([]Contribuicao, error) {
	var saida []Contribuicao
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		if _, err := q.GetGoal(ctx, metaID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNaoEncontrado
			}
			return err
		}
		linhas, err := q.ListGoalContributions(ctx, metaID)
		if err != nil {
			return err
		}
		saida = make([]Contribuicao, 0, len(linhas))
		for _, l := range linhas {
			saida = append(saida, Contribuicao{
				ID:       l.ID,
				MetaID:   l.GoalID,
				Tipo:     l.Kind,
				Valor:    l.Amount,
				Data:     l.OccurredOn,
				Nota:     textoParaPtr(l.Note),
				CriadaEm: l.CreatedAt,
			})
		}
		return nil
	})
	return saida, err
}

// RegistrarContribuicao trava a meta, valida o saldo e grava aporte e saldo na
// mesma transacao (R4). Resgate acima do saldo vira 409.
func (s *MetasService) RegistrarContribuicao(ctx context.Context, userID string, metaID uuid.UUID, in ContribuicaoEntrada) (*Contribuicao, error) {
	if err := validarContribuicao(in); err != nil {
		return nil, err
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("%w: user_id", ErrCampoInvalido)
	}
	data, err := time.Parse("2006-01-02", in.Data)
	if err != nil {
		return nil, fmt.Errorf("%w: data deve ser YYYY-MM-DD", ErrCampoInvalido)
	}

	delta := in.Valor
	if in.Tipo == "withdraw" {
		delta = -in.Valor
	}

	var saida *Contribuicao
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		meta, err := q.LockGoal(ctx, metaID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNaoEncontrado
			}
			return err
		}
		if delta < 0 && -delta > meta.CurrentAmount {
			return fmt.Errorf("%w: saldo insuficiente", ErrConflito)
		}
		n, err := q.AddGoalAmount(ctx, sqldb.AddGoalAmountParams{ID: metaID, Delta: delta})
		if err != nil {
			return err
		}
		if n == 0 {
			// O BETWEEN do banco barrou o saldo negativo (corrida com outro
			// resgate) ou o estouro do teto.
			return fmt.Errorf("%w: saldo insuficiente", ErrConflito)
		}
		l, err := q.InsertGoalContribution(ctx, sqldb.InsertGoalContributionParams{
			UserID:     uid,
			GoalID:     metaID,
			Kind:       in.Tipo,
			Amount:     in.Valor,
			OccurredOn: data,
			Note:       ptrParaTexto(in.Nota),
		})
		if err != nil {
			return classificarErroBanco(err, camposDeMeta())
		}
		saida = &Contribuicao{
			ID:       l.ID,
			MetaID:   l.GoalID,
			Tipo:     l.Kind,
			Valor:    l.Amount,
			Data:     l.OccurredOn,
			Nota:     textoParaPtr(l.Note),
			CriadaEm: l.CreatedAt,
		}
		return nil
	})
	return saida, err
}

// metaDeLinha monta a Meta com os numeros derivados do dominio.
func (s *MetasService) metaDeLinha(id uuid.UUID, contaID pgtype.UUID, tipo, nome string,
	alvo, atual int64, prazo pgtype.Date, meses pgtype.Int4, passo int64,
	criada, atualizada time.Time) Meta {
	m := Meta{
		ID:                  id,
		ContaID:             uuidDePg(contaID),
		Tipo:                tipo,
		Nome:                nome,
		ValorAlvo:           alvo,
		ValorAtual:          atual,
		Prazo:               dataParaTexto(prazo),
		MesesReserva:        intDePg(meses),
		PassoArredondamento: passo,
		CriadaEm:            criada,
		AtualizadaEm:        atualizada,
	}
	mesesRestantes := 0
	if prazo.Valid {
		mesesRestantes = domain.MesesRestantes(s.agora(), prazo.Time)
	}
	m.MensalNecessario = int64(domain.MensalNecessario(
		domain.Cents(alvo), domain.Cents(atual), mesesRestantes))
	m.ProgressoBp, m.Marcos, m.ProximoMarco = domain.MarcosProgresso(
		domain.Cents(atual), domain.Cents(alvo))
	return m
}

// conferirContaDaMeta valida a conta antes do insert: conta inexistente e de
// outro usuario recebem a mesma resposta (400), nunca 500 de FK.
func conferirContaDaMeta(ctx context.Context, q *sqldb.Queries, contaID *uuid.UUID) error {
	if contaID == nil {
		return nil
	}
	if _, err := q.GetAccount(ctx, *contaID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &ErroDeReferencia{Campo: "accountId"}
		}
		return err
	}
	return nil
}

func validarMetaEntrada(in MetaEntrada) error {
	switch in.Tipo {
	case "goal", "piggy_bank", "emergency_fund":
	default:
		return fmt.Errorf("%w: tipo inválido", ErrCampoInvalido)
	}
	if len([]rune(in.Nome)) < 1 || len([]rune(in.Nome)) > 80 {
		return fmt.Errorf("%w: nome deve ter de 1 a 80 caracteres", ErrCampoInvalido)
	}
	if in.ValorAlvo < 1 || in.ValorAlvo > limiarJSSeguro {
		return fmt.Errorf("%w: valorAlvo deve ser maior que zero", ErrCampoInvalido)
	}
	if err := validarMesesEPasso(in.MesesReserva, in.PassoArredondamento); err != nil {
		return err
	}
	if in.Prazo != nil {
		if _, err := time.Parse("2006-01-02", *in.Prazo); err != nil {
			return fmt.Errorf("%w: prazo deve ser YYYY-MM-DD", ErrCampoInvalido)
		}
	}
	return nil
}

func validarMetaEdicao(in MetaEdicao) error {
	if in.Nome != nil && (len([]rune(*in.Nome)) < 1 || len([]rune(*in.Nome)) > 80) {
		return fmt.Errorf("%w: nome deve ter de 1 a 80 caracteres", ErrCampoInvalido)
	}
	if in.ValorAlvo != nil && (*in.ValorAlvo < 1 || *in.ValorAlvo > limiarJSSeguro) {
		return fmt.Errorf("%w: valorAlvo deve ser maior que zero", ErrCampoInvalido)
	}
	var meses *int
	if in.MesesReserva != nil {
		meses = in.MesesReserva
	}
	var passo int64
	if in.PassoArredondamento != nil {
		passo = *in.PassoArredondamento
	}
	return validarMesesEPasso(meses, passo)
}

func validarMesesEPasso(meses *int, passo int64) error {
	if meses != nil && (*meses < 1 || *meses > 36) {
		return fmt.Errorf("%w: mesesReserva deve ficar entre 1 e 36", ErrCampoInvalido)
	}
	switch passo {
	case 0, 100, 500, 1000:
	default:
		return fmt.Errorf("%w: passoArredondamento inválido", ErrCampoInvalido)
	}
	return nil
}

func validarContribuicao(in ContribuicaoEntrada) error {
	switch in.Tipo {
	case "deposit", "withdraw", "rounding":
	default:
		return fmt.Errorf("%w: tipo de contribuição inválido", ErrCampoInvalido)
	}
	if in.Valor < 1 || in.Valor > limiarJSSeguro {
		return fmt.Errorf("%w: valor deve ser maior que zero", ErrCampoInvalido)
	}
	if in.Nota != nil && len([]rune(*in.Nota)) > 200 {
		return fmt.Errorf("%w: nota deve ter no máximo 200 caracteres", ErrCampoInvalido)
	}
	return nil
}

func dataOpcional(texto *string) (pgtype.Date, error) {
	if texto == nil {
		return pgtype.Date{}, nil
	}
	d, err := time.Parse("2006-01-02", *texto)
	if err != nil {
		return pgtype.Date{}, fmt.Errorf("%w: prazo deve ser YYYY-MM-DD", ErrCampoInvalido)
	}
	return pgtype.Date{Time: d, Valid: true}, nil
}

func uuidOpcional(id *uuid.UUID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *id, Valid: true}
}

func intOpcional(v *int) pgtype.Int4 {
	if v == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: int32(*v), Valid: true}
}

func intDePg(v pgtype.Int4) *int {
	if !v.Valid {
		return nil
	}
	n := int(v.Int32)
	return &n
}

func dataParaTexto(d pgtype.Date) *string {
	if !d.Valid {
		return nil
	}
	s := d.Time.Format("2006-01-02")
	return &s
}
