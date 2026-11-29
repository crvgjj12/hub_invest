//go:build !windows

package main

import (
	"fmt"
	"os"
)

// isTerminal informa se há terminal interativo para digitar sem eco.
func isTerminal() bool {
	fi, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

// lerSemEco desliga o eco do terminal e lê uma linha.
func lerSemEco() (string, error) {
	return "", fmt.Errorf("leitura sem eco não implementada neste sistema; use --dsn-env")
}
