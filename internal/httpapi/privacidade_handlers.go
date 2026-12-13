package httpapi

import (
	"net/http"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// ExportUserData devolve o pacote JSON com todos os dados do usuário autenticado (LGPD).
func (s *Server) ExportUserData(w http.ResponseWriter, r *http.Request, params ExportUserDataParams) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.privacidade == nil {
		notImplemented(w)
		return
	}

	dados, err := s.privacidade.ExportarDados(r.Context(), userID)
	if err != nil {
		responderErroApp(w, err)
		return
	}

	contas := make([]Account, 0, len(dados.Contas))
	for _, c := range dados.Contas {
		contas = append(contas, contaExportParaContrato(c))
	}
	categorias := make([]Category, 0, len(dados.Categorias))
	for _, c := range dados.Categorias {
		categorias = append(categorias, categoriaExportParaContrato(c))
	}
	transacoes := make([]Transaction, 0, len(dados.Transacoes))
	for _, t := range dados.Transacoes {
		transacoes = append(transacoes, transacaoExportParaContrato(t))
	}
	cartoes := make([]Card, 0, len(dados.Cartoes))
	for _, c := range dados.Cartoes {
		cartoes = append(cartoes, cartaoParaContrato(c))
	}
	recorrencias := make([]Recurrence, 0, len(dados.Recorrencias))
	for _, rec := range dados.Recorrencias {
		recorrencias = append(recorrencias, recorrenciaExportParaContrato(rec))
	}
	orcamentos := make([]ExportBudget, 0, len(dados.Orcamentos))
	for _, o := range dados.Orcamentos {
		orcamentos = append(orcamentos, ExportBudget{
			Id: Uuid(o.ID), CategoryId: o.CategoriaID, Competencia: Competencia(o.Competencia),
			Amount: Cents(o.Valor), Rollover: o.Rollover, AlertedThreshold: o.LimiarAvisado,
			CreatedAt: o.CriadoEm, UpdatedAt: o.AtualizadoEm, DeletedAt: o.ExcluidoEm,
		})
	}
	sazonais := make([]ExportSeasonalExpense, 0, len(dados.Sazonais))
	for _, z := range dados.Sazonais {
		sazonais = append(sazonais, ExportSeasonalExpense{
			Id: Uuid(z.ID), Name: z.Nome, CategoryId: z.CategoriaID, Amount: Cents(z.Valor),
			Inicio: Competencia(z.Inicio), Vencimento: Competencia(z.Vencimento),
			CreatedAt: z.CriadaEm, UpdatedAt: z.AtualizadaEm, DeletedAt: z.ExcluidaEm,
		})
	}
	cobrancas := make([]ExportTransactionBilling, 0, len(dados.EncargosTransacoes))
	for _, e := range dados.EncargosTransacoes {
		cobrancas = append(cobrancas, ExportTransactionBilling{
			TransactionId: e.TransacaoID, PaidOn: dataExportParaPtr(e.PagoEm),
			ScheduledFor: dataExportParaPtr(e.AgendadaPara), LateFeeBp: e.MultaBp,
			InterestMonthBp: e.JurosMesBp, LateCharges: Cents(e.EncargosAtraso),
		})
	}
	encargosRecorrencia := make([]ExportRecurrenceCharges, 0, len(dados.EncargosRecorrencias))
	for _, e := range dados.EncargosRecorrencias {
		encargosRecorrencia = append(encargosRecorrencia, ExportRecurrenceCharges{
			RecurrenceId: e.RecorrenciaID, LateFeeBp: e.MultaBp, InterestMonthBp: e.JurosMesBp,
		})
	}
	metas := make([]ExportGoal, 0, len(dados.Metas))
	for _, m := range dados.Metas {
		metas = append(metas, metaExportParaContrato(m))
	}
	contribuicoes := make([]ExportGoalContribution, 0, len(dados.ContribuicoesMeta))
	for _, c := range dados.ContribuicoesMeta {
		contribuicoes = append(contribuicoes, contribuicaoMetaExportParaContrato(c))
	}
	faturas := make([]ExportInvoice, 0, len(dados.Faturas))
	for _, f := range dados.Faturas {
		faturas = append(faturas, faturaExportParaContrato(f))
	}
	parcelamentos := make([]ExportInstallmentPlan, 0, len(dados.Parcelamentos))
	for _, p := range dados.Parcelamentos {
		parcelamentos = append(parcelamentos, parcelamentoExportParaContrato(p))
	}
	tags := make([]ExportTag, 0, len(dados.Tags))
	for _, t := range dados.Tags {
		tags = append(tags, tagExportParaContrato(t))
	}
	etiquetas := make([]ExportTransactionTag, 0, len(dados.EtiquetasTransacao))
	for _, e := range dados.EtiquetasTransacao {
		etiquetas = append(etiquetas, etiquetaTransacaoExportParaContrato(e))
	}
	divisoes := make([]ExportTransactionSplit, 0, len(dados.DivisoesTransacao))
	for _, d := range dados.DivisoesTransacao {
		divisoes = append(divisoes, divisaoTransacaoExportParaContrato(d))
	}
	centros := make([]ExportCostCenter, 0, len(dados.CentrosCusto))
	for _, c := range dados.CentrosCusto {
		centros = append(centros, centroCustoExportParaContrato(c))
	}
	regras := make([]ExportCategoryRule, 0, len(dados.RegrasCategoria))
	for _, r := range dados.RegrasCategoria {
		regras = append(regras, regraCategoriaExportParaContrato(r))
	}
	correcoes := make([]ExportCategoryCorrection, 0, len(dados.CorrecoesCategoria))
	for _, c := range dados.CorrecoesCategoria {
		correcoes = append(correcoes, correcaoCategoriaExportParaContrato(c))
	}
	marcas := make([]ExportSubscriptionMark, 0, len(dados.MarcasAssinatura))
	for _, m := range dados.MarcasAssinatura {
		marcas = append(marcas, ExportSubscriptionMark{
			PatternNorm: m.PadraoNorm,
			Status:      ExportSubscriptionMarkStatus(m.Status),
			UpdatedAt:   m.AtualizadoEm,
		})
	}
	marcasIR := make([]ExportTaxCategoryMark, 0, len(dados.MarcasCategoriaIR))
	for _, m := range dados.MarcasCategoriaIR {
		marcasIR = append(marcasIR, ExportTaxCategoryMark{
			CategoryId: m.CategoriaID,
			Group:      TaxGroup(m.Grupo),
			UpdatedAt:  m.AtualizadoEm,
		})
	}
	documentosIR := make([]ExportTaxDocument, 0, len(dados.DocumentosIR))
	for _, d := range dados.DocumentosIR {
		documentosIR = append(documentosIR, ExportTaxDocument{
			TransactionId: d.TransacaoID,
			Year:          d.Ano,
			UpdatedAt:     d.AtualizadoEm,
		})
	}

	lotes := make([]ExportImportBatch, 0, len(dados.LotesImportacao))
	for _, x := range dados.LotesImportacao {
		lotes = append(lotes, loteImportacaoExportParaContrato(x))
	}
	perfis := make([]ExportImportProfile, 0, len(dados.PerfisImportacao))
	for _, x := range dados.PerfisImportacao {
		perfis = append(perfis, perfilImportacaoExportParaContrato(x))
	}
	itens := make([]ExportImportedItem, 0, len(dados.ItensImportados))
	for _, x := range dados.ItensImportados {
		itens = append(itens, itemImportadoExportParaContrato(x))
	}
	anexos := make([]ExportAttachment, 0, len(dados.Anexos))
	for _, x := range dados.Anexos {
		anexos = append(anexos, anexoExportParaContrato(x))
	}
	// Dado pessoal: nenhum cache guarda, e o navegador salva como arquivo.
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Disposition", `attachment; filename="hub_invest-export.json"`)
	writeJSON(w, http.StatusOK, UserDataExport{
		Version:             dados.Versao,
		ExportedAt:          dados.ExportadoEm,
		Accounts:            contas,
		Categories:          categorias,
		Transactions:        transacoes,
		Cards:               cartoes,
		Recurrences:         recorrencias,
		Budgets:             &orcamentos,
		SeasonalExpenses:    &sazonais,
		TransactionBilling:  &cobrancas,
		RecurrenceCharges:   &encargosRecorrencia,
		Goals:               &metas,
		GoalContributions:   &contribuicoes,
		Invoices:            &faturas,
		InstallmentPlans:    &parcelamentos,
		Tags:                &tags,
		TransactionTags:     &etiquetas,
		TransactionSplits:   &divisoes,
		CostCenters:         &centros,
		CategoryRules:       &regras,
		CategoryCorrections: &correcoes,
		ImportBatches:       &lotes,
		ImportProfiles:      &perfis,
		ImportedItems:       &itens,
		Attachments:         &anexos,
		SubscriptionMarks:   &marcas,
		TaxCategoryMarks:    &marcasIR,
		TaxDocuments:        &documentosIR,
	})
}

