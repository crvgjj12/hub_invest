// Package secure guarda o segredo local do app: a connection string do
// `hub_app`, cifrada por DPAPI, num diretório com DACL restrita.
//
// O que este pacote NÃO faz, de propósito:
//
//   - Não aceita segredo por argumento de linha de comando (fica no histórico
//     e na lista de processos) nem por variável de ambiente em produção.
//   - Não grava texto em claro em nenhum caminho.
//   - Não aceita diretório fora do LOCALAPPDATA do usuário.
package secure

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Erros sentinela.
var (
	ErrSemLocalAppData        = errors.New("LOCALAPPDATA não definido")
	ErrDiretorioInvalido      = errors.New("diretório de dados fora do esperado")
	ErrSegredoAusente         = errors.New("segredo não configurado")
	ErrSegredoCorrompido      = errors.New("segredo ilegível")
	ErrPlataformaNaoSuportada = errors.New("cofre local requer Windows")
)

// Dir devolve o diretório de dados do app, criando com DACL restrita.
//
// É `%LOCALAPPDATA%\hub_invest`. Fora do repositório e fora de pasta
// sincronizada (D6).
func Dir() (string, error) {
	if runtime.GOOS != "windows" {
		return "", ErrPlataformaNaoSuportada
	}
	base := os.Getenv("LOCALAPPDATA")
	if strings.TrimSpace(base) == "" {
		return "", ErrSemLocalAppData
	}
	dir := filepath.Join(base, "hub_invest")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("criar diretório: %w", err)
	}
	if err := restringirDACL(dir); err != nil {
		return "", fmt.Errorf("aplicar DACL: %w", err)
	}
	return dir, nil
}

// CaminhoDoCofre devolve o arquivo onde fica o segredo cifrado.
func CaminhoDoCofre() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "hub_app.dat"), nil
}

// Salvar cifra e grava o segredo.
//
// Antes de gravar, confere que o diretório está dentro do `LOCALAPPDATA`: um
// caminho manipulado por variável não deve apontar para pasta sincronizada.
func Salvar(segredo string) error {
	if strings.TrimSpace(segredo) == "" {
		return errors.New("segredo vazio")
	}
	caminho, err := CaminhoDoCofre()
	if err != nil {
		return err
	}
	if err := conferirDentroDoLocalAppData(caminho); err != nil {
		return err
	}

	cifrado, err := proteger([]byte(segredo))
	if err != nil {
		return fmt.Errorf("cifrar: %w", err)
	}
	// 0600: só o dono lê. A DACL do diretório é a defesa principal; o modo é
	// a segunda.
	if err := os.WriteFile(caminho, cifrado, 0o600); err != nil {
		return fmt.Errorf("gravar cofre: %w", err)
	}
	return restringirDACLArquivo(caminho)
}

// Carregar lê e decifra o segredo.
func Carregar() (string, error) {
	caminho, err := CaminhoDoCofre()
	if err != nil {
		return "", err
	}
	cifrado, err := os.ReadFile(caminho)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", ErrSegredoAusente
		}
		return "", fmt.Errorf("ler cofre: %w", err)
	}
	claro, err := desproteger(cifrado)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrSegredoCorrompido, err)
	}
	if strings.TrimSpace(string(claro)) == "" {
		return "", ErrSegredoCorrompido
	}
	return string(claro), nil
}

// Existe informa se há segredo gravado.
func Existe() bool {
	caminho, err := CaminhoDoCofre()
	if err != nil {
		return false
	}
	_, err = os.Stat(caminho)
	return err == nil
}

// Apagar remove o segredo local.
func Apagar() error {
	caminho, err := CaminhoDoCofre()
	if err != nil {
		return err
	}
	err = os.Remove(caminho)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// conferirDentroDoLocalAppData recusa caminho que escape do LOCALAPPDATA.
func conferirDentroDoLocalAppData(caminho string) error {
	base := os.Getenv("LOCALAPPDATA")
	if strings.TrimSpace(base) == "" {
		return ErrSemLocalAppData
	}
	absCaminho, err := filepath.Abs(caminho)
	if err != nil {
		return err
	}
	absBase, err := filepath.Abs(base)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(absBase, absCaminho)
	if err != nil {
		return ErrDiretorioInvalido
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("%w: %q", ErrDiretorioInvalido, absCaminho)
	}
	return nil
}
