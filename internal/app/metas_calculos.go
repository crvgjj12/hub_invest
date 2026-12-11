package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/crvgjj12/hub_invest/internal/domain"
	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

// ReservaView e a reserva de emergencia calculada sobre a media dos 6 meses
// completos anteriores. MesesComDados < 6 pede aviso na tela.
type ReservaView struct {
	Meta             *Meta
	MediaMensal      int64
	MesesComDados    int
	ValorAlvo        int64
	ValorAtual       int64
	Faltante         int64
	MensalNecessario int64
}

// TrocoMeta e o troco virtual da competencia para uma meta com passo > 0.
type TrocoMeta struct {
	MetaID uuid.UUID
	Passo  int64
	Troco  int64
}

// AporteSugerido e uma linha do rateio do aporte sugerido do mes.
type AporteSugerido struct {
	MetaID uuid.UUID
	Nome   string
	Valor  int64
	Motivo string
}

// SugestoesMetas sao as sugestoes de arredondamento (R5) e de aporte (R6)
// da competencia. Nada e gravado: o usuario confirma depois.
type SugestoesMetas struct {
	Competencia     string
	TrocoTotal      int64
	TrocoPorMeta    []TrocoMeta
	SobraDisponivel int64
	Aportes         []AporteSugerido
}

// ObterReserva calcula a reserva pela media dos 6 meses completos anteriores a
// hoje. Nao grava: o alvo e o da configuracao atual (6 meses sem reserva).
func (s *MetasService) ObterReserva(ctx context.Context, userID string) (*ReservaView, error) {
	var saida *ReservaView
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		v, err := s.montarReserva(ctx, sqldb.New(tx))
		if err != nil {
			return err
		}
		saida = v
		return nil
	})
	return saida, err
}

// ConfigurarReserva grava a reserva: atualiza o alvo e os meses da reserva
// ativa ou cria a primeira. Sem despesas nos 6 meses o alvo seria 0, que o
// banco recusa; devolve erro de regra em vez de 500.
func (s *MetasService) ConfigurarReserva(ctx context.Context, userID string, meses int, contaID *uuid.UUID) (*ReservaView, error) {
	if meses < 1 || meses > 36 {
		return nil, fmt.Errorf("%w: mesesReserva deve ficar entre 1 e 36", ErrCampoInvalido)
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("%w: user_id", ErrCampoInvalido)
	}

	var saida *ReservaView
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		if err := conferirContaDaMeta(ctx, q, contaID); err != nil {
			return err
		}
		totais, _, err := s.totais6Meses(ctx, q)
		if err != nil {
			return err
		}
		_, alvo, err := domain.ReservaAlvo(totais, meses)
		if err != nil {
			return err
		}
		if alvo < 1 {
			return fmt.Errorf("%w: sem despesas nos 6 meses anteriores para calcular a reserva", ErrRegraDeNegocio)
		}

		fundo, err := q.GetActiveEmergencyFund(ctx)
		switch {
		case err == nil:
			params := sqldb.UpdateGoalParams{
				ID:              fundo.ID,
				TargetAmount:    pgtype.Int8{Int64: int64(alvo), Valid: true},
				EmergencyMonths: pgtype.Int4{Int32: int32(meses), Valid: true},
			}
			if contaID != nil {
				params.AccountID = uuidOpcional(contaID)
			}
			if _, err := q.UpdateGoal(ctx, params); err != nil {
				return err
			}
		case errors.Is(err, pgx.ErrNoRows):
			if _, err := q.CreateGoal(ctx, sqldb.CreateGoalParams{
				UserID:          uid,
				AccountID:       uuidOpcional(contaID),
				Kind:            "emergency_fund",
				Name:            "Reserva de emergência",
				TargetAmount:    int64(alvo),
				EmergencyMonths: pgtype.Int4{Int32: int32(meses), Valid: true},
			}); err != nil {
				return classificarErroBanco(err, camposDeMeta())
			}
		default:
			return err
		}

		v, err := s.montarReserva(ctx, q)
		if err != nil {
			return err
		}
		saida = v
		return nil
	})
	return saida, err
}

