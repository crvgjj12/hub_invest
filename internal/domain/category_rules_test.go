package domain_test

import (
	"testing"
	"time"

	"github.com/crvgjj12/hub_invest/internal/domain"
	"github.com/google/uuid"
)

func TestNormalizarDescricao(t *testing.T) {
	casos := []struct{ entrada, quer string }{
		{"  PADARIA  São João ", "padaria sao joao"},
		{"AÇÚCAR", "acucar"},
		{"  café\tcom   leite\n", "cafe com leite"},
		{"", ""},
		{"Pão", "pao"},
	}
	for _, c := range casos {
		if got := domain.NormalizarDescricao(c.entrada); got != c.quer {
			t.Errorf("NormalizarDescricao(%q) = %q, quer %q", c.entrada, got, c.quer)
		}
	}
}

func TestCasarRegra(t *testing.T) {
	antiga := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	recente := antiga.Add(24 * time.Hour)
	id1 := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	id2 := uuid.MustParse("00000000-0000-0000-0000-000000000002")
	id3 := uuid.MustParse("00000000-0000-0000-0000-000000000003")
	catA := uuid.MustParse("aaaaaaaa-0000-0000-0000-000000000001")
	catB := uuid.MustParse("bbbbbbbb-0000-0000-0000-000000000002")

	regra := func(id uuid.UUID, padrao string, cat uuid.UUID, criada time.Time, arquivada bool) domain.RegraCategoria {
		return domain.RegraCategoria{ID: id, PadraoNorm: padrao, CategoriaID: cat, CriadaEm: criada, CategoriaArquivada: arquivada}
	}

	casos := []struct {
		nome      string
		descricao string
		regras    []domain.RegraCategoria
		quer      uuid.UUID
		achou     bool
	}{
		{
			"casa por contem",
			"padaria sao joao",
			[]domain.RegraCategoria{regra(id1, "padaria", catA, antiga, false)},
			catA, true,
		},
		{
			"padrao mais longo vence",
			"padaria sao joao",
			[]domain.RegraCategoria{
				regra(id1, "padaria", catA, antiga, false),
				regra(id2, "padaria sao joao", catB, recente, false),
			},
			catB, true,
		},
		{
			"empate vai para a mais antiga",
			"padaria sao joao",
			[]domain.RegraCategoria{
				regra(id2, "padaria", catB, recente, false),
				regra(id1, "padaria", catA, antiga, false),
			},
			catA, true,
		},
		{
			"empate desempata pelo menor id",
			"padaria sao joao",
			[]domain.RegraCategoria{
				regra(id2, "padaria", catB, antiga, false),
				regra(id1, "padaria", catA, antiga, false),
			},
			catA, true,
		},
		{
			"categoria arquivada e ignorada",
			"padaria sao joao",
			[]domain.RegraCategoria{
				regra(id2, "padaria sao joao", catB, recente, true),
				regra(id1, "padaria", catA, antiga, false),
			},
			catA, true,
		},
		{
			"sem casamento",
			"mercado",
			[]domain.RegraCategoria{regra(id3, "padaria", catA, antiga, false)},
			uuid.Nil, false,
		},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			got, achou := domain.CasarRegra(c.descricao, c.regras)
			if achou != c.achou {
				t.Fatalf("achou = %v, quer %v", achou, c.achou)
			}
			if achou && got.CategoriaID != c.quer {
				t.Errorf("categoria = %v, quer %v", got.CategoriaID, c.quer)
			}
		})
	}
}

