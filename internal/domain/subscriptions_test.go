package domain_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/crvgjj12/hub_invest/internal/domain"
)

func cobranca(t *testing.T, descricao string, valor int64, data string) domain.Cobranca {
	t.Helper()
	d, err := time.Parse("2006-01-02", data)
	if err != nil {
		t.Fatalf("data %q: %v", data, err)
	}
	return domain.Cobranca{Descricao: descricao, Valor: domain.Cents(valor), Data: d}
}

func referencia(t *testing.T) time.Time {
	t.Helper()
	return time.Date(2026, time.December, 15, 0, 0, 0, 0, time.UTC)
}

// TestEhParcela cobre as armadilhas da seção 5: "24/7" não é parcela.
func TestEhParcela(t *testing.T) {
	casos := []struct {
		descricao string
		quer      bool
	}{
		{"NOTEBOOK 1/10", true},
		{"NOTEBOOK (1/10)", true},
		{"CURSO 10/10", true},
		{"24/7 ACADEMIA", false},
		{"PLANO 24/7", false},
		{"MERCADO CENTRAL", false},
		{"SOFÁ 0/10", false},
		{"SOFÁ 11/10", false},
	}
	for _, c := range casos {
		if got := domain.EhParcela(c.descricao); got != c.quer {
			t.Errorf("EhParcela(%q) = %v, quer %v", c.descricao, got, c.quer)
		}
	}
}

// TestDetectarAssinaturasAceiteDoEpico: 12 meses com 3 recorrentes, mercado
// semanal, corridas avulsas e compra em 10x importada -> exatamente 3.
func TestDetectarAssinaturasAceiteDoEpico(t *testing.T) {
	var cobrancas []domain.Cobranca
	for mes := 1; mes <= 12; mes++ {
		m := time.Month(mes)
		recorrentes := []struct {
			descricao string
			valor     int64
		}{
			{"NETFLIX", 2990},
			{"PLANO SAUDE", 15990},
			{"ALUGUEL", 150000},
		}
		for _, r := range recorrentes {
			cobrancas = append(cobrancas, cobranca(t, r.descricao, r.valor,
				time.Date(2026, m, 10, 0, 0, 0, 0, time.UTC).Format("2006-01-02")))
		}
		// Mercado semanal: valores diferentes dentro do mês, então nem entra.
		for _, v := range []int64{8000, 12000, 9500, 15000} {
			cobrancas = append(cobrancas, cobranca(t, "MERCADO CENTRAL", v,
				time.Date(2026, m, 7, 0, 0, 0, 0, time.UTC).Format("2006-01-02")))
		}
		// Corridas avulsas: meses e valores irregulares.
		if mes%3 == 0 {
			cobrancas = append(cobrancas, cobranca(t, "UBER", 2350,
				time.Date(2026, m, 20, 0, 0, 0, 0, time.UTC).Format("2006-01-02")))
		}
	}
	// Compra em 10x importada (sem plano): descrição termina em parcela.
	for parcela := 1; parcela <= 10; parcela++ {
		cobrancas = append(cobrancas, cobranca(t,
			"NOTEBOOK "+strconv.Itoa(parcela)+"/10", 50000,
			time.Date(2026, time.Month(parcela), 5, 0, 0, 0, 0, time.UTC).Format("2006-01-02")))
	}

	itens := domain.DetectarAssinaturas(cobrancas, referencia(t))
	if len(itens) != 3 {
		t.Fatalf("assinaturas = %d, quer 3: %+v", len(itens), itens)
	}
	for _, a := range itens {
		if !a.Ativa {
			t.Errorf("%s inativa, quer ativa", a.Chave)
		}
		if a.Meses != 12 {
			t.Errorf("%s com %d meses, quer 12", a.Chave, a.Meses)
		}
	}
}

// TestDetectorExigeTresMeses: só dois meses não confirmam série.
func TestDetectorExigeTresMeses(t *testing.T) {
	cobrancas := []domain.Cobranca{
		cobranca(t, "SPOTIFY", 2190, "2026-11-10"),
		cobranca(t, "SPOTIFY", 2190, "2026-12-10"),
	}
	if itens := domain.DetectarAssinaturas(cobrancas, referencia(t)); len(itens) != 0 {
		t.Fatalf("assinaturas = %+v, quer nenhuma", itens)
	}
}

// TestDetectorBuracoRecomecaSerie: um mês sem cobrança quebra a série; só a
// cauda contínua conta.
func TestDetectorBuracoRecomecaSerie(t *testing.T) {
	cobrancas := []domain.Cobranca{
		cobranca(t, "SPOTIFY", 2190, "2026-01-10"),
		cobranca(t, "SPOTIFY", 2190, "2026-02-10"),
		cobranca(t, "SPOTIFY", 2190, "2026-03-10"),
		cobranca(t, "SPOTIFY", 2190, "2026-10-10"),
		cobranca(t, "SPOTIFY", 2190, "2026-11-10"),
	}
	if itens := domain.DetectarAssinaturas(cobrancas, referencia(t)); len(itens) != 0 {
		t.Fatalf("assinaturas = %+v, quer nenhuma (só 2 meses na cauda)", itens)
	}
}

