package domain

import "testing"

func TestParcelaImport_DetectarParcela(t *testing.T) {
	casos := []struct {
		nome      string
		desc      string
		wantAtual int
		wantTotal int
		wantOK    bool
	}{
		{nome: "vazio", desc: "", wantOK: false},
		{nome: "ignora data 12/05", desc: "COMPRA MERCADO 12/05", wantOK: false},
		{nome: "ignora data completa", desc: "COMPRA 05/03/2026 LOJA", wantOK: false},
		{nome: "ignora 1/1", desc: "PAGAMENTO 1/1", wantOK: false},
		{nome: "captura 03/10", desc: "LOJA TECH 03/10", wantAtual: 3, wantTotal: 10, wantOK: true},
		{nome: "captura 3/12", desc: "FARMACIA 3/12", wantAtual: 3, wantTotal: 12, wantOK: true},
		{nome: "captura PARC 2/6", desc: "RESTAURANTE PARC 2/6", wantAtual: 2, wantTotal: 6, wantOK: true},
		{nome: "data antes de parcela", desc: "COMPRA 12/05 PARC 02/10", wantAtual: 2, wantTotal: 10, wantOK: true},
	}

	for _, tc := range casos {
		t.Run(tc.nome, func(t *testing.T) {
			atual, total, ok := DetectarParcela(tc.desc)
			if ok != tc.wantOK || atual != tc.wantAtual || total != tc.wantTotal {
				t.Fatalf("DetectarParcela(%q) = (%d, %d, %v), esperado (%d, %d, %v)",
					tc.desc, atual, total, ok, tc.wantAtual, tc.wantTotal, tc.wantOK)
			}
		})
	}
}
