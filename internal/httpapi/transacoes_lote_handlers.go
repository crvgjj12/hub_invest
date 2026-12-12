package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// corpoDoLote espelha TransactionBatch. O patch fica cru porque `null` (limpar)
// e campo ausente (manter) sao coisas diferentes em centro e necessidade.
type corpoDoLote struct {
	Ids   []uuid.UUID                 `json:"ids"`
	Op    TransactionBatchOp          `json:"op"`
	Patch *map[string]json.RawMessage `json:"patch"`
}

// BatchTransactions edita ou apaga lancamentos em lote, tudo ou nada (R6).
func (s *Server) BatchTransactions(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.transacoes == nil {
		notImplemented(w)
		return
	}

	var corpo corpoDoLote
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo inválido")
		return
	}
	if !corpo.Op.Valid() {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo inválido")
		return
	}

	lote := app.Lote{IDs: corpo.Ids, Excluir: corpo.Op == Delete}
	if corpo.Patch != nil {
		patch, err := lerPatchDoLote(*corpo.Patch)
		if err != nil {
			WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo inválido")
			return
		}
		lote.Patch = patch
	}

	if err := s.transacoes.AlterarEmLote(r.Context(), userID, lote); err != nil {
		responderErroDoLote(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func lerPatchDoLote(campos map[string]json.RawMessage) (*app.LotePatch, error) {
	var patch app.LotePatch
	for nome, bruto := range campos {
		nulo := string(bruto) == "null"
		var destino any
		switch nome {
		case "categoryId":
			if nulo {
				return nil, errors.New("categoryId nao aceita nulo")
			}
			destino = &patch.CategoriaID
		case "costCenterId":
			patch.CentroID.Presente = true
			destino = &patch.CentroID.Valor
		case "necessity":
			patch.Necessidade.Presente = true
			destino = &patch.Necessidade.Valor
		case "addTags":
			destino = &patch.AdicionaTags
		case "removeTags":
			destino = &patch.RemoveTags
		default:
			return nil, errors.New("campo desconhecido no patch")
		}
		if err := json.Unmarshal(bruto, destino); err != nil {
			return nil, err
		}
	}
	return &patch, nil
}

// responderErroDoLote responde 404/422 com os ids em `error.fields` e mensagem
// fixa (R8). Os demais erros seguem o tratamento comum.
func responderErroDoLote(w http.ResponseWriter, err error) {
	var loteErr *app.ErroDeLote
	var validacao *app.ErroDeValidacao
	switch {
	case errors.As(err, &loteErr) && len(loteErr.Ausentes) > 0:
		escreverIDsDoLote(w, http.StatusNotFound, "nao_encontrado",
			"um ou mais lançamentos não foram encontrados", "não encontrado", loteErr.Ausentes)
	case errors.As(err, &loteErr):
		escreverIDsDoLote(w, http.StatusUnprocessableEntity, "regra_violada",
			"um ou mais lançamentos não aceitam essa alteração", "alteração não permitida", loteErr.Regra)
	case errors.As(err, &validacao):
		WriteErrorComCampos(w, http.StatusUnprocessableEntity, validacao.Codigo, validacao.Mensagem,
			[]struct {
				Field   string `json:"field"`
				Message string `json:"message"`
			}{{Field: validacao.Campo, Message: validacao.Mensagem}})
	default:
		responderErroApp(w, err)
	}
}

func escreverIDsDoLote(w http.ResponseWriter, status int, codigo, mensagem, porCampo string, ids []uuid.UUID) {
	campos := make([]struct {
		Field   string `json:"field"`
		Message string `json:"message"`
	}, len(ids))
	for i, id := range ids {
		campos[i].Field = id.String()
		campos[i].Message = porCampo
	}
	WriteErrorComCampos(w, status, codigo, mensagem, campos)
}
