package domain

import (
	"math/big"
	"time"
)

// Etapas de progresso de uma meta, em basis points.
var marcosMeta = []int{25, 50, 75, 100}

// Passos de arredondamento virtual aceitos (em centavos).
var passosTrocoValidos = map[Cents]bool{0: true, 100: true, 500: true, 1000: true}

// MetaPrazo é o que o domínio precisa saber de uma meta para ratear aportes:
// o identificador e o peso do prazo (maior peso = prazo mais próximo).
type MetaPrazo struct {
	ID   string
	Peso int64
}

// SugestaoAporte é uma alocação sugerida da sobra mensal.
type SugestaoAporte struct {
	Destino string
	Valor   Cents
	Motivo  string
}

// MensalNecessario calcula quanto separar por mês para atingir o alvo no prazo.
// Teto inteiro: qualquer fração de centavo vira um centavo a mais.
func MensalNecessario(target, current Cents, mesesRestantes int) Cents {
	faltante := target - current
	if faltante <= 0 {
		return 0
	}
	if mesesRestantes <= 0 {
		return faltante
	}
	m := Cents(mesesRestantes)
	return (faltante + m - 1) / m
}

// MesesRestantes conta os meses de hoje até o prazo, contando o mês corrente
// como cheio quando o prazo cai depois do dia de hoje. Prazo passado devolve
// zero ou negativo (o chamador trata como "sem prazo").
func MesesRestantes(hoje, deadline time.Time) int {
	meses := (deadline.Year()-hoje.Year())*12 + (int(deadline.Month()) - int(hoje.Month()))
	if meses < 0 {
		return meses
	}
	if meses == 0 && deadline.Before(hoje) {
		return -1
	}
	if deadline.Day() > hoje.Day() {
		meses++
	}
	return meses
}

// ReservaAlvo calcula a média mensal de despesas dos últimos 6 meses completos
// e o alvo da reserva de emergência para months meses.
func ReservaAlvo(totais6Meses []Cents, months int) (Cents, Cents, error) {
	var soma Cents
	for _, t := range totais6Meses {
		prox, err := addChecked(soma, t)
		if err != nil {
			return 0, 0, err
		}
		soma = prox
	}
	// Teto inteiro da divisão por 6.
	media := soma / 6
	if soma%6 != 0 && soma >= 0 {
		media++
	}
	if months < 1 || months > 36 {
		return media, 0, ErrInvalidAmount
	}
	alvo, err := addChecked(0, media)
	if err != nil {
		return media, 0, err
	}
	for i := 1; i < months; i++ {
		alvo, err = addChecked(alvo, media)
		if err != nil {
			return media, 0, err
		}
	}
	if alvo > MaxSafeCents {
		return media, 0, ErrOverflow
	}
	return media, alvo, nil
}

// TrocoVirtual soma o troco virtual de cada despesa para o passo escolhido.
func TrocoVirtual(despesas []Cents, step Cents) (Cents, error) {
	if !passosTrocoValidos[step] {
		return 0, ErrInvalidAmount
	}
	if step == 0 {
		return 0, nil
	}
	var total Cents
	for _, a := range despesas {
		parcela := (step - (a % step)) % step
		prox, err := addChecked(total, parcela)
		if err != nil {
			return 0, err
		}
		total = prox
	}
	return trocoJSSeguro(total)
}

// trocoJSSeguro barra o total que o navegador não representa (|2^53-1|).
// Existe separado só para o teste de tabela alcançar o teto: somar trocos
// nunca chega perto do limite com passos de 100, 500 ou 1000 centavos.
func trocoJSSeguro(total Cents) (Cents, error) {
	if !total.IsJSSafe() {
		return 0, ErrOverflow
	}
	return total, nil
}

// SugerirAportes cobre primeiro o déficit da reserva e rateia o resto entre as
// metas proporcionalmente ao peso do prazo, distribuindo os centavos restantes
// em ordem de peso (soma exata: nada sobra, nada se cria).
func SugerirAportes(sobra Cents, deficitReserva Cents, metas []MetaPrazo) []SugestaoAporte {
	sugestoes := make([]SugestaoAporte, 0, len(metas)+1)
	if sobra <= 0 {
		return sugestoes
	}
	restante := sobra
	if deficitReserva > 0 && restante > 0 {
		valor := deficitReserva
		if valor > restante {
			valor = restante
		}
		sugestoes = append(sugestoes, SugestaoAporte{Destino: "emergency_fund", Valor: valor, Motivo: "reserva"})
		restante -= valor
	}
	if restante <= 0 || len(metas) == 0 {
		return sugestoes
	}

	// Peso e produto podem estourar int64: o rateio é feito em math/big.
	somaPesos := new(big.Int)
	for _, m := range metas {
		if m.Peso > 0 {
			somaPesos.Add(somaPesos, big.NewInt(m.Peso))
		}
	}
	if somaPesos.Sign() <= 0 {
		return sugestoes
	}

	valores := make([]Cents, len(metas))
	var distribuido Cents
	sobraBig := big.NewInt(int64(restante))
	for i, m := range metas {
		if m.Peso <= 0 {
			continue
		}
		produto := new(big.Int).Mul(sobraBig, big.NewInt(m.Peso))
		valores[i] = Cents(produto.Quo(produto, somaPesos).Int64())
		distribuido += valores[i]
	}
	// Maior resto: distribui os poucos centavos na ordem de peso.
	ordem := make([]int, len(metas))
	for i := range metas {
		ordem[i] = i
	}
	for i := 1; i < len(ordem); i++ {
		for j := i; j > 0 && metas[ordem[j]].Peso > metas[ordem[j-1]].Peso; j-- {
			ordem[j], ordem[j-1] = ordem[j-1], ordem[j]
		}
	}
	for k := 0; distribuido < restante; k++ {
		i := ordem[k%len(ordem)]
		if metas[i].Peso <= 0 {
			continue
		}
		valores[i]++
		distribuido++
	}
	for i, m := range metas {
		if valores[i] > 0 {
			sugestoes = append(sugestoes, SugestaoAporte{Destino: m.ID, Valor: valores[i], Motivo: "prazo"})
		}
	}
	return sugestoes
}

// MarcosProgresso calcula o progresso em basis points e os marcos atingidos.
// Usa math/big para não estourar em valores próximos de MaxSafeCents.
func MarcosProgresso(current, target Cents) (int64, []int, *int) {
	if target <= 0 {
		return 0, nil, nil
	}
	if current <= 0 {
		return 0, nil, intPtr(25)
	}
	if current >= target {
		return 10000, append([]int(nil), marcosMeta...), nil
	}
	bp := new(big.Int).Mul(big.NewInt(int64(current)), big.NewInt(10000))
	bp.Quo(bp, big.NewInt(int64(target)))
	progressBp := bp.Int64()

	atingidos := make([]int, 0, len(marcosMeta))
	for _, m := range marcosMeta {
		if progressBp >= int64(m)*100 {
			atingidos = append(atingidos, m)
		}
	}
	for _, m := range marcosMeta {
		if progressBp < int64(m)*100 {
			return progressBp, atingidos, intPtr(m)
		}
	}
	return progressBp, atingidos, nil
}

func intPtr(v int) *int { return &v }
