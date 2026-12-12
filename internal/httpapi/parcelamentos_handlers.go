package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// Handlers de parcelamentos (B09). O handler só traduz: a divisão em parcelas,
// as faturas e o `user_id` ficam no serviço e no contexto. Os erros devolvidos
// têm texto fixo: nada de `err.Error()` do serviço ou do decodificador na
// resposta.

const limiteCorpoParcelamento = 1 << 20

// PreviewInstallments calcula as parcelas sem gravar nada.
//
// O contrato da prévia não traz data: a competência da primeira parcela é o
// mês corrente.
func (s *Server) PreviewInstallments(w http.ResponseWriter, r *http.Request) {
	if _, ok := UserIDDoContexto(r.Context()); !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.parcelamentos == nil {
		notImplemented(w)
		return
	}

	var corpo InstallmentPreviewRequest
	if err := DecodificarCorpo(r, &corpo, limiteCorpoParcelamento); err != nil {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo da requisição inválido")
		return
	}
	inicio := 1
	if corpo.StartNumber != nil {
		inicio = *corpo.StartNumber
	}
	if !parcelamentoValido(int64(corpo.Total), corpo.Count, inicio) {
		responderParcelamentoInvalido(w)
		return
	}

	partes, err := s.parcelamentos.Previa(int64(corpo.Total), corpo.Count, inicio, time.Now().UTC())
	if err != nil {
		responderErroParcelamento(w, err)
		return
	}
	saida := InstallmentPreview{
		Total: Cents(corpo.Total),
		Count: corpo.Count,
		Parts: make([]InstallmentPart, 0, len(partes)),
	}
	for _, p := range partes {
		saida.Parts = append(saida.Parts, InstallmentPart{
			Number:      p.Number,
			Amount:      CentsPositive(p.Amount),
			Competencia: Competencia(p.Competencia),
		})
	}
	writeJSON(w, http.StatusOK, saida)
}

// CreateInstallments cria o plano e as parcelas numa transação do banco.
func (s *Server) CreateInstallments(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.parcelamentos == nil {
		notImplemented(w)
		return
	}

	var corpo InstallmentCreate
	if err := DecodificarCorpo(r, &corpo, limiteCorpoParcelamento); err != nil {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo da requisição inválido")
		return
	}
	inicio := 1
	if corpo.StartNumber != nil {
		inicio = *corpo.StartNumber
	}
	if !parcelamentoValido(int64(corpo.Total), corpo.Count, inicio) {
		responderParcelamentoInvalido(w)
		return
	}
	if corpo.Description != nil && len([]rune(*corpo.Description)) > 500 {
		responderParcelamentoInvalido(w)
		return
	}

	// cardId e firstDate são obrigatórios no contrato; ausentes, o
	// decodificador entrega o valor zero.
	if uuid.UUID(corpo.CardId) == uuid.Nil || corpo.FirstDate.Time.IsZero() {
		responderParcelamentoInvalido(w)
		return
	}

	entrada := app.ParcelamentoEntrada{
		CartaoID:     uuid.UUID(corpo.CardId),
		Descricao:    corpo.Description,
		Total:        int64(corpo.Total),
		Count:        corpo.Count,
		StartNumber:  inicio,
		PrimeiraData: corpo.FirstDate.Time,
	}
	if corpo.CategoryId != nil {
		c := uuid.UUID(*corpo.CategoryId)
		entrada.CategoriaID = &c
	}

	plano, err := s.parcelamentos.Criar(r.Context(), userID, entrada)
	if err != nil {
		responderErroParcelamento(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, parcelamentoParaContrato(*plano))
}

// CancelInstallments remove o plano e as parcelas ainda não pagas.
func (s *Server) CancelInstallments(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.parcelamentos == nil {
		notImplemented(w)
		return
	}
	if err := s.parcelamentos.Cancelar(r.Context(), userID, uuid.UUID(id)); err != nil {
		responderErroParcelamento(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// parcelamentoValido confere as faixas do contrato antes de chamar o serviço.
func parcelamentoValido(total int64, count, inicio int) bool {
	return total > 0 && count >= 1 && count <= 48 && inicio >= 1 && inicio <= count
}

func responderParcelamentoInvalido(w http.ResponseWriter) {
	WriteError(w, http.StatusUnprocessableEntity, "parcelamento_invalido",
		"parcelamento inválido: confira total, número de parcelas e parcela inicial")
}

// responderErroParcelamento traduz o erro do serviço em texto fixo.
func responderErroParcelamento(w http.ResponseWriter, err error) {
	var refErr *app.ErroDeReferencia
	switch {
	case errors.Is(err, app.ErrNaoEncontrado), errors.As(err, &refErr):
		WriteError(w, http.StatusNotFound, "nao_encontrado", "registro não encontrado")
	case errors.Is(err, app.ErrCampoInvalido), errors.Is(err, app.ErrRegraDeNegocio):
		responderParcelamentoInvalido(w)
	default:
		WriteError(w, http.StatusInternalServerError, "erro_interno", "erro ao processar a requisição")
	}
}

func parcelamentoParaContrato(p app.Parcelamento) InstallmentPlan {
	transacoes := make([]Transaction, 0, len(p.Transacoes))
	for _, t := range p.Transacoes {
		transacoes = append(transacoes, transacaoParaContrato(t))
	}
	return InstallmentPlan{
		Id:           p.ID,
		CardId:       p.CartaoID,
		Total:        Cents(p.Total),
		Count:        p.Count,
		StartNumber:  p.StartNumber,
		Transactions: transacoes,
	}
}
