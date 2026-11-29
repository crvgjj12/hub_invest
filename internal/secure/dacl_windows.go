//go:build windows

package secure

import (
	"errors"
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

// DACL do diretório e do arquivo do cofre.
//
// A regra: uma única ACE de acesso total para o SID do usuário atual, com a
// herança desligada (DACL protegida). Qualquer outra ACE — "Users",
// "Authenticated Users", "SYSTEM" — sai.
//
// Usei `golang.org/x/sys/windows` em vez de chamar a API à mão: as funções
// dele já tratam ponteiros de memória do Windows de forma aceita pelo
// `go vet` e testada por muita gente.

// restringirDACL aplica a DACL restrita ao caminho.
func restringirDACL(caminho string) error {
	_, err := aplicarDACLRestrita(caminho, true)
	return err
}

// restringirDACLArquivo faz o mesmo para um arquivo.
func restringirDACLArquivo(caminho string) error {
	_, err := aplicarDACLRestrita(caminho, false)
	return err
}

// aplicarDACLRestrita monta e grava a DACL com uma ACE só.
//
// Detalhe que custou caro: `ACLFromEntries` com `mergedACL = nil` cria uma ACL
// nova, mas se o objeto já tinha ACE herdada do pai, ela volta porque a DACL
// não está protegida. Por isso a ordem importa: primeiro gravamos a DACL
// protegida (só a nossa ACE), e só então confirmamos que sobrou uma.
func aplicarDACLRestrita(caminho string, diretorio bool) (int, error) {
	sid, err := sidDoUsuarioAtual()
	if err != nil {
		return 0, err
	}

	// Herança: diretório herda para filhos; arquivo não tem filhos.
	inherit := uint32(0)
	if diretorio {
		inherit = windows.OBJECT_INHERIT_ACE | windows.CONTAINER_INHERIT_ACE
	}

	acesso := windows.EXPLICIT_ACCESS{
		AccessPermissions: windows.GENERIC_ALL,
		AccessMode:        windows.GRANT_ACCESS,
		Inheritance:       inherit,
		Trustee: windows.TRUSTEE{
			TrusteeForm:  windows.TRUSTEE_IS_SID,
			TrusteeType:  windows.TRUSTEE_IS_USER,
			TrusteeValue: windows.TrusteeValueFromSID(sid),
		},
	}

	// ACL nova a partir de entradas vazias (nil), sem mesclar com a atual.
	acl, err := windows.ACLFromEntries([]windows.EXPLICIT_ACCESS{acesso}, nil)
	if err != nil {
		return 0, fmt.Errorf("montar DACL: %w", err)
	}

	// Primeiro aplica PROTECTED (desliga herança) com a DACL existente, para
	// que as ACEs herdadas parem de ser reaplicadas.
	if err := windows.SetNamedSecurityInfo(
		caminho,
		windows.SE_FILE_OBJECT,
		windows.SECURITY_INFORMATION(windows.DACL_SECURITY_INFORMATION|
			windows.PROTECTED_DACL_SECURITY_INFORMATION),
		nil, nil, nil, nil,
	); err != nil {
		return 0, fmt.Errorf("proteger DACL: %w", err)
	}

	// Agora grava a DACL com uma ACE só.
	if err := windows.SetNamedSecurityInfo(
		caminho,
		windows.SE_FILE_OBJECT,
		windows.SECURITY_INFORMATION(windows.DACL_SECURITY_INFORMATION|
			windows.PROTECTED_DACL_SECURITY_INFORMATION),
		nil, nil, acl, nil,
	); err != nil {
		return 0, fmt.Errorf("gravar DACL: %w", err)
	}
	return int(acl.AceCount), nil
}

// sidDoUsuarioAtual devolve o SID do dono do processo.
func sidDoUsuarioAtual() (*windows.SID, error) {
	var token windows.Token
	proc, err := windows.GetCurrentProcess()
	if err != nil {
		return nil, fmt.Errorf("processo atual: %w", err)
	}
	if err := windows.OpenProcessToken(proc, windows.TOKEN_QUERY, &token); err != nil {
		return nil, fmt.Errorf("abrir token: %w", err)
	}
	defer token.Close()

	tu, err := token.GetTokenUser()
	if err != nil {
		return nil, fmt.Errorf("token user: %w", err)
	}
	return tu.User.Sid, nil
}

// DescreverDACL devolve as ACEs do caminho, para o teste conferir.
func DescreverDACL(caminho string) ([]string, error) {
	sd, err := windows.GetNamedSecurityInfo(
		caminho, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return nil, fmt.Errorf("ler descritor: %w", err)
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return nil, fmt.Errorf("ler DACL: %w", err)
	}
	if dacl == nil {
		return nil, errors.New("objeto sem DACL (acesso total)")
	}

	var descricoes []string
	for i := uint32(0); i < uint32(dacl.AceCount); i++ {
		var ace *windows.ACCESS_ALLOWED_ACE
		if err := windows.GetAce(dacl, i, &ace); err != nil {
			return nil, fmt.Errorf("ACE %d: %w", i, err)
		}
		descricoes = append(descricoes, fmt.Sprintf("tipo=%d flags=0x%02x mascara=0x%08x",
			ace.Header.AceType, ace.Header.AceFlags, ace.Mask))
	}
	return descricoes, nil
}

// HerancaDesligada informa se a DACL é protegida (sem herança do pai).
func HerancaDesligada(caminho string) (bool, error) {
	sd, err := windows.GetNamedSecurityInfo(
		caminho, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return false, fmt.Errorf("ler descritor: %w", err)
	}
	controle, _, err := sd.Control()
	if err != nil {
		return false, err
	}
	return controle&windows.SE_DACL_PROTECTED != 0, nil
}

// ContarACEs devolve quantas ACEs a DACL tem. O teste exige exatamente 1.
func ContarACEs(caminho string) (int, error) {
	sd, err := windows.GetNamedSecurityInfo(
		caminho, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return 0, err
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return 0, err
	}
	if dacl == nil {
		return 0, errors.New("sem DACL")
	}
	return int(dacl.AceCount), nil
}

// ContarACEsEfetivas conta só as ACEs que valem para o próprio objeto.
//
// Uma ACE de diretório com OI|CI aparece duas vezes na DACL: uma para o
// próprio diretório e outra marcada como INHERIT_ONLY, que só vale para os
// filhos. A segunda não dá acesso a este objeto — contá-la faria o teste
// falhar sem haver problema.
func ContarACEsEfetivas(caminho string) (int, error) {
	sd, err := windows.GetNamedSecurityInfo(
		caminho, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return 0, err
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return 0, err
	}
	if dacl == nil {
		return 0, errors.New("sem DACL")
	}

	n := 0
	for i := uint32(0); i < uint32(dacl.AceCount); i++ {
		var ace *windows.ACCESS_ALLOWED_ACE
		if err := windows.GetAce(dacl, i, &ace); err != nil {
			return 0, err
		}
		// INHERIT_ONLY_ACE: a ACE só se aplica aos filhos, não a este objeto.
		if ace.Header.AceFlags&windows.INHERIT_ONLY_ACE != 0 {
			continue
		}
		n++
	}
	return n, nil
}

// SIDsDasACEs devolve o SID de cada ACE, como texto.
func SIDsDasACEs(caminho string) ([]string, error) {
	return sidsDasACEs(caminho, false)
}

// SIDsDasACEsEfetivas devolve o SID das ACEs que valem para o próprio objeto,
// ignorando as marcadas como INHERIT_ONLY (que só valem para os filhos).
func SIDsDasACEsEfetivas(caminho string) ([]string, error) {
	return sidsDasACEs(caminho, true)
}

func sidsDasACEs(caminho string, somenteEfetivas bool) ([]string, error) {
	sd, err := windows.GetNamedSecurityInfo(
		caminho, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return nil, err
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return nil, err
	}
	if dacl == nil {
		return nil, errors.New("sem DACL")
	}

	var sids []string
	for i := uint32(0); i < uint32(dacl.AceCount); i++ {
		var ace *windows.ACCESS_ALLOWED_ACE
		if err := windows.GetAce(dacl, i, &ace); err != nil {
			return nil, err
		}
		if ace.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE {
			continue
		}
		if somenteEfetivas && ace.Header.AceFlags&windows.INHERIT_ONLY_ACE != 0 {
			continue
		}
		sid := (*windows.SID)(unsafe.Pointer(&ace.SidStart))
		sids = append(sids, sid.String())
	}
	return sids, nil
}
