package main

import "testing"

func TestFormatarVersao(t *testing.T) {
	if got := formatarVersao("hubctl", "v0.0.0-teste"); got != "hubctl v0.0.0-teste\n" {
		t.Fatalf("formatarVersao = %q", got)
	}
}
