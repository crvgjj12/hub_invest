package httpapi

import (
	"github.com/crvgjj12/hub_invest/internal/app"
)

// metaExportParaContrato: colunas gravadas, sem os cálculos da tela.
func metaExportParaContrato(m app.MetaExport) ExportGoal {
	out := ExportGoal{
		Id: Uuid(m.ID), Kind: m.Tipo, Name: m.Nome,
		TargetAmount: Cents(m.ValorAlvo), CurrentAmount: Cents(m.ValorAtual),
		RoundingStepCents: m.PassoArredondar,
		CreatedAt:         m.CriadaEm, UpdatedAt: m.AtualizadaEm, DeletedAt: m.ExcluidaEm,
	}
	if m.ContaID != nil {
		id := Uuid(*m.ContaID)
		out.AccountId = &id
	}
	if m.Prazo != nil {
		out.Deadline = &Data{Time: *m.Prazo}
	}
	out.EmergencyMonths = m.MesesEmergencia
	return out
}

func contribuicaoMetaExportParaContrato(c app.ContribuicaoMetaExport) ExportGoalContribution {
	return ExportGoalContribution{
		Id: Uuid(c.ID), GoalId: Uuid(c.MetaID), Kind: c.Tipo,
		Amount: Cents(c.Valor), OccurredOn: Data{Time: c.OcorridaEm},
		Note: c.Nota, CreatedAt: c.CriadaEm,
	}
}

func faturaExportParaContrato(f app.FaturaExport) ExportInvoice {
	return ExportInvoice{
		Id: Uuid(f.ID), CardId: Uuid(f.CartaoID),
		Competencia: Competencia(f.Competencia), Status: f.Status,
		ClosingDate: Data{Time: f.Fechamento}, DueDate: Data{Time: f.Vencimento},
		CreatedAt: f.CriadaEm, UpdatedAt: f.AtualizadaEm,
	}
}

func parcelamentoExportParaContrato(p app.ParcelamentoExport) ExportInstallmentPlan {
	out := ExportInstallmentPlan{
		Id: Uuid(p.ID), CardId: Uuid(p.CartaoID), Total: Cents(p.Total),
		Count: p.Parcelas, StartNumber: p.PrimeiraParcela, Description: p.Descricao,
		CreatedAt: p.CriadaEm, UpdatedAt: p.AtualizadaEm, DeletedAt: p.ExcluidaEm,
	}
	if p.CategoriaID != nil {
		id := Uuid(*p.CategoriaID)
		out.CategoryId = &id
	}
	return out
}
