package httpapi

import "github.com/crvgjj12/hub_invest/internal/app"

func loteImportacaoExportParaContrato(l app.LoteImportacaoExport) ExportImportBatch {
	return ExportImportBatch{
		Id:            l.ID,
		TargetKind:    l.TipoAlvo,
		AccountId:     l.ContaID,
		CardId:        l.CartaoID,
		Format:        l.Formato,
		FileName:      l.NomeArquivo,
		PeriodStart:   dataExportParaPtr(l.InicioPeriodo),
		PeriodEnd:     dataExportParaPtr(l.FimPeriodo),
		ImportedCount: l.Importados,
		SkippedCount:  l.Ignorados,
		UndoneAt:      l.DesfeitoEm,
		CreatedAt:     l.CriadoEm,
	}
}

func perfilImportacaoExportParaContrato(p app.PerfilImportacaoExport) ExportImportProfile {
	return ExportImportProfile{
		Id:                p.ID,
		Name:              p.Nome,
		Delimiter:         p.Delimitador,
		Encoding:          p.Codificacao,
		DateFormat:        p.FormatoData,
		DecimalSep:        p.SeparadorDec,
		DateColumn:        p.ColunaData,
		DescriptionColumn: p.ColunaDescricao,
		AmountColumn:      p.ColunaValor,
		DebitColumn:       p.ColunaDebito,
		CreditColumn:      p.ColunaCredito,
		SkipRows:          p.LinhasPuladas,
		CreatedAt:         p.CriadoEm,
		UpdatedAt:         p.AtualizadoEm,
		DeletedAt:         p.ExcluidoEm,
	}
}

func itemImportadoExportParaContrato(i app.ItemImportadoExport) ExportImportedItem {
	return ExportImportedItem{
		Id:            i.ID,
		Origem:        i.Origem,
		TransactionId: i.TransacaoID,
		BatchId:       i.LoteID,
		CreatedAt:     i.CriadoEm,
	}
}

func anexoExportParaContrato(a app.AnexoExport) ExportAttachment {
	return ExportAttachment{
		Id:            a.ID,
		TransactionId: a.TransacaoID,
		ContentType:   a.TipoMime,
		Size:          a.Tamanho,
		Sha256:        a.Sha256,
		DownloadPath:  a.CaminhoDownload,
		CreatedAt:     a.CriadoEm,
	}
}
