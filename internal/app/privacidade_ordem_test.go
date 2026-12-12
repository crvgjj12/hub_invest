package app

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

type removedorFalso struct {
	chamadas int
	erro     error
	ordem    *[]string
}

func (r *removedorFalso) RemoverLogin(_ context.Context, _ string) error {
	r.chamadas++
	if r.ordem != nil {
		*r.ordem = append(*r.ordem, "login")
	}
	return r.erro
}

func comEtapaDeBanco(t *testing.T, etapa func(context.Context, *pgxpool.Pool, string) error) {
	t.Helper()
	original := excluirDadosDoUsuario
	excluirDadosDoUsuario = etapa
	t.Cleanup(func() { excluirDadosDoUsuario = original })
}

func TestExcluirContaDadosAntesDoLogin(t *testing.T) {
	ordem := []string{}
	comEtapaDeBanco(t, func(context.Context, *pgxpool.Pool, string) error {
		ordem = append(ordem, "banco")
		return nil
	})
	rem := &removedorFalso{ordem: &ordem}
	svc := NovoPrivacidadeService(nil).ComRemovedorDeLogin(rem)

	if err := svc.ExcluirConta(context.Background(), "u1", ConfirmacaoExclusaoConta); err != nil {
		t.Fatalf("excluir: %v", err)
	}
	if len(ordem) != 2 || ordem[0] != "banco" || ordem[1] != "login" {
		t.Fatalf("ordem = %v, quer [banco login]", ordem)
	}
}

func TestExcluirContaFalhaNoBancoNaoChamaLogin(t *testing.T) {
	comEtapaDeBanco(t, func(context.Context, *pgxpool.Pool, string) error {
		return errors.New("banco fora")
	})
	rem := &removedorFalso{}
	svc := NovoPrivacidadeService(nil).ComRemovedorDeLogin(rem)

	if err := svc.ExcluirConta(context.Background(), "u1", ConfirmacaoExclusaoConta); err == nil {
		t.Fatal("esperava erro do banco")
	}
	if rem.chamadas != 0 {
		t.Fatalf("login chamado %d vez(es) após falha do banco", rem.chamadas)
	}
}

func TestExcluirContaFalhaNoLoginViraErrLoginNaoRemovido(t *testing.T) {
	comEtapaDeBanco(t, func(context.Context, *pgxpool.Pool, string) error { return nil })
	rem := &removedorFalso{erro: errors.New("admin api 500")}
	svc := NovoPrivacidadeService(nil).ComRemovedorDeLogin(rem)

	err := svc.ExcluirConta(context.Background(), "u1", ConfirmacaoExclusaoConta)
	if !errors.Is(err, ErrLoginNaoRemovido) {
		t.Fatalf("err = %v, quer ErrLoginNaoRemovido", err)
	}
}

func TestExcluirContaSemRemovedorSoApagaDados(t *testing.T) {
	chamou := false
	comEtapaDeBanco(t, func(context.Context, *pgxpool.Pool, string) error {
		chamou = true
		return nil
	})
	svc := NovoPrivacidadeService(nil)

	if err := svc.ExcluirConta(context.Background(), "u1", ConfirmacaoExclusaoConta); err != nil {
		t.Fatalf("excluir: %v", err)
	}
	if !chamou {
		t.Fatal("etapa de banco não rodou")
	}
}

func TestExcluirContaConfirmacaoErradaNaoTocaNoBanco(t *testing.T) {
	comEtapaDeBanco(t, func(context.Context, *pgxpool.Pool, string) error {
		t.Fatal("banco não deveria ser chamado")
		return nil
	})
	rem := &removedorFalso{}
	svc := NovoPrivacidadeService(nil).ComRemovedorDeLogin(rem)

	if err := svc.ExcluirConta(context.Background(), "u1", "apagar"); !errors.Is(err, ErrCampoInvalido) {
		t.Fatalf("err = %v, quer ErrCampoInvalido", err)
	}
	if rem.chamadas != 0 {
		t.Fatal("login não deveria ser chamado")
	}
}
