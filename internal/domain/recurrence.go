package domain

import (
	"errors"
	"fmt"
)

// Erros da recorrência. Sentinelas para o chamador distinguir a regra violada.
var (
	ErrRecurrenceKind     = errors.New("tipo de recorrência inválido")
	ErrRecurrenceAmount   = errors.New("valor da recorrência deve ser positivo")
	ErrRecurrenceAccount  = errors.New("recorrência exige exatamente uma conta ou um cartão")
	ErrRecurrenceEnd      = errors.New("fim da recorrência anterior ao início")
	ErrRecurrenceCalendar = errors.New("competência da recorrência inválida")
)

// MaxOcorrenciasPorSerie é o total máximo de ocorrências por série.
//
// Decisão do Padre Néon: 60 é provisório e substitui o teto de 120 por chamada.
// Fica numa constante única, nomeada, para a mudança ser um só lugar.
const MaxOcorrenciasPorSerie = 60

// HorizonteMeses é quantos meses à frente a geração alcança a partir de hoje.
const HorizonteMeses = 12

// TipoRecorrencia é o tipo de uma recorrência.
type TipoRecorrencia string

const (
	// RecorrenciaFixa é o valor igual todo mês (aluguel, assinatura).
	RecorrenciaFixa TipoRecorrencia = "fixa"
	// RecorrenciaVariavel é o valor estimado, ajustado a cada competência.
	RecorrenciaVariavel TipoRecorrencia = "variavel"
)

// Valido informa se o tipo é conhecido.
func (t TipoRecorrencia) Valido() bool {
	return t == RecorrenciaFixa || t == RecorrenciaVariavel
}

// Recurrence é a regra de uma despesa que se repete todo mês.
type Recurrence struct {
	// Tipo é fixa ou variável.
	Tipo TipoRecorrencia
	// Valor é o valor previsto por competência, em centavos.
	Valor Cents
	// Dia é o dia do mês da competência, de 1 a 31.
	Dia int
	// ContaID e CartaoID são exclusivos: exatamente um deve estar preenchido.
	ContaID  int64
	CartaoID int64
	// Inicio e Fim delimitam as competências. Fim zero significa sem fim.
	Inicio Calendar
	Fim    Calendar
}

// TemFim informa se a recorrência tem competência final.
func (r Recurrence) TemFim() bool {
	return r.Fim.Year != 0 || r.Fim.Month != 0
}

// Validate confere a regra inteira.
func (r Recurrence) Validate() error {
	if !r.Tipo.Valido() {
		return fmt.Errorf("%w: %q", ErrRecurrenceKind, string(r.Tipo))
	}
	if r.Valor <= 0 {
		return fmt.Errorf("%w: %d", ErrRecurrenceAmount, r.Valor)
	}
	// Valor acima de 2^53-1 nao sobrevive ao JSON do navegador (money.go).
	if !r.Valor.IsJSSafe() {
		return fmt.Errorf("%w: %d acima do limite seguro para o front", ErrRecurrenceAmount, r.Valor)
	}
	if r.Dia < 1 || r.Dia > 31 {
		return fmt.Errorf("%w: dia %d da recorrência", ErrInvalidDay, r.Dia)
	}
	if (r.ContaID == 0) == (r.CartaoID == 0) {
		return fmt.Errorf("%w: conta=%d cartão=%d", ErrRecurrenceAccount, r.ContaID, r.CartaoID)
	}
	// Inicio invalido antes de comparar: Inicio zero compararia como "antes de
	// tudo" e geraria 60 competencias a partir do ano 0 sem erro nenhum.
	if !r.Inicio.Valido() {
		return fmt.Errorf("%w: início %s", ErrRecurrenceCalendar, r.Inicio)
	}
	if r.TemFim() {
		if !r.Fim.Valido() {
			return fmt.Errorf("%w: fim %s", ErrRecurrenceCalendar, r.Fim)
		}
		if comparaCalendar(r.Fim, r.Inicio) < 0 {
			return fmt.Errorf("%w: início %s, fim %s", ErrRecurrenceEnd, r.Inicio, r.Fim)
		}
	}
	return nil
}

// Valido informa se a competencia e um ano/mes plausivel.
func (c Calendar) Valido() bool {
	return c.Year >= 1900 && c.Year <= 9999 && c.Month >= 1 && c.Month <= 12
}

// comparaCalendar devolve -1, 0 ou 1 comparando ano e mês.
func comparaCalendar(a, b Calendar) int {
	if a.Year != b.Year {
		if a.Year < b.Year {
			return -1
		}
		return 1
	}
	if a.Month != b.Month {
		if a.Month < b.Month {
			return -1
		}
		return 1
	}
	return 0
}

// Competencias gera as competências a criar, de `depois` (exclusivo) até
// `hoje + HorizonteMeses` (inclusivo), respeitando Fim e o MaxOcorrenciasPorSerie.
//
// `depois` é a última competência já gerada (zero quando nenhuma). A retomada
// começa depois dela, e não do início: começar do início deixaria o horizonte
// inatingível para séries com mais competências que o teto.
//
// `jaGeradas` é quantas ocorrências a série já tem, para o teto ser do TOTAL da
// série, e não por chamada. A função é pura: não lê relógio nem banco.
func (r Recurrence) Competencias(hoje, depois Calendar, jaGeradas int) ([]Calendar, error) {
	if err := r.Validate(); err != nil {
		return nil, err
	}
	if jaGeradas < 0 {
		return nil, fmt.Errorf("%w: já geradas = %d", ErrRecurrenceAmount, jaGeradas)
	}

	limite := hoje
	for i := 0; i < HorizonteMeses; i++ {
		limite = limite.Next()
	}
	if r.TemFim() && comparaCalendar(r.Fim, limite) < 0 {
		limite = r.Fim
	}

	atual := r.Inicio
	if comparaCalendar(depois, r.Inicio) >= 0 {
		atual = depois.Next()
	}

	var out []Calendar
	for comparaCalendar(atual, limite) <= 0 {
		if jaGeradas+len(out) >= MaxOcorrenciasPorSerie {
			break
		}
		out = append(out, atual)
		atual = atual.Next()
	}
	return out, nil
}

// DataDaCompetencia devolve o dia efetivo de uma competência, ajustando 31 para
// o último dia do mês (28 ou 29 em fevereiro, 30 em abril).
func (r Recurrence) DataDaCompetencia(c Calendar) (int, error) {
	return c.ClampDay(r.Dia)
}
