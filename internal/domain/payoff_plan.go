package domain

import "sort"

// maxMesesPlano é o teto do laço mensal (D8).
const maxMesesPlano = 600

// Regras D7 e D8 do épico de dívidas: bola de neve e avalanche em funções puras.
//
// A ordem é fixada no primeiro dia e não muda no meio. O orçamento é fixo: a
// parcela da dívida quitada continua no jogo. Tudo em centavos inteiros.

// Estrategia é a ordem de ataque das dívidas (D7).
type Estrategia int

const (
	// EstrategiaBolaDeNeve ataca o menor saldo.
	EstrategiaBolaDeNeve Estrategia = iota + 1
	// EstrategiaAvalanche ataca a maior taxa mensal.
	EstrategiaAvalanche
)

// Motivos de D8 (fora do plano), como vão no contrato.
const (
	MotivoConsorcio          = "consorcio"
	MotivoSemTaxa            = "sem_taxa"
	MotivoParcelaAbaixoJuros = "parcela_abaixo_dos_juros"
)

// DividaDoPlano é a dívida de entrada das estratégias.
type DividaDoPlano struct {
	ID        string
	Saldo     Cents
	Parcela   Cents
	TaxaBp    int
	Periodo   PeriodoTaxa
	Consorcio bool
}

// ForaDoPlano é uma dívida que D8 deixa de fora.
type ForaDoPlano struct {
	DividaID string
	Motivo   string
}

// QuitacaoDeDivida diz em que mês a dívida fechou.
type QuitacaoDeDivida struct {
	DividaID string
	Mes      int
}

// PlanoQuitacao é o resultado de uma estratégia.
type PlanoQuitacao struct {
	Ordem       []string
	Meses       int
	TotalJuros  Cents
	Quitacoes   []QuitacaoDeDivida
	ForaDoPlano []ForaDoPlano
}

// dividaNoPlano é a dívida já validada e com a taxa mensal resolvida.
type dividaNoPlano struct {
	id      string
	saldo   Cents
	parcela Cents
	taxa    int64
}

// PlanejarBase paga só a parcela de cada dívida, sem estratégia: é o ponto de
// comparação. São as parcelas mínimas até zerar, mês a mês.
func PlanejarBase(dividas []DividaDoPlano) (PlanoQuitacao, error) {
	noPlano, fora, err := prepararDividas(dividas)
	if err != nil {
		return PlanoQuitacao{}, err
	}
	plano := PlanoQuitacao{ForaDoPlano: fora}
	if len(noPlano) == 0 {
		return plano, nil
	}
	// Na base cada uma paga a própria parcela: a ordem não importa e o
	// contrato devolve `order` vazio.
	estado := fazerEstado(noPlano)
	for mes := 1; ; mes++ {
		abertas := 0
		for i := range estado {
			if estado[i].saldo == 0 {
				continue
			}
			abertas++
			juros, err := JurosDoMes(estado[i].saldo, estado[i].taxa)
			if err != nil {
				return PlanoQuitacao{}, err
			}
			saldo, err := addChecked(estado[i].saldo, juros)
			if err != nil {
				return PlanoQuitacao{}, ErrOverflow
			}
			total, err := addChecked(plano.TotalJuros, juros)
			if err != nil {
				return PlanoQuitacao{}, ErrOverflow
			}
			plano.TotalJuros = total
			pago := min(estado[i].parcela, saldo)
			estado[i].saldo = saldo - pago
			if estado[i].saldo == 0 {
				plano.Quitacoes = append(plano.Quitacoes, QuitacaoDeDivida{DividaID: estado[i].id, Mes: mes})
			}
		}
		if abertas == 0 {
			break
		}
		// D8: o teto vale para o mês seguinte; quitar exatamente no 600 é válido.
		if mes > maxMesesPlano {
			return PlanoQuitacao{}, ErrPrazoInvalido
		}
		plano.Meses = mes
	}
	return plano, nil
}

