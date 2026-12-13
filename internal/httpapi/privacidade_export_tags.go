package httpapi

import (
	"github.com/crvgjj12/hub_invest/internal/app"
)

func tagExportParaContrato(t app.TagExport) ExportTag {
	return ExportTag{Id: Uuid(t.ID), Name: t.Nome, CreatedAt: t.CriadaEm}
}

func etiquetaTransacaoExportParaContrato(e app.EtiquetaTransacaoExport) ExportTransactionTag {
	return ExportTransactionTag{
		TransactionId: Uuid(e.TransacaoID), TagId: Uuid(e.TagID),
		CreatedAt: e.CriadaEm,
	}
}

func divisaoTransacaoExportParaContrato(d app.DivisaoTransacaoExport) ExportTransactionSplit {
	return ExportTransactionSplit{
		Id: Uuid(d.ID), TransactionId: Uuid(d.TransacaoID),
		CategoryId: Uuid(d.CategoriaID), Amount: Cents(d.Valor),
		CreatedAt: d.CriadaEm,
	}
}

func centroCustoExportParaContrato(c app.CentroCustoExport) ExportCostCenter {
	return ExportCostCenter{
		Id: Uuid(c.ID), Name: c.Nome,
		CreatedAt: c.CriadoEm, UpdatedAt: c.AtualizadoEm, DeletedAt: c.ExcluidoEm,
	}
}

func regraCategoriaExportParaContrato(r app.RegraCategoriaExport) ExportCategoryRule {
	return ExportCategoryRule{
		Id: Uuid(r.ID), PatternNorm: r.PadraoNorm,
		CategoryId: Uuid(r.CategoriaID), CreatedAt: r.CriadaEm,
	}
}

func correcaoCategoriaExportParaContrato(c app.CorrecaoCategoriaExport) ExportCategoryCorrection {
	return ExportCategoryCorrection{
		PatternNorm: c.PadraoNorm, ToCategoryId: Uuid(c.ParaCategoriaID),
		Count: c.Contagem, Dismissed: c.Dispensada, UpdatedAt: c.AtualizadaEm,
	}
}
