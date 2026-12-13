package app

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crvgjj12/hub_invest/internal/domain"
	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

// RelatoriosService monta a projeção de caixa (HX9-02).
//
// Quatro consultas fixas: saldo, previstos de conta, faturas e recorrências.
// Nenhuma por cartão ou por recorrência, e o GET não grava nada — as
// competências que faltam são completadas em memória (R4).
type RelatoriosService struct {
	pool  *pgxpool.Pool
	agora func() time.Time
}

// NovoRelatoriosServiceComRelogio cria o serviço com o relógio informado (R1
// precisa do mês atual no fuso de contas).
func NovoRelatoriosServiceComRelogio(pool *pgxpool.Pool, agora func() time.Time) *RelatoriosService {
	return &RelatoriosService{pool: pool, agora: agora}
}

// FluxoProjetado é a resposta do GET /api/v1/reports/cash-flow.
type FluxoProjetado struct {
	SaldoInicial int64
	Meses        []domain.MesCaixa
}

// FluxoProjetado projeta 3, 6 ou 12 meses a partir do saldo das contas ativas.
func (s *RelatoriosService) FluxoProjetado(ctx context.Context, userID string, meses int) (*FluxoProjetado, error) {
	switch meses {
	case 3, 6, 12:
	default:
		return nil, fmt.Errorf("%w: months deve ser 3, 6 ou 12", ErrCampoInvalido)
	}
	hoje := s.hoje()

	saida := &FluxoProjetado{}
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)

		saldo, err := q.RelatorioSaldoContas(ctx)
		if err != nil {
			return err
		}
		saida.SaldoInicial = saldo

		eventos, err := s.eventosDeConta(ctx, q)
		if err != nil {
			return err
		}
		faturas, err := s.eventosDeFatura(ctx, q, hoje)
		if err != nil {
			return err
		}
		recorrencias, err := s.eventosDeRecorrencia(ctx, q, hoje)
		if err != nil {
			return err
		}
		eventos = append(append(eventos, faturas...), recorrencias...)

		saida.Meses, err = domain.ProjetarCaixa(domain.Cents(saldo), hoje, meses, eventos)
		if err != nil {
			return fmt.Errorf("%w: %v", ErrRegraDeNegocio, err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return saida, nil
}

// hoje devolve a competência atual no mesmo fuso de contas.go (armadilha 4).
func (s *RelatoriosService) hoje() domain.Calendar {
	agora := s.agora().In(fusoDasContas)
	return domain.Calendar{Year: agora.Year(), Month: agora.Month()}
}

// eventosDeConta aplica R2: planned de conta entra pela competência.
func (s *RelatoriosService) eventosDeConta(ctx context.Context, q *sqldb.Queries) ([]domain.EventoCaixa, error) {
	linhas, err := q.RelatorioPrevistosConta(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.EventoCaixa, 0, len(linhas))
	for _, l := range linhas {
		comp, err := parseCompetencia(l.Competencia)
		if err != nil {
			return nil, err
		}
		tipo := domain.EventoSaidaConta
		if domain.Kind(l.Kind) == domain.KindIncome {
			tipo = domain.EventoEntrada
		}
		out = append(out, domain.EventoCaixa{Competencia: comp, Tipo: tipo, Valor: domain.Cents(l.Total)})
	}
	return out, nil
}

// eventosDeFatura aplica R3: entra a fatura (posted + planned) menos o pago,
// nunca abaixo de zero; atrasada cai no mês atual.
func (s *RelatoriosService) eventosDeFatura(ctx context.Context, q *sqldb.Queries, hoje domain.Calendar) ([]domain.EventoCaixa, error) {
	linhas, err := q.RelatorioFaturas(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.EventoCaixa, 0, len(linhas))
	for _, l := range linhas {
		valor := l.Total - l.Pago
		if valor <= 0 {
			continue
		}
		comp, err := parseCompetencia(l.Competencia)
		if err != nil {
			return nil, err
		}
		if antesDe(comp, hoje) {
			comp = hoje
		}
		out = append(out, domain.EventoCaixa{Competencia: comp, Tipo: domain.EventoFatura, Valor: domain.Cents(valor)})
	}
	return out, nil
}

// eventosDeRecorrencia aplica R4: as ocorrências gravadas já entraram em R2/R3;
// só as que faltam são calculadas aqui, sem gravar.
func (s *RelatoriosService) eventosDeRecorrencia(ctx context.Context, q *sqldb.Queries, hoje domain.Calendar) ([]domain.EventoCaixa, error) {
	linhas, err := q.RelatorioRecorrencias(ctx)
	if err != nil {
		return nil, err
	}
	var out []domain.EventoCaixa
	for _, l := range linhas {
		card := l.CardID.Valid
		if !card && domain.Kind(l.Kind) != domain.KindIncome && domain.Kind(l.Kind) != domain.KindExpense {
			continue // transferência e estorno não são caixa de conta (R5)
		}
		regra, err := regraDeRecorrencia(l)
		if err != nil {
			return nil, err
		}
		var depois domain.Calendar
		if l.Ultima != "" {
			if depois, err = parseCompetencia(l.Ultima); err != nil {
				return nil, err
			}
		}
		faltam, err := regra.Competencias(hoje, depois, int(l.Geradas))
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrRegraDeNegocio, err)
		}
		tipo := domain.EventoSaidaConta
		if card {
			tipo = domain.EventoFatura
		} else if domain.Kind(l.Kind) == domain.KindIncome {
			tipo = domain.EventoEntrada
		}
		for _, c := range faltam {
			out = append(out, domain.EventoCaixa{Competencia: c, Tipo: tipo, Valor: domain.Cents(l.Amount)})
		}
	}
	return out, nil
}

// regraDeRecorrencia converte a linha agregada na regra pura do domínio.
func regraDeRecorrencia(l sqldb.RelatorioRecorrenciasRow) (domain.Recurrence, error) {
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
		if r.Fim, err = parseCompetencia(l.EndComp.String); err != nil {
			return domain.Recurrence{}, err
		}
	}
	return r, nil
}

// antesDe informa se a competência a é anterior a b.
func antesDe(a, b domain.Calendar) bool {
	if a.Year != b.Year {
		return a.Year < b.Year
	}
	return a.Month < b.Month
}