// TestDetectorViradaDeAno: nov/dez/jan são três meses seguidos.
func TestDetectorViradaDeAno(t *testing.T) {
	ref := time.Date(2026, time.January, 15, 0, 0, 0, 0, time.UTC)
	cobrancas := []domain.Cobranca{
		cobranca(t, "SPOTIFY", 2190, "2025-11-10"),
		cobranca(t, "SPOTIFY", 2190, "2025-12-10"),
		cobranca(t, "SPOTIFY", 2190, "2026-01-10"),
	}
	itens := domain.DetectarAssinaturas(cobrancas, ref)
	if len(itens) != 1 || !itens[0].Ativa || itens[0].Meses != 3 {
		t.Fatalf("assinaturas = %+v, quer 1 ativa com 3 meses", itens)
	}
}

// TestDetectorReajusteNoLimite: exatos 5% não alertam; 5,01% alertam.
func TestDetectorReajusteNoLimite(t *testing.T) {
	casos := []struct {
		valorAtual int64
		quer       bool
	}{
		{10500, false},
		{10501, true},
		{9800, false}, // queda de 2%: dentro da série e não alerta
	}
	for _, c := range casos {
		cobrancas := []domain.Cobranca{
			// Três meses antes do reajuste: só a série já confirmada atravessa a alta.
			cobranca(t, "INTERNET", 10000, "2026-09-10"),
			cobranca(t, "INTERNET", 10000, "2026-10-10"),
			cobranca(t, "INTERNET", 10000, "2026-11-10"),
			cobranca(t, "INTERNET", c.valorAtual, "2026-12-10"),
		}
		itens := domain.DetectarAssinaturas(cobrancas, referencia(t))
		if len(itens) != 1 {
			t.Fatalf("valor %d: assinaturas = %+v, quer 1", c.valorAtual, itens)
		}
		if itens[0].Reajuste != c.quer {
			t.Errorf("valor %d: reajuste = %v, quer %v", c.valorAtual, itens[0].Reajuste, c.quer)
		}
	}
}

// TestDetectorSerieSobReajuste: a série anda do mês mais antigo para o mais
// recente. Alta acima de 5% só atravessa série já confirmada; queda, buraco ou
// mês desigual recomeçam a contagem. O último valor é o mês de referência.
func TestDetectorSerieSobReajuste(t *testing.T) {
	casos := []struct {
		nome     string
		valores  []int64
		quer     int
		reajuste bool
	}{
		{"alta antes de 3 meses", []int64{50, 50, 800}, 0, false},
		{"queda antes de 3 meses", []int64{100, 100, 5}, 0, false},
		{"queda depois de 3 meses", []int64{100, 100, 100, 5}, 0, false},
		{"alta depois de 3 meses", []int64{50, 50, 50, 80}, 1, true},
		{"alta depois de 3 meses mantem serie", []int64{10, 10, 10, 12, 12}, 1, false},
		{"alta com 2 meses antes", []int64{10, 10, 12, 12}, 0, false},
	}
	for _, c := range casos {
		var cobrancas []domain.Cobranca
		for i, v := range c.valores {
			mes := 12 - len(c.valores) + 1 + i
			cobrancas = append(cobrancas, cobranca(t, "INTERNET", v*100,
				time.Date(2026, time.Month(mes), 10, 0, 0, 0, 0, time.UTC).Format("2006-01-02")))
		}
		itens := domain.DetectarAssinaturas(cobrancas, referencia(t))
		if len(itens) != c.quer {
			t.Fatalf("%s: assinaturas = %+v, quer %d", c.nome, itens, c.quer)
		}
		if c.quer != 1 {
			continue
		}
		if itens[0].Reajuste != c.reajuste {
			t.Errorf("%s: reajuste = %v, quer %v", c.nome, itens[0].Reajuste, c.reajuste)
		}
		if c.nome == "alta depois de 3 meses mantem serie" && itens[0].Meses != 5 {
			t.Errorf("%s: meses = %d, quer 5", c.nome, itens[0].Meses)
		}
	}
}

// TestDetectorDuplicada: duas cobranças no mês de referência contra uma no
// anterior. Dois planos iguais todo mês não alertam.
func TestDetectorDuplicada(t *testing.T) {
	anterior := []domain.Cobranca{
		cobranca(t, "INTERNET", 10000, "2026-10-10"),
		cobranca(t, "INTERNET", 10000, "2026-11-10"),
	}
	itens := domain.DetectarAssinaturas(append(anterior,
		cobranca(t, "INTERNET", 10000, "2026-12-10"),
		cobranca(t, "INTERNET", 10000, "2026-12-11"),
	), referencia(t))
	if len(itens) != 1 || !itens[0].Duplicada {
		t.Fatalf("assinaturas = %+v, quer 1 duplicada", itens)
	}

	// Dois planos iguais todo mês: a contagem do mês não cresceu.
	var sempreDois []domain.Cobranca
	for _, dia := range []string{"2026-10-10", "2026-10-20", "2026-11-10", "2026-11-20", "2026-12-10", "2026-12-20"} {
		sempreDois = append(sempreDois, cobranca(t, "INTERNET", 10000, dia))
	}
	itens = domain.DetectarAssinaturas(sempreDois, referencia(t))
	if len(itens) != 1 || itens[0].Duplicada {
		t.Fatalf("assinaturas = %+v, quer 1 sem duplicada", itens)
	}
}

