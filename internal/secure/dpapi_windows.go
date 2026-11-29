//go:build windows

package secure

import (
	"errors"
	"fmt"
	"syscall"
	"unsafe"
)

var (
	modCrypt32             = syscall.NewLazyDLL("crypt32.dll")
	modKernel32            = syscall.NewLazyDLL("kernel32.dll")
	procCryptProtectData   = modCrypt32.NewProc("CryptProtectData")
	procCryptUnprotectData = modCrypt32.NewProc("CryptUnprotectData")
	procLocalFree          = modKernel32.NewProc("LocalFree")
)

// dataBlob espelha DATA_BLOB da API do Windows.
type dataBlob struct {
	cbData uint32
	pbData *byte
}

func novoBlob(b []byte) *dataBlob {
	if len(b) == 0 {
		return &dataBlob{}
	}
	return &dataBlob{cbData: uint32(len(b)), pbData: &b[0]}
}

func (b *dataBlob) bytes() []byte {
	if b.pbData == nil || b.cbData == 0 {
		return nil
	}
	out := make([]byte, b.cbData)
	copy(out, unsafe.Slice(b.pbData, b.cbData))
	return out
}

// proteger cifra com DPAPI no escopo do usuário atual.
//
// CRYPTPROTECT_UI_FORBIDDEN: nunca abrir diálogo. Se o Windows precisar
// pedir algo, falha em vez de travar a aplicação.
const uiForbidden = 0x1

func proteger(claro []byte) ([]byte, error) {
	if len(claro) == 0 {
		return nil, errors.New("dado vazio")
	}
	in := novoBlob(claro)
	var out dataBlob

	// A entropia extra amarra o blob a este app: outro programa do mesmo
	// usuário não decifra só com DPAPI.
	entropia := novoBlob([]byte("hub_invest.v1"))

	ret, _, err := procCryptProtectData.Call(
		uintptr(unsafe.Pointer(in)),
		0,
		uintptr(unsafe.Pointer(entropia)),
		0,
		0,
		uiForbidden,
		uintptr(unsafe.Pointer(&out)),
	)
	if ret == 0 {
		return nil, fmt.Errorf("CryptProtectData: %w", err)
	}
	defer procLocalFree.Call(uintptr(unsafe.Pointer(out.pbData)))

	resultado := out.bytes()
	if len(resultado) == 0 {
		return nil, errors.New("CryptProtectData devolveu vazio")
	}
	return resultado, nil
}

// desproteger decifra o blob DPAPI.
func desproteger(cifrado []byte) ([]byte, error) {
	if len(cifrado) == 0 {
		return nil, errors.New("dado vazio")
	}
	in := novoBlob(cifrado)
	var out dataBlob
	entropia := novoBlob([]byte("hub_invest.v1"))

	ret, _, err := procCryptUnprotectData.Call(
		uintptr(unsafe.Pointer(in)),
		0,
		uintptr(unsafe.Pointer(entropia)),
		0,
		0,
		uiForbidden,
		uintptr(unsafe.Pointer(&out)),
	)
	if ret == 0 {
		return nil, fmt.Errorf("CryptUnprotectData: %w", err)
	}
	defer procLocalFree.Call(uintptr(unsafe.Pointer(out.pbData)))

	return out.bytes(), nil
}
