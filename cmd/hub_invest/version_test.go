package main

import "testing"

func TestFormatarVersao(t *testing.T) {
	if got := formatarVersao("hub_invest", "v0.0.0-teste"); got != "hub_invest v0.0.0-teste\n" {
		t.Fatalf("formatarVersao = %q", got)
	}
}

func TestFlagVersion(t *testing.T) {
	addr, mostrar := lerFlags([]string{"-version"})
	if !mostrar {
		t.Fatal("-version não foi reconhecido")
	}
	if addr != defaultAddr() {
		t.Errorf("addr = %q, quer o default", addr)
	}

	if _, mostrar := lerFlags(nil); mostrar {
		t.Fatal("sem -version, a versão não deve ser impressa")
	}

	if _, mostrar := lerFlags([]string{"-addr", "127.0.0.1:4444"}); mostrar {
		t.Fatal("-addr sozinho não imprime versão")
	}
}
