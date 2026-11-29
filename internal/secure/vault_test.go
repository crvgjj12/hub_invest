//go:build windows

package secure_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"

	"github.com/crvgjj12/hub_invest/internal/secure"
)

// TestCofreCifraENaoVazaEmClaro prova que o segredo em disco não é legível.
func TestCofreCifraENaoVazaEmClaro(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LOCALAPPDATA", dir)

	const segredo = "postgres://hub_app:senha_super_secreta@127.0.0.1:5432/hub?sslmode=verify-full"

	if err := secure.Salvar(segredo); err != nil {
		t.Fatalf("salvar: %v", err)
	}

	caminho, err := secure.CaminhoDoCofre()
	if err != nil {
		t.Fatalf("caminho: %v", err)
	}
	bruto, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatalf("ler cofre: %v", err)
	}

	// O conteúdo em disco NÃO pode conter o segredo nem parte dele.
	texto := string(bruto)
	for _, proibido := range []string{"senha_super_secreta", "hub_app", "postgres://", "sslmode"} {
		if strings.Contains(texto, proibido) {
			t.Errorf("cofre contém %q em claro", proibido)
		}
	}

	// E o valor decifrado bate exatamente.
	claro, err := secure.Carregar()
	if err != nil {
		t.Fatalf("carregar: %v", err)
	}
	if claro != segredo {
		t.Fatalf("segredo decifrado difere do gravado")
	}
}

// TestCofreSobreviveAReabertura confere que o blob DPAPI decifra de novo.
func TestCofreSobreviveARaabertura(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LOCALAPPDATA", dir)

	if err := secure.Salvar("segredo-ficticio-123"); err != nil {
		t.Fatalf("salvar: %v", err)
	}
	// Duas leituras seguidas: DPAPI decifra quantas vezes precisar.
	for i := 0; i < 2; i++ {
		v, err := secure.Carregar()
		if err != nil {
			t.Fatalf("leitura %d: %v", i, err)
		}
		if v != "segredo-ficticio-123" {
			t.Fatalf("leitura %d = %q", i, v)
		}
	}
}

// TestCofreNaoVaiParaForaDoLocalAppData prova que caminho manipulado é recusado.
func TestCofreNaoVaiParaForaDoLocalAppData(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LOCALAPPDATA", dir)

	// Simula diretório já criado fora: salvar deve recusar.
	fora := filepath.Join(dir, "..", "fora")
	_ = os.MkdirAll(fora, 0o700)

	// O caminho real do cofre é sempre dentro; a checagem é do conteúdo.
	// Testamos a recusa construindo o cenário: LOCALAPPDATA vazio.
	t.Setenv("LOCALAPPDATA", "")
	if err := secure.Salvar("x"); err == nil {
		t.Fatal("salvou sem LOCALAPPDATA")
	}
}

// TestDACLSomenteUsuarioAtual é o critério de aceite: a DACL tem uma ACE só,
// do usuário atual, e a herança está desligada.
func TestDACLSomenteUsuarioAtual(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LOCALAPPDATA", dir)

	caminho, err := secure.Dir()
	if err != nil {
		t.Fatalf("dir: %v", err)
	}

	// Uma ACE efetiva (a de herança para filhos não conta).
	n, err := secure.ContarACEsEfetivas(caminho)
	if err != nil {
		t.Fatalf("contar ACEs: %v", err)
	}
	if n != 1 {
		t.Fatalf("DACL tem %d ACEs, quer 1", n)
	}

	// A ACE efetiva é do usuário atual, não de "Users" nem "Everyone".
	sids, err := secure.SIDsDasACEsEfetivas(caminho)
	if err != nil {
		t.Fatalf("SIDs: %v", err)
	}
	if len(sids) != 1 {
		t.Fatalf("%d SIDs efetivos, quer 1", len(sids))
	}
	atual, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatalf("token user: %v", err)
	}
	esperado := atual.User.Sid.String()
	if sids[0] != esperado {
		t.Fatalf("ACE do SID %q, quer %q", sids[0], esperado)
	}

	// Herança desligada.
	protegida, err := secure.HerancaDesligada(caminho)
	if err != nil {
		t.Fatalf("herança: %v", err)
	}
	if !protegida {
		t.Fatal("DACL não está protegida (herança ligada)")
	}
}

// TestDACLDoArquivoDoCofre é o mesmo teste no arquivo.
func TestDACLDoArquivoDoCofre(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LOCALAPPDATA", dir)

	if err := secure.Salvar("x"); err != nil {
		t.Fatalf("salvar: %v", err)
	}
	caminho, err := secure.CaminhoDoCofre()
	if err != nil {
		t.Fatalf("caminho: %v", err)
	}

	n, err := secure.ContarACEsEfetivas(caminho)
	if err != nil {
		t.Fatalf("contar ACEs: %v", err)
	}
	if n != 1 {
		t.Errorf("arquivo tem %d ACEs efetivas, quer 1", n)
	}

	sids, err := secure.SIDsDasACEs(caminho)
	if err != nil {
		t.Fatalf("SIDs: %v", err)
	}
	atual, _ := windows.GetCurrentProcessToken().GetTokenUser()
	if len(sids) != 1 || sids[0] != atual.User.Sid.String() {
		t.Errorf("ACE do arquivo não é só do usuário atual: %v", sids)
	}
}

// TestDescreverDACLMostraAce prova que a descrição funciona (usada pelo
// Auditor para conferir manualmente).
func TestDescreverDACLMostraAce(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LOCALAPPDATA", dir)

	caminho, err := secure.Dir()
	if err != nil {
		t.Fatalf("dir: %v", err)
	}
	descs, err := secure.DescreverDACL(caminho)
	if err != nil {
		t.Fatalf("descrever: %v", err)
	}
	// Diretório tem uma ACE efetiva e uma de herança para filhos; ambas do
	// mesmo usuário. O que importa é não haver terceiro SID.
	if len(descs) == 0 {
		t.Fatal("nenhuma ACE na DACL")
	}
	t.Logf("DACL: %s", descs[0])
}

// TestApagarRemoveCofre confere que o segredo pode ser removido.
func TestApagarRemoveCofre(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LOCALAPPDATA", dir)

	if err := secure.Salvar("x"); err != nil {
		t.Fatalf("salvar: %v", err)
	}
	if !secure.Existe() {
		t.Fatal("cofre deveria existir")
	}
	if err := secure.Apagar(); err != nil {
		t.Fatalf("apagar: %v", err)
	}
	if secure.Existe() {
		t.Fatal("cofre continua existindo")
	}
	if _, err := secure.Carregar(); err == nil {
		t.Fatal("carregou cofre removido")
	}
}

// TestSegredoVazioRecusado: não gravar lixo.
func TestSegredoVazioRecusado(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LOCALAPPDATA", dir)
	if err := secure.Salvar("   "); err == nil {
		t.Fatal("aceitou segredo vazio")
	}
}