// SugestoesMes calcula o troco virtual (R5) e o rateio do aporte (R6) da
// competencia. Transferencia e estorno nao entram: as queries filtram
// kind='expense'/'income' com status='posted'.
func (s *MetasService) SugestoesMes(ctx context.Context, userID, competencia string) (*SugestoesMetas, error) {
	if err := validarCompetencia(competencia); err != nil {
		return nil, err
	}

	var saida *SugestoesMetas
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		metas, err := q.ListGoals(ctx)
		if err != nil {
			return err
		}
		despesas, err := q.DespesasPostadasDaCompetencia(ctx, competencia)
		if err != nil {
			return err
		}
		saldo, err := q.SaldoDaCompetencia(ctx, competencia)
		if err != nil {
			return err
		}

		out := &SugestoesMetas{
			Competencia:  competencia,
			TrocoPorMeta: []TrocoMeta{},
			Aportes:      []AporteSugerido{},
		}
		centavos := make([]domain.Cents, 0, len(despesas))
		for _, v := range despesas {
			centavos = append(centavos, domain.Cents(v))
		}
		for _, m := range metas {
			passo := int64(m.RoundingStepCents)
			if passo <= 0 {
				continue
			}
			troco, err := domain.TrocoVirtual(centavos, domain.Cents(passo))
			if err != nil {
				return err
			}
			prox, err := somarTroco(out.TrocoTotal, int64(troco))
			if err != nil {
				return err
			}
			out.TrocoTotal = prox
			out.TrocoPorMeta = append(out.TrocoPorMeta, TrocoMeta{
				MetaID: m.ID, Passo: passo, Troco: int64(troco),
			})
		}

		if saldo < 0 {
			saldo = 0
		}
		out.SobraDisponivel = saldo

		var deficitReserva int64
		var nomeReserva string
		var idReserva uuid.UUID
		nomes := make(map[string]string, len(metas))
		prazos := make([]domain.MetaPrazo, 0, len(metas))
		for _, m := range metas {
			nomes[m.ID.String()] = m.Name
			if m.Kind == "emergency_fund" {
				nomeReserva = m.Name
				idReserva = m.ID
				if m.TargetAmount > m.CurrentAmount {
					deficitReserva = m.TargetAmount - m.CurrentAmount
				}
				continue
			}
			if m.TargetAmount <= m.CurrentAmount {
				continue
			}
			prazos = append(prazos, domain.MetaPrazo{
				ID:   m.ID.String(),
				Peso: pesoDoPrazo(s.agora(), m.Deadline),
			})
		}

		for _, s := range domain.SugerirAportes(domain.Cents(saldo), domain.Cents(deficitReserva), prazos) {
			nome := nomeReserva
			id := idReserva
			if s.Destino != "emergency_fund" {
				nome = nomes[s.Destino]
				id, _ = uuid.Parse(s.Destino)
			}
			out.Aportes = append(out.Aportes, AporteSugerido{
				MetaID: id, Nome: nome, Valor: int64(s.Valor), Motivo: s.Motivo,
			})
		}
		saida = out
		return nil
	})
	return saida, err
}

// montarReserva le a reserva ativa (se houver) e calcula media e alvo da
// janela de 6 meses completos. Sem reserva, usa o padrao de 6 meses.
func (s *MetasService) montarReserva(ctx context.Context, q *sqldb.Queries) (*ReservaView, error) {
	meses := 6
	var fundo *sqldb.GetActiveEmergencyFundRow
	f, err := q.GetActiveEmergencyFund(ctx)
	switch {
	case err == nil:
		fundo = &f
		if m := intDePg(f.EmergencyMonths); m != nil {
			meses = *m
		}
	case errors.Is(err, pgx.ErrNoRows):
	default:
		return nil, err
	}

	totais, comDados, err := s.totais6Meses(ctx, q)
	if err != nil {
		return nil, err
	}
	media, alvo, err := domain.ReservaAlvo(totais, meses)
	if err != nil {
		return nil, err
	}

	v := &ReservaView{
		MediaMensal:      int64(media),
		MesesComDados:    comDados,
		ValorAlvo:        int64(alvo),
		MensalNecessario: int64(alvo),
	}
	if fundo != nil {
		m := s.metaDeLinha(fundo.ID, fundo.AccountID, fundo.Kind, fundo.Name,
			fundo.TargetAmount, fundo.CurrentAmount, fundo.Deadline,
			fundo.EmergencyMonths, int64(fundo.RoundingStepCents),
			fundo.CreatedAt, fundo.UpdatedAt)
		v.Meta = &m
		v.ValorAtual = fundo.CurrentAmount
		v.Faltante = int64(domain.MensalNecessario(alvo, domain.Cents(fundo.CurrentAmount), 0))
		v.MensalNecessario = v.Faltante
	} else {
		v.Faltante = int64(alvo)
	}
	return v, nil
}

// totais6Meses devolve o total de despesas posted de cada um dos 6 meses
// completos anteriores ao mes corrente. O mes corrente fica de fora.
func (s *MetasService) totais6Meses(ctx context.Context, q *sqldb.Queries) ([]domain.Cents, int, error) {
	atual := s.agora().Format("2006-01")
	linhas, err := q.DespesasPostadasPorMes(ctx, sqldb.DespesasPostadasPorMesParams{
		De:  competenciaDeslocada(atual, -6),
		Ate: competenciaDeslocada(atual, -1),
	})
	if err != nil {
		return nil, 0, err
	}
	totais := make([]domain.Cents, 0, len(linhas))
	for _, l := range linhas {
		totais = append(totais, domain.Cents(l.Total))
	}
	return totais, len(linhas), nil
}

// pesoDoPrazo cresce quando o prazo esta mais perto (1 ano pesa 100, 1 mes
// pesa 1200). Meta sem prazo fica com o peso minimo.
func pesoDoPrazo(hoje time.Time, prazo pgtype.Date) int64 {
	if !prazo.Valid {
		return 1
	}
	meses := domain.MesesRestantes(hoje, prazo.Time)
	if meses <= 1 {
		return 1200
	}
	peso := int64(1200 / meses)
	if peso < 1 {
		return 1
	}
	return peso
}

func somarTroco(atual, parcela int64) (int64, error) {
	if parcela > limiarJSSeguro-atual {
		return 0, fmt.Errorf("%w: troco total acima do limite", ErrRegraDeNegocio)
	}
	return atual + parcela, nil
}
