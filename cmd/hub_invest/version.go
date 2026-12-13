package main

// version é sobrescrita no build: -ldflags "-X main.version=<tag>".
var version = "dev"

// formatarVersao é a linha impressa por -version; o nome do programa vem na
// frente para o pacote ser autoexplicativo no terminal.
func formatarVersao(programa, v string) string {
	return programa + " " + v + "\n"
}