// dataExportParaPtr converte data opcional do app para o tipo do contrato.
func dataExportParaPtr(t *time.Time) *openapi_types.Date {
	if t == nil {
		return nil
	}
	return &openapi_types.Date{Time: *t}
}

// contaExportParaContrato: o mesmo contrato da tela, com a lixeira visível.
func contaExportParaContrato(c app.Conta) Account {
	out := contaParaContrato(c, nil)
	out.DeletedAt = c.ExcluidaEm
	return out
}

func categoriaExportParaContrato(c app.Categoria) Category {
	out := categoriaParaContrato(c)
	out.DeletedAt = c.ExcluidaEm
	return out
}

// transacaoExportParaContrato completa o que a tela não mostra: observação,
// necessidade, centro de custo e lixeira.
func transacaoExportParaContrato(t app.Transacao) Transaction {
	out := transacaoParaContrato(t)
	out.Notes = t.Observacao
	if t.Necessidade != nil {
		v := Necessity(*t.Necessidade)
		out.Necessity = &v
	}
	if t.CentroID != nil {
		v := Uuid(*t.CentroID)
		out.CostCenterId = &v
	}
	out.DeletedAt = t.ExcluidaEm
	return out
}

// DeleteUserData exclui todos os dados do usuário autenticado no schema app (SEG-1).
func (s *Server) DeleteUserData(w http.ResponseWriter, r *http.Request, params DeleteUserDataParams) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.privacidade == nil {
		notImplemented(w)
		return
	}

	var corpo DeleteUserDataRequest
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		responderCorpoInvalido(w, r, err)
		return
	}

	if corpo.Confirmation != EXCLUIRTUDO {
		WriteErrorComCampos(w, http.StatusBadRequest, "campo_invalido",
			"confirmação deve ser exatamente "+string(EXCLUIRTUDO),
			[]struct {
				Field   string `json:"field"`
				Message string `json:"message"`
			}{{Field: "confirmation", Message: "digite exatamente " + string(EXCLUIRTUDO)}})
		return
	}

	if err := s.privacidade.ExcluirConta(r.Context(), userID, string(corpo.Confirmation)); err != nil {
		responderErroApp(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func cartaoParaContrato(c app.Cartao) Card {
	out := Card{
		Id:         c.ID,
		Name:       c.Nome,
		Brand:      c.Bandeira,
		Limit:      Cents(c.LimiteCredito),
		ClosingDay: c.DiaFechamento,
		DueDay:     c.DiaVencimento,
		CreatedAt:  c.CriadoEm,
		UpdatedAt:  c.AtualizadoEm,
		DeletedAt:  c.ExcluidoEm,

		ParentCardId:     c.ParentCardID,
		HolderName:       c.HolderName,
		ClosingAlertDays: c.ClosingAlertDays,
	}
	if c.ContaPagamentoID != nil {
		v := Uuid(*c.ContaPagamentoID)
		out.PaymentAccountId = &v
	}
	if c.LimiteDisponivel != nil {
		v := Cents(*c.LimiteDisponivel)
		out.AvailableLimit = &v
	}
	return out
}

func recorrenciaExportParaContrato(r app.RecorrenciaExport) Recurrence {
	out := Recurrence{
		Id:               r.ID,
		Kind:             TransactionKind(r.Tipo),
		Amount:           CentsPositive(r.Valor),
		Description:      r.Descricao,
		DayOfMonth:       r.DiaDoMes,
		StartCompetencia: Competencia(r.CompetenciaInicio),
		EndCompetencia:   r.CompetenciaFim,
		Active:           r.Ativa,
		CreatedAt:        r.CriadaEm,
		UpdatedAt:        r.AtualizadaEm,
		DeletedAt:        r.ExcluidaEm,
	}
	if r.ContaID != nil {
		v := Uuid(*r.ContaID)
		out.AccountId = &v
	}
	if r.CartaoID != nil {
		v := Uuid(*r.CartaoID)
		out.CardId = &v
	}
	if r.CategoriaID != nil {
		v := Uuid(*r.CategoriaID)
		out.CategoryId = &v
	}
	return out
}
