package store

import (
	"errors"
	"strings"
	"testing"
)

// TestSanitizeText remove do texto qualquer coisa que identifique o servidor ou
// o usuário. É a defesa que impede a connection string de aparecer em log.
func TestSanitizeText(t *testing.T) {
	casos := []struct {
		nome      string
		entrada   string
		naoPode   []string
		deveFicar []string
	}{
		{
			nome:      "mensagem do pgx com user e endereço",
			entrada:   "failed to connect to `user=usuario_segredo database=hub_test`: 127.0.0.1:1 (127.0.0.1): dial error",
			naoPode:   []string{"usuario_segredo", "127.0.0.1", "hub_test"},
			deveFicar: []string{"failed to connect"},
		},
		{
			nome:    "DSN completa",
			entrada: "cannot open postgres://usuario:senha@10.0.0.5:5432/hub?sslmode=verify-full",
			naoPode: []string{"usuario", "senha", "10.0.0.5"},
		},
		{
			nome:    "IPv6 entre colchetes",
			entrada: "dial [::1]:5432: refused",
			naoPode: []string{"::1"},
		},
		{
			nome:      "texto sem endereço fica igual",
			entrada:   "tabela app.accounts não encontrada",
			deveFicar: []string{"app.accounts", "não encontrada"},
		},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			saida := sanitizeText(c.entrada)
			for _, proibido := range c.naoPode {
				if strings.Contains(saida, proibido) {
					t.Errorf("vazou %q: %s", proibido, saida)
				}
			}
			for _, esperado := range c.deveFicar {
				if !strings.Contains(saida, esperado) {
					t.Errorf("perdeu %q: %s", esperado, saida)
				}
			}
		})
	}
}

// TestSanitizeTextoNaoVazio confere que a função não devolve vazio nem entra em
// laço: um scrubber que trava é pior que um que vaza.
func TestSanitizeTextoNaoVazio(t *testing.T) {
	entradas := []string{
		"",
		"[",
		"[]",
		"a:b",
		"user=",
		"postgres://",
		"::::::",
		"1.2.3.4:1",
	}
	for _, e := range entradas {
		got := sanitizeText(e)
		if e != "" && got == "" {
			t.Errorf("entrada %q virou vazio", e)
		}
	}
}

func TestSanitizeErrNil(t *testing.T) {
	if err := sanitize(nil); err != nil {
		t.Fatalf("sanitize(nil) = %v, quer nil", err)
	}
}

func TestSanitizeErroComum(t *testing.T) {
	err := sanitize(errors.New("boom"))
	if err == nil || err.Error() != "boom" {
		t.Fatalf("sanitize perdeu a mensagem: %v", err)
	}
}

// TestRedactDSN confere a versão usada em diagnóstico.
func TestRedactDSN(t *testing.T) {
	got := RedactDSN("postgres://usuario:senha@db.exemplo.com:5432/hub")
	for _, proibido := range []string{"usuario", "senha", "db.exemplo.com"} {
		if strings.Contains(got, proibido) {
			t.Errorf("RedactDSN vazou %q: %s", proibido, got)
		}
	}
	if !strings.Contains(got, "5432") {
		t.Errorf("RedactDSN deveria manter a porta: %s", got)
	}
}

func TestRedactDSNInvalida(t *testing.T) {
	got := RedactDSN("isto nao e uma dsn")
	// url.Parse aceita qualquer texto como caminho relativo; o que importa é
	// que não devolva o texto com aparência de segredo.
	if strings.Contains(got, "@") {
		t.Fatalf("RedactDSN = %q", got)
	}
}
