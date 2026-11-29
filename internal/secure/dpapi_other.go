//go:build !windows

package secure

import "errors"

func proteger([]byte) ([]byte, error) {
	return nil, ErrPlataformaNaoSuportada
}

func desproteger([]byte) ([]byte, error) {
	return nil, ErrPlataformaNaoSuportada
}

func restringirDACL(string) error {
	return errors.New("DACL só é aplicada no Windows")
}

func restringirDACLArquivo(string) error {
	return errors.New("DACL só é aplicada no Windows")
}
