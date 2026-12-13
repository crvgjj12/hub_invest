package app_test

import (
	"context"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// TestExportMarcasAssinatura: o export do dono traz as marcas dele e nao a
// marca do outro usuario.
func TestExportMarcasAssinatura(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)

	if _, err := amb.super.Exec(ctx, `
		insert into app.subscription_marks (user_id, pattern_norm, status)
		values ($1, 'spotify', 'unused'), ($1, 'academia', 'ignored'), ($2, 'isca', 'normal')`,
		userA, userB); err != nil {
		t.Fatalf("semear marcas: %v", err)
	}

	dados, err := app.NovoPrivacidadeService(amb.app).ExportarDados(ctx, userA)
	if err != nil {
		t.Fatalf("exportar: %v", err)
	}
	if len(dados.MarcasAssinatura) != 2 {
		t.Fatalf("marcas = %d, quer 2", len(dados.MarcasAssinatura))
	}
	vistas := map[string]string{}
	for _, m := range dados.MarcasAssinatura {
		vistas[m.PadraoNorm] = m.Status
	}
	if vistas["spotify"] != "unused" || vistas["academia"] != "ignored" {
		t.Fatalf("marcas exportadas = %v", vistas)
	}
	if _, vazou := vistas["isca"]; vazou {
		t.Fatal("export trouxe a marca do outro usuario")
	}
}