func TestSugestoesDeRegra(t *testing.T) {
	catA := uuid.MustParse("aaaaaaaa-0000-0000-0000-000000000001")
	catB := uuid.MustParse("bbbbbbbb-0000-0000-0000-000000000002")
	correcao := func(p string, c uuid.UUID) domain.Correcao {
		return domain.Correcao{PatternNorm: p, CategoriaID: c}
	}

	casos := []struct {
		nome      string
		correcoes []domain.Correcao
		regras    map[string]bool
		dispensa  map[string]bool
		quer      []domain.SugestaoRegra
	}{
		{
			"duas correcoes nao sugerem",
			[]domain.Correcao{correcao("padaria", catA), correcao("padaria", catA)},
			nil, nil, nil,
		},
		{
			"tres correcoes iguais sugerem",
			[]domain.Correcao{correcao("Padaria", catA), correcao("PADARIA", catA), correcao(" padaria ", catA)},
			nil, nil,
			[]domain.SugestaoRegra{{Pattern: "padaria", CategoriaID: catA, Correcoes: 3}},
		},
		{
			"tres correcoes para categorias diferentes nao somam",
			[]domain.Correcao{correcao("padaria", catA), correcao("padaria", catA), correcao("padaria", catB)},
			nil, nil, nil,
		},
		{
			"padrao com regra existente some",
			[]domain.Correcao{correcao("padaria", catA), correcao("padaria", catA), correcao("padaria", catA)},
			map[string]bool{"padaria": true}, nil, nil,
		},
		{
			"dispensada some",
			[]domain.Correcao{correcao("padaria", catA), correcao("padaria", catA), correcao("padaria", catA)},
			nil,
			map[string]bool{domain.ChaveSugestao("padaria", catA): true},
			nil,
		},
		{
			"ordena por contagem desc e padrao asc",
			[]domain.Correcao{
				correcao("uber", catA), correcao("uber", catA), correcao("uber", catA),
				correcao("padaria", catA), correcao("padaria", catA), correcao("padaria", catA),
				correcao("padaria", catA),
			},
			nil, nil,
			[]domain.SugestaoRegra{
				{Pattern: "padaria", CategoriaID: catA, Correcoes: 4},
				{Pattern: "uber", CategoriaID: catA, Correcoes: 3},
			},
		},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			got := domain.SugestoesDeRegra(c.correcoes, c.regras, c.dispensa)
			if len(got) != len(c.quer) {
				t.Fatalf("sugestoes = %v, quer %v", got, c.quer)
			}
			for i := range got {
				if got[i] != c.quer[i] {
					t.Errorf("sugestao %d = %+v, quer %+v", i, got[i], c.quer[i])
				}
			}
		})
	}
}

func TestPareceDuplicada(t *testing.T) {
	conta := uuid.MustParse("11111111-0000-0000-0000-000000000001")
	outraConta := uuid.MustParse("11111111-0000-0000-0000-000000000002")
	cartao := uuid.MustParse("22222222-0000-0000-0000-000000000001")
	dia := time.Date(2026, 1, 31, 10, 0, 0, 0, time.UTC)

	candidato := func(kind string, amount domain.Cents, data time.Time, desc string, accountID, cardID *uuid.UUID) domain.CandidatoDuplicado {
		return domain.CandidatoDuplicado{Kind: kind, Amount: amount, Data: data, DescricaoNorm: desc, AccountID: accountID, CardID: cardID}
	}

	casos := []struct {
		nome string
		a, b domain.CandidatoDuplicado
		quer bool
	}{
		{"mesma conta, mesmo dia, mesma descricao", candidato("expense", 1000, dia, "padaria sao joao", &conta, nil), candidato("expense", 1000, dia, "padaria sao joao", &conta, nil), true},
		{"um dia de diferenca", candidato("expense", 1000, dia, "padaria", &conta, nil), candidato("expense", 1000, dia.Add(24*time.Hour), "padaria", &conta, nil), true},
		{"dois dias de diferenca", candidato("expense", 1000, dia, "padaria", &conta, nil), candidato("expense", 1000, dia.Add(48*time.Hour), "padaria", &conta, nil), false},
		{"tipo diferente", candidato("expense", 1000, dia, "padaria", &conta, nil), candidato("income", 1000, dia, "padaria", &conta, nil), false},
		{"valor diferente", candidato("expense", 1000, dia, "padaria", &conta, nil), candidato("expense", 1001, dia, "padaria", &conta, nil), false},
		{"contas diferentes", candidato("expense", 1000, dia, "padaria", &conta, nil), candidato("expense", 1000, dia, "padaria", &outraConta, nil), false},
		{"mesmo cartao", candidato("expense", 1000, dia, "padaria", nil, &cartao), candidato("expense", 1000, dia, "padaria", nil, &cartao), true},
		{"conta e cartao nulos nao casam", candidato("expense", 1000, dia, "padaria", nil, nil), candidato("expense", 1000, dia, "padaria", nil, nil), false},
		{"jaccard acima de meio", candidato("expense", 1000, dia, "padaria sao joao ltda", &conta, nil), candidato("expense", 1000, dia, "padaria sao joao", &conta, nil), true},
		{"descricao diferente", candidato("expense", 1000, dia, "padaria", &conta, nil), candidato("expense", 1000, dia, "posto de gasolina", &conta, nil), false},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if got := domain.PareceDuplicada(c.a, c.b); got != c.quer {
				t.Errorf("PareceDuplicada = %v, quer %v", got, c.quer)
			}
		})
	}
}