// PlanejarQuitacao aplica a estratégia escolhida com o orçamento extra.
func PlanejarQuitacao(dividas []DividaDoPlano, extraMensal Cents, estrategia Estrategia) (PlanoQuitacao, error) {
	if extraMensal < 0 {
		return PlanoQuitacao{}, ErrInvalidAmount
	}
	if estrategia != EstrategiaBolaDeNeve && estrategia != EstrategiaAvalanche {
		return PlanoQuitacao{}, ErrUnknownKind
	}
	noPlano, fora, err := prepararDividas(dividas)
	if err != nil {
		return PlanoQuitacao{}, err
	}
	plano := PlanoQuitacao{ForaDoPlano: fora}
	if len(noPlano) == 0 {
		return plano, nil
	}
	ordenar(noPlano, estrategia)
	for _, d := range noPlano {
		plano.Ordem = append(plano.Ordem, d.id)
	}

	estado := fazerEstado(noPlano)
	quitadas := make(map[string]bool, len(estado))
	for mes := 1; ; mes++ {
		abertas := 0
		var sobra Cents

		// Juros e parcelas mínimas de todo mundo.
		for i := range estado {
			if estado[i].saldo == 0 {
				continue
			}
			abertas++
			juros, err := JurosDoMes(estado[i].saldo, estado[i].taxa)
			if err != nil {
				return PlanoQuitacao{}, err
			}
			saldo, err := addChecked(estado[i].saldo, juros)
			if err != nil {
				return PlanoQuitacao{}, ErrOverflow
			}
			total, err := addChecked(plano.TotalJuros, juros)
			if err != nil {
				return PlanoQuitacao{}, ErrOverflow
			}
			plano.TotalJuros = total
			pago := min(estado[i].parcela, saldo)
			estado[i].saldo = saldo - pago
			sobra += estado[i].parcela - pago
		}
		if abertas == 0 {
			break
		}
		// D8: o teto vale para o mês seguinte; quitar exatamente no 600 é válido.
		if mes > maxMesesPlano {
			return PlanoQuitacao{}, ErrPrazoInvalido
		}

		// Orçamento: o extra mais as parcelas que já foram liberadas.
		orcamento := extraMensal
		for i := range estado {
			if quitadas[estado[i].id] {
				var err error
				if orcamento, err = addChecked(orcamento, estado[i].parcela); err != nil {
					return PlanoQuitacao{}, ErrOverflow
				}
			}
		}
		// D7: no mês da quitação a parcela mínima não é gasta inteira; a sobra
		// também entra no orçamento, em vez de sumir.
		if orcamento, err = addChecked(orcamento, sobra); err != nil {
			return PlanoQuitacao{}, ErrOverflow
		}
		// Da primeira ainda aberta para baixo, na ordem do primeiro dia.
		for i := range estado {
			if orcamento == 0 {
				break
			}
			if estado[i].saldo == 0 {
				continue
			}
			pago := min(orcamento, estado[i].saldo)
			estado[i].saldo -= pago
			orcamento -= pago
		}

		for i := range estado {
			if estado[i].saldo == 0 && !quitadas[estado[i].id] {
				quitadas[estado[i].id] = true
				plano.Quitacoes = append(plano.Quitacoes, QuitacaoDeDivida{DividaID: estado[i].id, Mes: mes})
			}
		}
		plano.Meses = mes
	}
	return plano, nil
}

// prepararDividas resolve a taxa mensal e separa o que D8 deixa de fora.
// Quando todas ficam de fora, o plano é vazio e não há erro.
func prepararDividas(dividas []DividaDoPlano) ([]dividaNoPlano, []ForaDoPlano, error) {
	var noPlano []dividaNoPlano
	var fora []ForaDoPlano
	for _, d := range dividas {
		if d.Consorcio {
			fora = append(fora, ForaDoPlano{DividaID: d.ID, Motivo: MotivoConsorcio})
			continue
		}
		if d.Saldo <= 0 {
			continue // dívida já quitada: não entra na ordem
		}
		taxa, err := TaxaMensal(d.TaxaBp, d.Periodo)
		if err != nil {
			return nil, nil, err
		}
		if taxa == 0 {
			fora = append(fora, ForaDoPlano{DividaID: d.ID, Motivo: MotivoSemTaxa})
			continue
		}
		juros, err := JurosDoMes(d.Saldo, taxa)
		if err != nil {
			return nil, nil, err
		}
		if d.Parcela <= juros {
			fora = append(fora, ForaDoPlano{DividaID: d.ID, Motivo: MotivoParcelaAbaixoJuros})
			continue
		}
		noPlano = append(noPlano, dividaNoPlano{id: d.ID, saldo: d.Saldo, parcela: d.Parcela, taxa: taxa})
	}
	return noPlano, fora, nil
}

// ordenar aplica D7: bola de neve pelo menor saldo, avalanche pela maior taxa
// mensal. Empate cai no outro critério e depois no id, para ser determinístico.
func ordenar(dividas []dividaNoPlano, estrategia Estrategia) {
	sort.Slice(dividas, func(i, j int) bool {
		a, b := dividas[i], dividas[j]
		if estrategia == EstrategiaAvalanche && a.taxa != b.taxa {
			return a.taxa > b.taxa
		}
		if estrategia == EstrategiaBolaDeNeve && a.saldo != b.saldo {
			return a.saldo < b.saldo
		}
		if a.taxa != b.taxa {
			return a.taxa > b.taxa
		}
		if a.saldo != b.saldo {
			return a.saldo < b.saldo
		}
		return a.id < b.id
	})
}

func fazerEstado(dividas []dividaNoPlano) []dividaNoPlano {
	estado := make([]dividaNoPlano, len(dividas))
	copy(estado, dividas)
	return estado
}
