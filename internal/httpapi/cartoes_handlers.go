package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/domain"
)

// Handlers de cartões (B08).
//
// Mesma regra de contas: o handler só traduz. O `user_id` vem sempre do
// contexto, preenchido pelo `withAuth` a partir do token.

// ListCards devolve uma página de cartões.
func (s *Server) ListCards(w http.ResponseWriter, r *http.Request, params ListCardsParams) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.cartoes == nil {
		notImplemented(w)
		return
	}

	pagina, err := lerPagina(r, params.Limit)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "campo_invalido",
			"limite máximo é "+strconv.Itoa(app.TetoDePagina))
		return
	}

	cartoes, proximo, err := s.cartoes.ListarCartoes(r.Context(), userID, pagina)
	if err != nil {
		responderErroApp(w, err)
		return
	}

	itens := make([]Card, 0, len(cartoes))
	for _, c := range cartoes {
		itens = append(itens, cartaoParaContrato(c))
	}
	writeJSON(w, http.StatusOK, CardPage{Items: itens, Page: metaDePagina(proximo)})
}

// CreateCard cria um cartão.
func (s *Server) CreateCard(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.cartoes == nil {
		notImplemented(w)
		return
	}

	var corpo CardCreate
	// 1 MiB e campo desconhecido recusado: fecha mass assignment.
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		responderCorpoInvalido(w, r, err)
		return
	}

	cartao, err := s.cartoes.CriarCartao(r.Context(), userID, app.CartaoEntrada{
		Nome:             corpo.Name,
		Bandeira:         corpo.Brand,
		LimiteCredito:    corpo.Limit,
		DiaFechamento:    corpo.ClosingDay,
		DiaVencimento:    corpo.DueDay,
		ContaPagamentoID: corpo.PaymentAccountId,
		ParentCardID:     corpo.ParentCardId,
		HolderName:       corpo.HolderName,
		ClosingAlertDays: corpo.ClosingAlertDays,
	})
	if err != nil {
		responderErroCartao(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, cartaoParaContrato(*cartao))
}

// GetCard devolve um cartão.
func (s *Server) GetCard(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.cartoes == nil {
		notImplemented(w)
		return
	}

	cartaoID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}

	cartao, err := s.cartoes.ObterCartao(r.Context(), userID, cartaoID)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cartaoParaContrato(*cartao))
}

// UpdateCard edita um cartão, aplicando só os campos enviados.
//
// `paymentAccountId: null` desvincula a conta de pagamento. O tipo gerado não
// distingue null de ausente, então o corpo é lido duas vezes: uma para o
// contrato (estrito) e outra só para ver se a chave veio com null.
func (s *Server) UpdateCard(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.cartoes == nil {
		notImplemented(w)
		return
	}

	cartaoID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}

	bruto, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		responderCorpoInvalido(w, r, err)
		return
	}
	var campos map[string]json.RawMessage
	if err := json.Unmarshal(bruto, &campos); err != nil {
		responderCorpoInvalido(w, r, err)
		return
	}
	limparConta := false
	if v, presente := campos["paymentAccountId"]; presente && string(bytes.TrimSpace(v)) == "null" {
		limparConta = true
	}

	r.Body = io.NopCloser(bytes.NewReader(bruto))
	var corpo CardUpdate
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		responderCorpoInvalido(w, r, err)
		return
	}

	cartao, err := s.cartoes.EditarCartao(r.Context(), userID, cartaoID, app.CartaoEdicao{
		Nome:                 corpo.Name,
		Bandeira:             corpo.Brand,
		LimiteCredito:        corpo.Limit,
		DiaFechamento:        corpo.ClosingDay,
		DiaVencimento:        corpo.DueDay,
		ContaPagamentoID:     corpo.PaymentAccountId,
		LimparContaPagamento: limparConta,
		ParentCardID:         corpo.ParentCardId,
		HolderName:           corpo.HolderName,
		ClosingAlertDays:     corpo.ClosingAlertDays,
	})
	if err != nil {
		responderErroCartao(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cartaoParaContrato(*cartao))
}

// DeleteCard exclui o cartão (soft delete).
func (s *Server) DeleteCard(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.cartoes == nil {
		notImplemented(w)
		return
	}

	cartaoID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}

	if err := s.cartoes.ExcluirCartao(r.Context(), userID, cartaoID); err != nil {
		responderErroCartao(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// GetBestPurchaseDay devolve o melhor dia de compra do cartão. O mês de
// referência é o atual do servidor.
func (s *Server) GetBestPurchaseDay(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.cartoes == nil {
		notImplemented(w)
		return
	}

	cartaoID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}

	agora := time.Now()
	hoje := domain.Calendar{Year: agora.Year(), Month: agora.Month()}
	melhor, err := s.cartoes.MelhorDiaDeCompra(r.Context(), userID, cartaoID, hoje)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusOK, BestPurchaseDay{
		Day:                    melhor.Dia,
		NextInvoiceCompetencia: melhor.Competencia.String(),
	})
}

// ListClosingAlerts devolve os titulares com fechamento próximo (HX5-04).
// Sem `asOf`, a referência é a data atual do servidor.
func (s *Server) ListClosingAlerts(w http.ResponseWriter, r *http.Request, params ListClosingAlertsParams) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.cartoes == nil {
		notImplemented(w)
		return
	}

	hoje := time.Now()
	if params.AsOf != nil {
		hoje = params.AsOf.Time
	}
	alertas, err := s.cartoes.ListarAlertasFechamento(r.Context(), userID, hoje)
	if err != nil {
		responderErroCartao(w, err)
		return
	}
	itens := make([]ClosingAlertItem, 0, len(alertas))
	for _, a := range alertas {
		itens = append(itens, ClosingAlertItem{
			CardId:              a.CartaoID,
			CardName:            a.Nome,
			ClosingDate:         openapi_types.Date{Time: a.Fechamento},
			DueDate:             openapi_types.Date{Time: a.Vencimento},
			DaysUntilClosing:    a.DiasAteFechar,
			CurrentInvoiceTotal: Cents(a.TotalFaturaAtual),
		})
	}
	writeJSON(w, http.StatusOK, ClosingAlertList{AsOf: openapi_types.Date{Time: hoje}, Items: itens})
}

// responderErroCartao traduz as regras do HX5 para códigos fixos, sem eco da
// entrada (R8). O resto segue o mapeamento comum.
func responderErroCartao(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, app.ErrCartaoPossuiAdicionais):
		WriteError(w, http.StatusConflict, "cartao_possui_adicionais",
			"o cartão titular possui adicionais ativos")
	case errors.Is(err, app.ErrProfundidadeAdicional):
		WriteError(w, http.StatusUnprocessableEntity, "profundidade_adicional_invalida",
			"um cartão adicional não pode ter adicionais")
	case errors.Is(err, app.ErrSublimiteExcedido):
		WriteError(w, http.StatusUnprocessableEntity, "sublimite_maior_que_titular",
			"o sublimite não pode passar do limite do titular")
	case errors.Is(err, app.ErrCartaoAdicionalSemFatura):
		WriteError(w, http.StatusUnprocessableEntity, "cartao_adicional_sem_fatura_propria",
			"o cartão adicional não tem fatura própria")
	default:
		responderErroApp(w, err)
	}
}
