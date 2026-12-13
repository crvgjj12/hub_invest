package httpapi

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// Handlers de contas.
//
// Regra desta camada: só traduzir. Validação de regra é do `app`; o handler
// valida formato (UUID, corpo) e converte erro de aplicação em status.
//
// O `user_id` vem **sempre** do contexto, que o `withAuth` preencheu a partir
// do token. Nunca de query, corpo ou header.

// ListAccounts devolve uma página de contas.
func (s *Server) ListAccounts(w http.ResponseWriter, r *http.Request, params ListAccountsParams) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.contas == nil {
		notImplemented(w)
		return
	}

	pagina, err := lerPagina(r, params.Limit)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "campo_invalido",
			"limite máximo é "+strconv.Itoa(app.TetoDePagina))
		return
	}

	// Semântica decidida pelo Tech Lead (ADR B05-filtro-arquivadas):
	//
	//   omitido ou false → só não arquivadas (Arquivada = &false)
	//   true             → arquivadas e não arquivadas (Arquivada = nil)
	//
	// O filtro é sobre `archived`, nunca sobre `deleted_at`: conta excluída
	// não volta em listagem nenhuma.
	filtros := app.FiltrosConta{}
	incluirArquivadas := params.IncludeArchived != nil && *params.IncludeArchived
	if !incluirArquivadas {
		naoArquivada := false
		filtros.Arquivada = &naoArquivada
	}
	// `true` deixa Arquivada nil: sem filtro, o SQL devolve as duas.

	contas, proximo, err := s.contas.ListarContas(r.Context(), userID, pagina, filtros)
	if err != nil {
		responderErroApp(w, err)
		return
	}

	itens := make([]Account, 0, len(contas))
	for _, c := range contas {
		itens = append(itens, contaParaContrato(c, c.Saldo))
	}
	writeJSON(w, http.StatusOK, AccountPage{Items: itens, Page: metaDePagina(proximo)})
}

// CreateAccount cria uma conta.
func (s *Server) CreateAccount(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.contas == nil {
		notImplemented(w)
		return
	}

	var corpo AccountCreate
	// 1 MiB e campo desconhecido recusado: fecha mass assignment.
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		responderCorpoInvalido(w, r, err)
		return
	}

	entrada := app.ContaEntrada{
		Nome:        corpo.Name,
		Tipo:        string(corpo.Kind),
		Instituicao: corpo.Institution,
	}
	if corpo.OpeningBalance != nil {
		entrada.SaldoInicial = int64(*corpo.OpeningBalance)
	}

	conta, err := s.contas.CriarConta(r.Context(), userID, entrada)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, contaParaContrato(*conta, nil))
}

// GetAccount devolve uma conta.
func (s *Server) GetAccount(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.contas == nil {
		notImplemented(w)
		return
	}

	contaID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}

	conta, err := s.contas.ObterConta(r.Context(), userID, contaID)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusOK, contaParaContrato(*conta, nil))
}

// UpdateAccount edita uma conta, aplicando só os campos enviados.
func (s *Server) UpdateAccount(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.contas == nil {
		notImplemented(w)
		return
	}

	contaID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}

	var corpo AccountUpdate
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		responderCorpoInvalido(w, r, err)
		return
	}

	edicao := app.ContaEdicao{
		Nome:        corpo.Name,
		Instituicao: corpo.Institution,
		Arquivada:   corpo.Archived,
	}
	if corpo.Kind != nil {
		v := string(*corpo.Kind)
		edicao.Tipo = &v
	}
	if corpo.OpeningBalance != nil {
		v := int64(*corpo.OpeningBalance)
		edicao.SaldoInicial = &v
	}

	conta, err := s.contas.EditarConta(r.Context(), userID, contaID, edicao)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusOK, contaParaContrato(*conta, nil))
}

