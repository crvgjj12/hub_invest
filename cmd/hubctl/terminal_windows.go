//go:build windows

package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"syscall"
	"unsafe"
)

// isTerminal informa se há terminal interativo para digitar sem eco.
func isTerminal() bool {
	fi, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

var (
	kernel32           = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleMode = kernel32.NewProc("GetConsoleMode")
	procSetConsoleMode = kernel32.NewProc("SetConsoleMode")
)

const enableEchoInput = 0x0004

// lerSemEco lê uma linha do console com o eco desligado.
func lerSemEco() (string, error) {
	handle := syscall.Handle(os.Stdin.Fd())

	var modo uint32
	r, _, err := procGetConsoleMode.Call(uintptr(handle), uintptr(unsafe.Pointer(&modo)))
	if r == 0 {
		return "", fmt.Errorf("console não suporta modo sem eco: %w", err)
	}

	// Desliga eco.
	if r, _, err := procSetConsoleMode.Call(uintptr(handle), uintptr(modo&^enableEchoInput)); r == 0 {
		return "", fmt.Errorf("desligar eco: %w", err)
	}
	defer func() {
		_, _, _ = procSetConsoleMode.Call(uintptr(handle), uintptr(modo))
		fmt.Fprintln(os.Stderr)
	}()

	linha, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && linha == "" {
		return "", err
	}
	linha = strings.TrimRight(linha, "\r\n")
	if linha == "" {
		return "", errors.New("connection string vazia")
	}
	return linha, nil
}
