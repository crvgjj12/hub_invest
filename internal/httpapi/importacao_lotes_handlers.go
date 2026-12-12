package httpapi

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/domain"
)

// Handlers dos lotes de importacao (HX12-04): previa, confirmacao,
// historico e desfazer. O arquivo original nunca e guardado (R2).

// PreviewImport processa o extrato e devolve as linhas sem gravar nada.
func (s *Server) PreviewImport(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessao sem sujeito")
		return
	}
	if s.lotesImportacao == nil {
		notImplemented(w)
		return
	}
	var corpo ImportPreviewInput
	// 6 MB de teto no corpo: o contentText pode ter ate 5 MB e o JSON ao redor
	// precisa de folga. O servico recusa acima de LimiteExtratoBytes.
	if err := DecodificarCorpo(r, &corpo, 6<<20); err != nil {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo invalido")
		return
	}
	entrada := app.EntradaPrevia{
		AlvoTipo:    string(corpo.TargetKind),
		AlvoID:      uuid.UUID(corpo.TargetId),
		Formato:     string(corpo.Format),
		NomeArquivo: corpo.FileName,
		Conteudo:    corpo.ContentText,
	}
	if corpo.ProfileId != nil {
		perfil := uuid.UUID(*corpo.ProfileId)
		entrada.PerfilID = &perfil
	}
	previa, err := s.lotesImportacao.Previa(r.Context(), userID, entrada)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusOK, previaParaContrato(previa))
}

// ConfirmImport grava o lote escolhido pelo usuario.
func (s *Server) ConfirmImport(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessao sem sujeito")
		return
	}
	if s.lotesImportacao == nil {
		notImplemented(w)
		return
	}
	var corpo ImportConfirmInput
	if err := DecodificarCorpo(r, &corpo, 2<<20); err != nil {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo invalido")
		return
	}
	entrada := app.EntradaConfirmacao{
		AlvoTipo:    string(corpo.TargetKind),
		AlvoID:      uuid.UUID(corpo.TargetId),
		Formato:     string(corpo.Format),
		NomeArquivo: corpo.FileName,
		Itens:       make([]app.ItemConfirmacao, 0, len(corpo.Itens)),
	}
	if corpo.ProfileId != nil {
		perfil := uuid.UUID(*corpo.ProfileId)
		entrada.PerfilID = &perfil
	}
	for _, it := range corpo.Itens {
		item := app.ItemConfirmacao{
			Data:      it.OccurredOn.Time,
			Valor:     domain.Cents(it.Amount),
			Descricao: it.Description,
		}
		if it.Kind != nil {
			item.Tipo = domain.Kind(*it.Kind)
		}
		if it.Fitid != nil {
			item.Fitid = *it.Fitid
		}
		if it.CategoryId != nil {
			categoria := uuid.UUID(*it.CategoryId)
			item.CategoriaID = &categoria
		}
		entrada.Itens = append(entrada.Itens, item)
	}
	lote, err := s.lotesImportacao.Confirmar(r.Context(), userID, entrada)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, loteParaContrato(*lote))
}

// ListImportBatches lista os lotes do usuario, mais novo primeiro.
func (s *Server) ListImportBatches(w http.ResponseWriter, r *http.Request, params ListImportBatchesParams) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessao sem sujeito")
		return
	}
	if s.lotesImportacao == nil {
		notImplemented(w)
		return
	}
	pagina, err := lerPagina(r, params.Limit)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "campo_invalido", "limite invalido")
		return
	}
	lotes, proximo, err := s.lotesImportacao.ListarLotes(r.Context(), userID, pagina)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	itens := make([]ImportBatch, 0, len(lotes))
	for _, l := range lotes {
		itens = append(itens, loteParaContrato(l))
	}
	writeJSON(w, http.StatusOK, ImportBatchPage{Items: itens, Page: metaDePagina(proximo)})
}

// UndoImportBatch desfaz o lote; a segunda chamada responde 409.
func (s *Server) UndoImportBatch(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessao sem sujeito")
		return
	}
	if s.lotesImportacao == nil {
		notImplemented(w)
		return
	}
	lote, err := s.lotesImportacao.DesfazerLote(r.Context(), userID, uuid.UUID(id))
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusOK, loteParaContrato(*lote))
}

func previaParaContrato(p *app.PreviaImportacao) ImportPreview {
	linhas := make([]PreviewLine, 0, len(p.Linhas))
	for _, l := range p.Linhas {
		linha := PreviewLine{
			LineNumber:    l.Numero,
			OccurredOn:    Data{Time: l.Data},
			Amount:        Cents(l.Valor),
			Description:   l.Descricao,
			Duplicate:     l.Duplicada,
			ManualWarning: l.AvisoManual,
		}
		tipo := TransactionKind(l.Tipo)
		linha.Kind = &tipo
		if l.Fitid != "" {
			fitid := l.Fitid
			linha.Fitid = &fitid
		}
		if l.CategoriaID != nil {
			categoria := Uuid(*l.CategoriaID)
			linha.CategoryId = &categoria
		}
		if l.CategoriaSugeridaID != nil {
			sugerida := Uuid(*l.CategoriaSugeridaID)
			linha.SuggestedCategoryId = &sugerida
		}
		linhas = append(linhas, linha)
	}
	return ImportPreview{
		FileHash: p.HashArquivo,
		Format:   ImportFormat(p.Formato),
		Linhas:   linhas,
		Resumo: ImportPreviewSummary{
			Novas:         p.Novas,
			Duplicadas:    p.Duplicadas,
			AvisosManuais: p.AvisosManuais,
		},
	}
}

func loteParaContrato(l app.LoteImportacao) ImportBatch {
	itens := l.ContagemItens
	duplicados := l.ContagemDuplicados
	saida := ImportBatch{
		Id:             Uuid(l.ID),
		TargetKind:     ImportTargetKind(l.AlvoTipo),
		TargetId:       Uuid(l.AlvoID),
		Format:         ImportFormat(l.Formato),
		FileName:       l.NomeArquivo,
		ItemCount:      itens,
		DuplicateCount: &duplicados,
		CreatedAt:      l.CriadoEm,
	}
	if l.DesfeitoEm != nil {
		desfeito := Timestamp(*l.DesfeitoEm)
		saida.UndoneAt = &desfeito
	}
	return saida
}
