package main

// version é sobrescrita no build: -ldflags "-X main.version=<tag>".
var version = "dev"

// formatarVersao é a linha impressa por `hubctl version`.
func formatarVersao(programa, v string) string {
	return programa + " " + v + "\n"
}
