package app_test

import (
	"context"
	"slices"
	"sort"
	"strings"
	"testing"
)

// TestExportCobreTodasAsColunas e a guarda do export LGPD: toda coluna do
// schema app precisa de destino declarado. Guarda por COLUNA (foi coluna nova
// que escapou do export), nao por tabela.
//
//   - exportadas: coluna -> campo do contrato UserDataExport;
//   - excluidas:  coluna -> motivo (dado tecnico/derivado que nao e do titular).
func TestExportCobreTodasAsColunas(t *testing.T) {
	exportadas := map[string]string{
		"accounts.archived":                      "archived",
		"accounts.created_at":                    "createdAt",
		"accounts.deleted_at":                    "deletedAt",
		"accounts.id":                            "id",
		"accounts.institution":                   "institution",
		"accounts.kind":                          "kind",
		"accounts.name":                          "name",
		"accounts.opening_balance":               "openingBalance",
		"accounts.updated_at":                    "updatedAt",
		"budgets.alerted_threshold":              "budgets[].alertedThreshold",
		"budgets.amount":                         "amount",
		"budgets.category_id":                    "categoryId",
		"budgets.competencia":                    "competencia",
		"budgets.created_at":                     "createdAt",
		"budgets.deleted_at":                     "deletedAt",
		"budgets.id":                             "id",
		"budgets.rollover":                       "rollover",
		"budgets.updated_at":                     "updatedAt",
		"cards.brand":                            "brand",
		"cards.closing_alert_days":               "closingAlertDays",
		"cards.closing_day":                      "closingDay",
		"cards.created_at":                       "createdAt",
		"cards.credit_limit":                     "cards[].limit",
		"cards.deleted_at":                       "deletedAt",
		"cards.due_day":                          "dueDay",
		"cards.holder_name":                      "holderName",
		"cards.id":                               "id",
		"cards.name":                             "name",
		"cards.parent_card_id":                   "parentCardId",
		"cards.payment_account_id":               "paymentAccountId",
		"cards.updated_at":                       "updatedAt",
		"categories.color":                       "color",
		"categories.created_at":                  "createdAt",
		"categories.deleted_at":                  "deletedAt",
		"categories.id":                          "id",
		"categories.kind":                        "kind",
		"categories.name":                        "name",
		"categories.nature":                      "nature",
		"categories.parent_id":                   "parentId",
		"categories.updated_at":                  "updatedAt",
		"category_corrections.count":             "categoryCorrections[].count",
		"category_corrections.dismissed":         "categoryCorrections[].dismissed",
		"category_corrections.pattern_norm":      "categoryCorrections[].patternNorm",
		"category_corrections.to_category_id":    "categoryCorrections[].toCategoryId",
		"category_corrections.updated_at":        "categoryCorrections[].updatedAt",
		"category_rules.category_id":             "categoryRules[].categoryId",
		"category_rules.created_at":              "categoryRules[].createdAt",
		"category_rules.id":                      "categoryRules[].id",
		"category_rules.pattern_norm":            "categoryRules[].patternNorm",
		"cost_centers.created_at":                "costCenters[].createdAt",
		"cost_centers.deleted_at":                "costCenters[].deletedAt",
		"cost_centers.id":                        "costCenters[].id",
		"cost_centers.name":                      "costCenters[].name",
		"cost_centers.updated_at":                "costCenters[].updatedAt",
		"goal_contributions.amount":              "goalContributions[].amount",
		"goal_contributions.created_at":          "goalContributions[].createdAt",
		"goal_contributions.goal_id":             "goalContributions[].goalId",
		"goal_contributions.id":                  "goalContributions[].id",
		"goal_contributions.kind":                "goalContributions[].kind",
		"goal_contributions.note":                "goalContributions[].note",
		"goal_contributions.occurred_on":         "goalContributions[].occurredOn",
		"goals.account_id":                       "goals[].accountId",
		"goals.created_at":                       "goals[].createdAt",
		"goals.current_amount":                   "goals[].currentAmount",
		"goals.deadline":                         "goals[].deadline",
		"goals.deleted_at":                       "goals[].deletedAt",
		"goals.emergency_months":                 "goals[].emergencyMonths",
		"goals.id":                               "goals[].id",
		"goals.kind":                             "goals[].kind",
		"goals.name":                             "goals[].name",
		"goals.rounding_step_cents":              "goals[].roundingStepCents",
		"goals.target_amount":                    "goals[].targetAmount",
		"goals.updated_at":                       "goals[].updatedAt",
		"installment_plans.card_id":              "installmentPlans[].cardId",
		"installment_plans.category_id":          "installmentPlans[].categoryId",
		"installment_plans.count":                "installmentPlans[].count",
		"installment_plans.created_at":           "installmentPlans[].createdAt",
		"installment_plans.deleted_at":           "installmentPlans[].deletedAt",
		"installment_plans.description":          "installmentPlans[].description",
		"installment_plans.id":                   "installmentPlans[].id",
		"installment_plans.start_number":         "installmentPlans[].startNumber",
		"installment_plans.total":                "installmentPlans[].total",
		"installment_plans.updated_at":           "installmentPlans[].updatedAt",
		"invoices.card_id":                       "invoices[].cardId",
		"invoices.closing_date":                  "invoices[].closingDate",
		"invoices.competencia":                   "invoices[].competencia",
		"invoices.created_at":                    "invoices[].createdAt",
		"invoices.due_date":                      "invoices[].dueDate",
		"invoices.id":                            "invoices[].id",
		"invoices.status":                        "invoices[].status",
		"invoices.updated_at":                    "invoices[].updatedAt",
		"recurrences.account_id":                 "accountId",
		"recurrences.active":                     "active",
		"recurrences.amount":                     "amount",
		"recurrences.card_id":                    "cardId",
		"recurrences.category_id":                "categoryId",
		"recurrences.created_at":                 "createdAt",
		"recurrences.day_of_month":               "dayOfMonth",
		"recurrences.deleted_at":                 "deletedAt",
		"recurrences.description":                "description",
		"recurrences.end_comp":                   "recurrences[].endCompetencia",
		"recurrences.id":                         "id",
		"recurrences.interest_month_bp":          "recurrenceCharges[].interestMonthBp",
		"recurrences.kind":                       "kind",
		"recurrences.late_fee_bp":                "recurrenceCharges[].lateFeeBp",
		"recurrences.start_comp":                 "recurrences[].startCompetencia",
		"recurrences.updated_at":                 "updatedAt",
		"seasonal_expenses.amount":               "amount",
		"seasonal_expenses.category_id":          "categoryId",
		"seasonal_expenses.created_at":           "createdAt",
		"seasonal_expenses.deleted_at":           "deletedAt",
		"seasonal_expenses.id":                   "id",
		"seasonal_expenses.inicio":               "inicio",
		"seasonal_expenses.name":                 "name",
		"seasonal_expenses.updated_at":           "updatedAt",
		"seasonal_expenses.vencimento":           "vencimento",
		"tags.created_at":                        "tags[].createdAt",
		"tags.id":                                "tags[].id",
		"tags.name":                              "tags[].name",
		"transaction_splits.amount":              "transactionSplits[].amount",
		"transaction_splits.category_id":         "transactionSplits[].categoryId",
		"transaction_splits.created_at":          "transactionSplits[].createdAt",
		"transaction_splits.id":                  "transactionSplits[].id",
		"transaction_splits.transaction_id":      "transactionSplits[].transactionId",
		"transaction_tags.created_at":            "transactionTags[].createdAt",
		"transaction_tags.tag_id":                "transactionTags[].tagId",
		"transaction_tags.transaction_id":        "transactionTags[].transactionId",
		"transactions.account_id":                "accountId",
		"transactions.amount":                    "amount",
		"transactions.card_id":                   "cardId",
		"transactions.category_id":               "categoryId",
		"transactions.competencia":               "competencia",
		"transactions.cost_center_id":            "costCenterId",
		"transactions.created_at":                "createdAt",
		"transactions.deleted_at":                "deletedAt",
		"transactions.description":               "description",
		"transactions.id":                        "id",
		"transactions.installment_plan_id":       "installmentPlanId",
		"transactions.interest_month_bp":         "transactionBilling[].interestMonthBp",
		"transactions.invoice_id":                "invoiceId",
		"transactions.kind":                      "kind",
		"transactions.late_charges":              "transactionBilling[].lateCharges",
		"transactions.late_fee_bp":               "transactionBilling[].lateFeeBp",
		"transactions.necessity":                 "necessity",
		"transactions.notes":                     "notes",
		"transactions.occurred_on":               "transactions[].date",
		"transactions.paid_on":                   "transactionBilling[].paidOn",
		"transactions.recurrence_id":             "recurrenceId",
		"transactions.refund_of_id":              "refundOfId",
		"transactions.scheduled_for":             "transactionBilling[].scheduledFor",
		"transactions.status":                    "status",
		"transactions.transfer_account_id":       "transferAccountId",
		"transactions.updated_at":                "updatedAt",
		"import_batches.account_id":              "accountId",
		"import_batches.card_id":                 "cardId",
		"import_batches.created_at":              "createdAt",
		"import_batches.file_name":               "fileName",
		"import_batches.format":                  "format",
		"import_batches.id":                      "id",
		"import_batches.imported_count":          "importedCount",
		"import_batches.period_end":              "periodEnd",
		"import_batches.period_start":            "periodStart",
		"import_batches.skipped_count":           "skippedCount",
		"import_batches.target_kind":             "targetKind",
		"import_batches.undone_at":               "undoneAt",
		"import_profiles.amount_nome":            "amountColumn",
		"import_profiles.created_at":             "createdAt",
		"import_profiles.credit_nome":            "creditColumn",
		"import_profiles.date_format":            "dateFormat",
		"import_profiles.date_nome":              "dateColumn",
		"import_profiles.debit_nome":             "debitColumn",
		"import_profiles.decimal_sep":            "decimalSep",
		"import_profiles.deleted_at":             "deletedAt",
		"import_profiles.delimiter":              "delimiter",
		"import_profiles.desc_nome":              "descriptionColumn",
		"import_profiles.encoding":               "encoding",
		"import_profiles.id":                     "id",
		"import_profiles.name":                   "name",
		"import_profiles.skip_rows":              "skipRows",
		"import_profiles.updated_at":             "updatedAt",
		"imported_items.batch_id":                "batchId",
		"imported_items.created_at":              "createdAt",
		"imported_items.id":                      "id",
		"imported_items.origem":                  "origem",
		"imported_items.transaction_id":          "transactionId",
		"transaction_attachments.created_at":     "createdAt",
		"transaction_attachments.id":             "id",
		"transaction_attachments.mime":           "contentType",
		"transaction_attachments.sha256":         "sha256",
		"transaction_attachments.size_bytes":     "size",
		"transaction_attachments.transaction_id": "transactionId",
		"subscription_marks.pattern_norm":        "subscriptionMarks[].patternNorm",
		"subscription_marks.status":              "subscriptionMarks[].status",
		"subscription_marks.updated_at":          "subscriptionMarks[].updatedAt",
		"tax_category_marks.category_id":         "taxCategoryMarks[].categoryId",
		"tax_category_marks.tax_group":           "taxCategoryMarks[].group",
		"tax_category_marks.updated_at":          "taxCategoryMarks[].updatedAt",
		"tax_documents.tax_year":                 "taxDocuments[].year",
		"tax_documents.transaction_id":           "taxDocuments[].transactionId",
		"tax_documents.updated_at":               "taxDocuments[].updatedAt",
	}

	excluidas := map[string]string{
		"accounts.user_id":                "dono do dado: o export e por usuario",
		"budgets.user_id":                 "dono do dado: o export e por usuario",
		"cards.user_id":                   "dono do dado: o export e por usuario",
		"categories.user_id":              "dono do dado: o export e por usuario",
		"category_corrections.user_id":    "dono do dado: o export e por usuario",
		"category_rules.user_id":          "dono do dado: o export e por usuario",
		"cost_centers.user_id":            "dono do dado: o export e por usuario",
		"goal_contributions.user_id":      "dono do dado: o export e por usuario",
		"goals.user_id":                   "dono do dado: o export e por usuario",
		"idempotency_keys.chave":          "controle tecnico de idempotencia",
		"idempotency_keys.concluida_em":   "controle tecnico de idempotencia",
		"idempotency_keys.created_at":     "controle tecnico de idempotencia",
		"idempotency_keys.id":             "controle tecnico de idempotencia",
		"idempotency_keys.operacao":       "controle tecnico de idempotencia",
		"idempotency_keys.resposta":       "controle tecnico de idempotencia",
		"idempotency_keys.user_id":        "dono do dado: o export e por usuario",
		"import_batches.user_id":          "dono do dado: o export e por usuario",
		"import_profiles.user_id":         "dono do dado: o export e por usuario",
		"import_profiles.fitid_nome":      "mapeamento tecnico do CSV; sem campo no contrato v2",
		"import_profiles.kind_nome":       "mapeamento tecnico do CSV; sem campo no contrato v2",
		"imported_items.item_hash":        "controle de deduplicacao",
		"imported_items.legacy_key":       "impressao digital tecnica do item na planilha, sem dado legivel",
		"imported_items.user_id":          "dono do dado: o export e por usuario",
		"installment_plans.user_id":       "dono do dado: o export e por usuario",
		"invoices.user_id":                "dono do dado: o export e por usuario",
		"recurrences.user_id":             "dono do dado: o export e por usuario",
		"seasonal_expenses.user_id":       "dono do dado: o export e por usuario",
		"subscription_marks.user_id":      "dono do dado: o export e por usuario",
		"tax_category_marks.user_id":      "dono do dado: o export e por usuario",
		"tax_documents.user_id":           "dono do dado: o export e por usuario",
		"tags.user_id":                    "dono do dado: o export e por usuario",
		"transaction_attachments.content": "binario do anexo; o contrato entrega downloadPath",
		"transaction_attachments.user_id": "dono do dado: o export e por usuario",
		"transaction_splits.user_id":      "dono do dado: o export e por usuario",
		"transaction_tags.user_id":        "dono do dado: o export e por usuario",
		"transactions.user_id":            "dono do dado: o export e por usuario",
	}

	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	noBanco, faltando := colunasSemDestino(t, ctx, amb, exportadas, excluidas)
	if len(faltando) > 0 {
		t.Fatalf("colunas sem destino no export (%d):\n  %s",
			len(faltando), strings.Join(faltando, "\n  "))
	}

	// Mapa com coluna que nao existe mais e guarda apodrecida: acusa tambem.
	for _, mapa := range []map[string]string{exportadas, excluidas} {
		for chave := range mapa {
			if !noBanco[chave] {
				t.Errorf("%s esta no mapa mas nao existe no schema app", chave)
			}
		}
	}

	// Prova de mordida: coluna nova sem destino tem de ser acusada.
	if _, err := amb.super.Exec(ctx,
		`create table app.teste_guarda (id uuid, user_id uuid, nota text)`); err != nil {
		t.Fatalf("criar teste_guarda: %v", err)
	}
	defer func() {
		if _, err := amb.super.Exec(ctx, `drop table app.teste_guarda`); err != nil {
			t.Errorf("apagar teste_guarda: %v", err)
		}
	}()
	_, faltando = colunasSemDestino(t, ctx, amb, exportadas, excluidas)
	if !slices.Contains(faltando, "teste_guarda.nota") {
		t.Fatalf("guarda nao acusou teste_guarda.nota: %v", faltando)
	}
	t.Logf("guarda acusou: %v", faltando)
}

// colunasSemDestino le o schema app e devolve as colunas existentes e as que
// nao estao em nenhum dos mapas.
func colunasSemDestino(t *testing.T, ctx context.Context, amb *ambiente,
	exportadas, excluidas map[string]string) (map[string]bool, []string) {
	t.Helper()
	rows, err := amb.super.Query(ctx, `
		select table_name, column_name
		from information_schema.columns
		where table_schema = 'app'
		order by table_name, ordinal_position`)
	if err != nil {
		t.Fatalf("information_schema: %v", err)
	}
	defer rows.Close()

	noBanco := make(map[string]bool)
	for rows.Next() {
		var tabela, coluna string
		if err := rows.Scan(&tabela, &coluna); err != nil {
			t.Fatalf("scan: %v", err)
		}
		noBanco[tabela+"."+coluna] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows: %v", err)
	}

	var faltando []string
	for chave := range noBanco {
		if _, ok := exportadas[chave]; ok {
			continue
		}
		if _, ok := excluidas[chave]; ok {
			continue
		}
		faltando = append(faltando, chave)
	}
	sort.Strings(faltando)
	return noBanco, faltando
}