// DeleteAccount exclui a conta (soft delete).
func (s *Server) DeleteAccount(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.contas == nil {
		notImplemented(w)
		return
	}

	contaID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}

	if err := s.contas.ExcluirConta(r.Context(), userID, contaID); err != nil {
		responderErroApp(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// contaParaContrato converte a visão de aplicação para o schema do contrato.
func contaParaContrato(c app.Conta, saldo *int64) Account {
	kind := AccountKind(c.Tipo)
	out := Account{
		Id:          c.ID,
		Name:        c.Nome,
		Kind:        kind,
		Institution: c.Instituicao,
		Archived:    &c.Arquivada,
		CreatedAt:   c.CriadaEm,
		UpdatedAt:   c.AtualizadaEm,
	}
	if c.SaldoInicial != 0 {
		v := Cents(c.SaldoInicial)
		out.OpeningBalance = &v
	}
	if saldo != nil {
		v := Cents(*saldo)
		out.Balance = &v
	}
	return out
}

// responderErroApp traduz erro de aplicação em status. Sem expor detalhe
// interno: erro inesperado vira 500 com mensagem genérica, e o detalhe vai só
// para o log — que não tem conteúdo sensível.
func responderErroApp(w http.ResponseWriter, err error) {
	var campoErr *erroDeCampo
	var refErr *app.ErroDeReferencia
	var validacao *app.ErroDeValidacao
	switch {
	case errors.As(err, &validacao):
		WriteErrorComCampos(w, http.StatusUnprocessableEntity, validacao.Codigo, validacao.Mensagem,
			[]struct {
				Field   string `json:"field"`
				Message string `json:"message"`
			}{{Field: validacao.Campo, Message: validacao.Mensagem}})
	case errors.As(err, &campoErr):
		WriteErrorComCampos(w, http.StatusBadRequest, "campo_invalido",
			campoErr.Error(),
			[]struct {
				Field   string `json:"field"`
				Message string `json:"message"`
			}{{Field: campoErr.campo, Message: campoErr.Error()}})
	case errors.As(err, &refErr):
		// Referência que não serve: 400 com o campo. A mensagem é a MESMA
		// para "não existe" e "é de outra pessoa", de propósito: dizer a
		// diferença transformaria a API num oráculo de existência.
		WriteErrorComCampos(w, http.StatusBadRequest, "campo_invalido",
			refErr.Error(),
			[]struct {
				Field   string `json:"field"`
				Message string `json:"message"`
			}{{Field: refErr.Campo, Message: refErr.Error()}})
	case errors.Is(err, app.ErrCampoInvalido):
		WriteError(w, http.StatusBadRequest, "campo_invalido", err.Error())
	case errors.Is(err, app.ErrCursorInvalido):
		// Cursor inventado ou corrompido é erro do cliente, não do servidor.
		WriteError(w, http.StatusBadRequest, "cursor_invalido",
			"cursor inválido: refaça a listagem sem cursor")
	case errors.Is(err, app.ErrRegraDeNegocio):
		// Regra de domínio violada (conta e cartão juntos, estorno acima do
		// original, transferência para a mesma conta): é erro do cliente.
		WriteError(w, http.StatusBadRequest, "regra_violada", err.Error())
	case errors.Is(err, app.ErrNaoEncontrado):
		WriteError(w, http.StatusNotFound, "nao_encontrado", "registro não encontrado")
	case errors.Is(err, app.ErrConflito):
		WriteError(w, http.StatusConflict, "conflito", err.Error())
	case errors.Is(err, app.ErrLoginNaoRemovido):
		// Os dados já foram apagados; só o login ficou. 502 diz que a falha é
		// do serviço de autenticação e que a operação pode ser repetida.
		WriteError(w, http.StatusBadGateway, "login_nao_removido",
			"os dados foram apagados, mas o login ainda não pôde ser removido; tente novamente")
	default:
		WriteError(w, http.StatusInternalServerError, "erro_interno", "erro ao processar a requisição")
	}
}

// erroDeCampo é um erro com o nome do campo, para a resposta 400.
type erroDeCampo struct {
	campo string
	msg   string
}

func (e *erroDeCampo) Error() string { return e.msg }
