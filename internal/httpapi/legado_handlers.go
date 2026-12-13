package httpapi

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/domain"
)

// Prévia da importação da planilha antiga (H33 / B12). Nada é gravado: a
// confirmação é a H34.

// PreviewLegacyImport planeja a planilha e devolve criar/ignorar/problema.
func (s *Server) PreviewLegacyImport(w http.ResponseWriter, r *http.Request, params PreviewLegacyImportParams) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessao sem sujeito")
		return
	}
	if s.importacaoLegado == nil {
		notImplemented(w)
		return
	}
	var corpo LegacyImportRequest
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		responderCorpoInvalido(w, r, err)
		return
	}
	entrada := app.EntradaPreviaLegado{
		Referencia: string(corpo.Referencia),
		ContaID:    uuid.UUID(corpo.AccountId),
		Legacy:     corpo.Legacy,
	}
	if corpo.Cards != nil {
		for _, c := range *corpo.Cards {
			config := app.CartaoLegado{
				Fonte:      string(c.Source),
				Fechamento: c.ClosingDay,
				Vencimento: c.DueDay,
			}
			if c.CardId != nil {
				cartao := uuid.UUID(*c.CardId)
				config.ID = &cartao
			}
			if c.Limit != nil {
				limite := domain.Cents(*c.Limit)
				config.Limite = &limite
			}
			entrada.Cartoes = append(entrada.Cartoes, config)
		}
	}
	previa, err := s.importacaoLegado.Previa(r.Context(), userID, entrada)
	if err != nil {
		responderErroApp(w, err)
		return
	}

	itens := make([]LegacyImportItem, 0, len(previa.Itens))
	for _, it := range previa.Itens {
		valor := Cents(it.Valor)
		competencia := Competencia(it.Competencia)
		descricao := it.Descricao
		detalhe := it.Detalhe
		tipo := TransactionKind(it.Tipo)
		itens = append(itens, LegacyImportItem{
			Origem:      LegacyImportItemOrigem(it.Origem),
			Acao:        LegacyImportItemAcao(it.Acao),
			Kind:        &tipo,
			Amount:      &valor,
			Competencia: &competencia,
			Description: &descricao,
			Detail:      &detalhe,
		})
	}
	totais := make([]LegacyImportTotal, 0, len(previa.Totais))
	for _, t := range previa.Totais {
		totais = append(totais, LegacyImportTotal{
			Origem:   t.Origem,
			Criar:    t.Criar,
			Ignorar:  t.Ignorar,
			Problema: t.Problema,
			Amount:   Cents(t.Valor),
		})
	}
	writeJSON(w, http.StatusOK, LegacyImportPreview{Items: itens, Totals: totais})
}
