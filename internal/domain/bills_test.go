package domain_test

import (
	"errors"
	"testing"
	"time"

	"github.com/crvgjj12/hub_invest/internal/domain"
)

func dia(ano int, mes time.Month, d int) time.Time {
	return time.Date(ano, mes, d, 0, 0, 0, 0, time.UTC)
}

func TestBillStatus(t *testing.T) {
	hoje := dia(2026, 3, 10)
	ontem := dia(2026, 3, 9)
	amanha := dia(2026, 3, 11)

	casos := []struct {
		nome       string
		posted     bool
		vencimento time.Time
		agendado   *time.Time
		quer       string
	}{
		{"paga", true, ontem, nil, "pago"},
		{"agendada para amanhã", false, hoje, &amanha, "agendado"},
		{"agendada ontem e vencida", false, ontem, &ontem, "atrasado"},
		{"vence hoje", false, hoje, nil, "pendente"},
		{"venceu ontem", false, ontem, nil, "atrasado"},
		{"futura sem agendamento", false, amanha, nil, "pendente"},
	}
	for _, c := range casos {
		if got := domain.BillStatus(c.posted, c.vencimento, c.agendado, hoje); got != c.quer {
			t.Errorf("%s: status = %q, quer %q", c.nome, got, c.quer)
		}
	}
}

func TestDiasAtraso(t *testing.T) {
	casos := []struct {
		nome string
		venc time.Time
		ref  time.Time
		quer int
	}{
		{"venceu ontem", dia(2026, 3, 9), dia(2026, 3, 10), 1},
		{"vence hoje", dia(2026, 3, 10), dia(2026, 3, 10), 0},
		{"futuro não atrasa", dia(2026, 3, 11), dia(2026, 3, 10), 0},
		{"teto de 3650", dia(2010, 1, 1), dia(2030, 1, 1), 3650},
		// Hora e fuso não mudam o dia da comparação.
		{"normaliza hora", time.Date(2026, 3, 10, 23, 0, 0, 0, time.UTC), time.Date(2026, 3, 11, 1, 0, 0, 0, time.UTC), 1},
	}
	for _, c := range casos {
		if got := domain.DiasAtraso(c.venc, c.ref); got != c.quer {
			t.Errorf("%s: dias = %d, quer %d", c.nome, got, c.quer)
		}
	}
}

func TestEncargos(t *testing.T) {
	casos := []struct {
		nome     string
		valor    domain.Cents
		late     int
		interest int
		dias     int
		multa    domain.Cents
		juros    domain.Cents
		total    domain.Cents
	}{
		{"30 dias", 10000, 200, 100, 30, 200, 100, 10300},
		{"1 dia", 10000, 200, 100, 1, 200, 3, 10203},
		{"em dia", 10000, 200, 100, 0, 0, 0, 10000},
		{"sem encargos configurados", 10000, 0, 0, 45, 0, 0, 10000},
	}
	for _, c := range casos {
		multa, juros, total, err := domain.Encargos(c.valor, c.late, c.interest, c.dias)
		if err != nil {
			t.Fatalf("%s: erro %v", c.nome, err)
		}
		if multa != c.multa || juros != c.juros || total != c.total {
			t.Errorf("%s: multa/juros/total = %d/%d/%d, quer %d/%d/%d",
				c.nome, multa, juros, total, c.multa, c.juros, c.total)
		}
	}
}

func TestEncargosRecusaParametrosInvalidos(t *testing.T) {
	casos := []struct {
		nome     string
		valor    domain.Cents
		late     int
		interest int
		dias     int
	}{
		{"multa acima de 20%", 10000, 2001, 100, 30},
		{"multa negativa", 10000, -1, 100, 30},
		{"juros acima de 10%", 10000, 200, 1001, 30},
		{"juros negativo", 10000, 200, -1, 30},
		{"valor negativo", -1, 200, 100, 30},
	}
	for _, c := range casos {
		if _, _, _, err := domain.Encargos(c.valor, c.late, c.interest, c.dias); !errors.Is(err, domain.ErrInvalidAmount) {
			t.Errorf("%s: erro = %v, quer ErrInvalidAmount", c.nome, err)
		}
	}
}

func TestEncargosEstouroDevolveErroSemPanic(t *testing.T) {
	_, _, _, err := domain.Encargos(domain.MaxSafeCents, 2000, 1000, 3650)
	if !errors.Is(err, domain.ErrOverflow) {
		t.Fatalf("erro = %v, quer ErrOverflow", err)
	}
}
