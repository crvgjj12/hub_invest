package httpapi_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/crvgjj12/hub_invest/internal/httpapi"
)

// removedorFalso registra quem foi removido do auth.users.
type removedorFalso struct {
	chamadas []string
	erro     error
}

func (r *removedorFalso) ApagarUsuario(ctx context.Context, userID string) error {
	r.chamadas = append(r.chamadas, userID)
	return r.erro
}

// servidorComRemocao monta o handler igual ao de servidorComPrivacidade, mas
// com a remoção de login anexada.
func servidorComRemocao(t *testing.T, svc httpapi.ServicoDePrivacidade, rem httpapi.RemovedorDeLogin) (http.Handler, *ambienteAuthLog) {
	t.Helper()
	amb := novoAmbienteAuthLog(t)
	cfg := amb.cfg(t, true)
	cfg.RotasQueExigemReauth = []httpapi.Route{
		{Method: http.MethodDelete, Path: "/api/v1/privacy/account"},
	}
	op := httpapi.Opcoes{Auth: cfg, ReauthWindow: 5 * time.Minute}
	srv := httpapi.New().WithPrivacidade(svc).WithRemocaoDeLogin(rem)
	return httpapi.NewHandler(srv, op), amb
}

func TestDeleteUserData_RemoveLoginAposApagarDados(t *testing.T) {
	svc := &privacidadeFalsa{}
	rem := &removedorFalso{}
	h, amb := servidorComRemocao(t, svc, rem)
	tokenA := amb.token(t, subA, "aal2", time.Now())

	rec := fazerComKey(t, h, http.MethodDelete, "/api/v1/privacy/account", tokenA, "chave-delete-12345678", `{"confirmation":"EXCLUIR TUDO"}`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, quer 204: %s", rec.Code, rec.Body.String())
	}
	if !svc.excluiu {
		t.Fatal("dados do schema app não foram apagados")
	}
	if len(rem.chamadas) != 1 || rem.chamadas[0] != subA {
		t.Fatalf("remoção de login: chamadas = %v, quer [%s]", rem.chamadas, subA)
	}
}

func TestDeleteUserData_FalhaNaRemocaoDoLoginDevolve502(t *testing.T) {
	svc := &privacidadeFalsa{}
	rem := &removedorFalso{erro: errors.New("admin api fora")}
	h, amb := servidorComRemocao(t, svc, rem)
	tokenA := amb.token(t, subA, "aal2", time.Now())

	rec := fazerComKey(t, h, http.MethodDelete, "/api/v1/privacy/account", tokenA, "chave-delete-87654321", `{"confirmation":"EXCLUIR TUDO"}`)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, quer 502: %s", rec.Code, rec.Body.String())
	}
	if !svc.excluiu {
		t.Fatal("dados do app deveriam ter sido apagados antes da falha do login")
	}
}

func TestDeleteUserData_FalhaNoBancoNaoChamaRemocao(t *testing.T) {
	svc := &privacidadeFalsa{erroDelete: errors.New("banco fora")}
	rem := &removedorFalso{}
	h, amb := servidorComRemocao(t, svc, rem)
	tokenA := amb.token(t, subA, "aal2", time.Now())

	rec := fazerComKey(t, h, http.MethodDelete, "/api/v1/privacy/account", tokenA, "chave-delete-11223344", `{"confirmation":"EXCLUIR TUDO"}`)
	if rec.Code == http.StatusNoContent {
		t.Fatal("falha no banco não pode responder 204")
	}
	if len(rem.chamadas) != 0 {
		t.Fatalf("remoção de login chamada sem apagar os dados: %v", rem.chamadas)
	}
}