// TestDetectorInativa: última cobrança há mais de um mês deixa a assinatura
// inativa e fora dos totais.
func TestDetectorInativa(t *testing.T) {
	cobrancas := []domain.Cobranca{
		cobranca(t, "SPOTIFY", 2190, "2026-06-10"),
		cobranca(t, "SPOTIFY", 2190, "2026-07-10"),
		cobranca(t, "SPOTIFY", 2190, "2026-08-10"),
	}
	itens := domain.DetectarAssinaturas(cobrancas, referencia(t))
	if len(itens) != 1 || itens[0].Ativa {
		t.Fatalf("assinaturas = %+v, quer 1 inativa", itens)
	}
	totais := domain.TotaisAssinaturas(itens, nil)
	if totais != (domain.TotaisAssinatura{}) {
		t.Errorf("totais = %+v, quer zeros", totais)
	}
}

// TestTotaisAssinaturas: A7 com ignored e unused.
func TestTotaisAssinaturas(t *testing.T) {
	itens := []domain.Assinatura{
		{Chave: "netflix", Valor: 2990, Ativa: true},
		{Chave: "academia", Valor: 8990, Ativa: true},
		{Chave: "aluguel", Valor: 150000, Ativa: true},
		{Chave: "antiga", Valor: 5000, Ativa: false},
	}
	marcas := map[string]domain.MarcaAssinatura{
		"aluguel":  domain.MarcaIgnorada,
		"academia": domain.MarcaSemUso,
	}
	totais := domain.TotaisAssinaturas(itens, marcas)
	if totais.Mensal != 11980 || totais.Anual != 143760 || totais.SemUso != 8990 {
		t.Errorf("totais = %+v, quer mensal 11980, anual 143760, sem uso 8990", totais)
	}
}

// TestDetectorAcentoEMaiusculaNaMesmaChave: a chave normaliza as duas grafias.
func TestDetectorAcentoEMaiusculaNaMesmaChave(t *testing.T) {
	cobrancas := []domain.Cobranca{
		cobranca(t, "MERCADO SÃO JOÃO", 12000, "2026-10-10"),
		cobranca(t, "mercado sao joao", 12000, "2026-11-10"),
		cobranca(t, "Mercado São João", 12000, "2026-12-10"),
	}
	itens := domain.DetectarAssinaturas(cobrancas, referencia(t))
	if len(itens) != 1 {
		t.Fatalf("assinaturas = %+v, quer 1", itens)
	}
	if itens[0].Meses != 3 {
		t.Errorf("meses = %d, quer 3", itens[0].Meses)
	}
}

// TestDetectorOrdemFixa: valor decrescente e, no empate, a chave.
func TestDetectorOrdemFixa(t *testing.T) {
	var cobrancas []domain.Cobranca
	for _, nome := range []string{"B PLANO", "A PLANO", "C PLANO"} {
		for _, data := range []string{"2026-10-10", "2026-11-10", "2026-12-10"} {
			cobrancas = append(cobrancas, cobranca(t, nome, 5000, data))
		}
	}
	itens := domain.DetectarAssinaturas(cobrancas, referencia(t))
	if len(itens) != 3 {
		t.Fatalf("assinaturas = %+v, quer 3", itens)
	}
	if itens[0].Chave != "a plano" || itens[1].Chave != "b plano" || itens[2].Chave != "c plano" {
		t.Errorf("ordem = %q, %q, %q", itens[0].Chave, itens[1].Chave, itens[2].Chave)
	}
}

// TestDetectorReajusteNoMesDeReferenciaMantemSerie: A4 — o reajuste no próprio
// mês de referência vira alerta e não apaga a série já confirmada.
func TestDetectorReajusteNoMesDeReferenciaMantemSerie(t *testing.T) {
	for _, refValor := range []int64{4490, 5590} {
		var cobrancas []domain.Cobranca
		for _, data := range []string{"2026-07-10", "2026-08-10", "2026-09-10", "2026-10-10", "2026-11-10"} {
			cobrancas = append(cobrancas, cobranca(t, "ACADEMIA", 3990, data))
		}
		cobrancas = append(cobrancas, cobranca(t, "ACADEMIA", refValor, "2026-12-10"))

		itens := domain.DetectarAssinaturas(cobrancas, referencia(t))
		if len(itens) != 1 {
			t.Fatalf("ref %d: assinaturas = %+v, quer 1", refValor, itens)
		}
		if !itens[0].Reajuste {
			t.Errorf("ref %d: reajuste = false, quer true", refValor)
		}
		if itens[0].Meses != 6 {
			t.Errorf("ref %d: meses = %d, quer 6", refValor, itens[0].Meses)
		}
	}
}
