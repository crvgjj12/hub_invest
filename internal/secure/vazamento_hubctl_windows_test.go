package secure_test

// Parte C do b08-supa (1.11, 1.12): o hubctl roda como subprocesso de verdade,
// com HOME/APPDATA/LOCALAPPDATA num TempDir, e nem a saída nem os arquivos que
// ele cria podem trazer a sentinela. O `hubctl config` só aceita a DSN num
// console (sem eco), então ele roda num pseudoconsole (ConPTY) e a DSN é
// digitada como um usuário faria. Só _test.go: nada de produção muda.

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

// ambienteHubctl é um processo do hubctl isolado: binário recém-compilado e
// perfil do usuário apontando para pastas temporárias.
type ambienteHubctl struct {
	exe    string
	perfil string // HOME, USERPROFILE, APPDATA e LOCALAPPDATA ficam aqui dentro
	env    []string
}

func novoAmbienteHubctl(t *testing.T) *ambienteHubctl {
	t.Helper()
	bin := t.TempDir()
	exe := filepath.Join(bin, "hubctl.exe")
	goExe := filepath.Join(runtime.GOROOT(), "bin", "go.exe") //nolint:staticcheck // teste: go do próprio build
	build := exec.Command(goExe, "build", "-o", exe, "./cmd/hubctl")
	build.Dir = raizDoModulo(t)
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build hubctl: %v: %s", err, out)
	}
	perfil := t.TempDir()
	pastas := map[string]string{
		"HOME":         filepath.Join(perfil, "home"),
		"USERPROFILE":  filepath.Join(perfil, "home"),
		"APPDATA":      filepath.Join(perfil, "appdata"),
		"LOCALAPPDATA": filepath.Join(perfil, "localappdata"),
		"TEMP":         filepath.Join(perfil, "temp"),
		"TMP":          filepath.Join(perfil, "temp"),
	}
	env := []string{"SYSTEMROOT=" + os.Getenv("SYSTEMROOT"), "PATH=" + os.Getenv("SYSTEMROOT")}
	for k, v := range pastas {
		if err := os.MkdirAll(v, 0o700); err != nil {
			t.Fatal(err)
		}
		env = append(env, k+"="+v)
	}
	return &ambienteHubctl{exe: exe, perfil: perfil, env: env}
}

func raizDoModulo(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		pai := filepath.Dir(dir)
		if pai == dir {
			t.Fatal("go.mod não encontrado")
		}
		dir = pai
	}
}

// rodar executa o hubctl com pipes (sem console): caminho de migrate, status e
// check com --dsn-env.
func (a *ambienteHubctl) rodar(t *testing.T, extraEnv []string, args ...string) (stdout, stderr string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, a.exe, args...)
	cmd.Env = append(append([]string{}, a.env...), extraEnv...)
	cmd.Dir = a.perfil
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	_ = cmd.Run() // o código de saída não importa aqui: importa o que sai
	if ctx.Err() != nil {
		t.Fatalf("hubctl %v passou de 60 s", args)
	}
	return out.String(), errb.String()
}

// rodarNoConsole executa o hubctl num pseudoconsole (ConPTY), espera o pedido
// da connection string, digita `entrada` + Enter e devolve tudo o que o
// console mostrou e o código de saída.
func (a *ambienteHubctl) rodarNoConsole(t *testing.T, entrada string, args ...string) (string, uint32) {
	t.Helper()
	var inR, inW, outR, outW windows.Handle
	if err := windows.CreatePipe(&inR, &inW, nil, 0); err != nil {
		t.Fatalf("pipe entrada: %v", err)
	}
	if err := windows.CreatePipe(&outR, &outW, nil, 0); err != nil {
		t.Fatalf("pipe saída: %v", err)
	}
	var hpc windows.Handle
	if err := windows.CreatePseudoConsole(windows.Coord{X: 250, Y: 40}, inR, outW, 0, &hpc); err != nil {
		t.Fatalf("CreatePseudoConsole: %v", err)
	}
	_ = windows.CloseHandle(inR)
	_ = windows.CloseHandle(outW)

	var (
		mu    sync.Mutex
		saida bytes.Buffer
		lido  = make(chan struct{})
	)
	go func() {
		defer close(lido)
		buf := make([]byte, 4096)
		for {
			var n uint32
			if err := windows.ReadFile(outR, buf, &n, nil); err != nil || n == 0 {
				return
			}
			mu.Lock()
			saida.Write(buf[:n])
			mu.Unlock()
		}
	}()
	texto := func() string { mu.Lock(); defer mu.Unlock(); return saida.String() }

	attrs, err := windows.NewProcThreadAttributeList(1)
	if err != nil {
		t.Fatal(err)
	}
	defer attrs.Delete()
	if err := attrs.Update(windows.PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE, *(*unsafe.Pointer)(unsafe.Pointer(&hpc)), unsafe.Sizeof(hpc)); err != nil {
		t.Fatalf("atributo pseudoconsole: %v", err)
	}
	si := windows.StartupInfoEx{ProcThreadAttributeList: attrs.List()}
	si.Cb = uint32(unsafe.Sizeof(si))
	si.Flags = windows.STARTF_USESTDHANDLES // não herda o stdio do go test; o console é o ConPTY
	linha, err := windows.UTF16PtrFromString(windows.ComposeCommandLine(append([]string{a.exe}, args...)))
	if err != nil {
		t.Fatal(err)
	}
	dir, _ := windows.UTF16PtrFromString(a.perfil)
	var pi windows.ProcessInformation
	err = windows.CreateProcess(nil, linha, nil, nil, false,
		windows.EXTENDED_STARTUPINFO_PRESENT|windows.CREATE_UNICODE_ENVIRONMENT,
		blocoAmbiente(a.env), dir, &si.StartupInfo, &pi)
	if err != nil {
		t.Fatalf("CreateProcess: %v", err)
	}
	defer windows.CloseHandle(pi.Process) //nolint:errcheck // teste
	defer windows.CloseHandle(pi.Thread)  //nolint:errcheck // teste

	digitou := false
	for prazo := time.Now().Add(20 * time.Second); time.Now().Before(prazo); {
		if strings.Contains(texto(), "connection string") {
			var n uint32
			if err := windows.WriteFile(inW, []byte(entrada+"\r"), &n, nil); err != nil {
				t.Fatalf("digitar: %v", err)
			}
			digitou = true
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !digitou {
		t.Fatalf("hubctl não pediu a connection string; console: %q", texto())
	}
	if ev, _ := windows.WaitForSingleObject(pi.Process, 30_000); ev != windows.WAIT_OBJECT_0 {
		_ = windows.TerminateProcess(pi.Process, 1)
		t.Fatalf("hubctl não terminou em 30 s; console: %q", texto())
	}
	var codigo uint32
	_ = windows.GetExitCodeProcess(pi.Process, &codigo)
	windows.ClosePseudoConsole(hpc) // fecha a saída: o leitor termina
	_ = windows.CloseHandle(inW)
	select {
	case <-lido:
	case <-time.After(5 * time.Second):
	}
	_ = windows.CloseHandle(outR)
	return texto(), codigo
}

// blocoAmbiente monta o bloco UTF-16 "K=V\0K=V\0\0" do CreateProcess.
func blocoAmbiente(env []string) *uint16 {
	var u []uint16
	for _, kv := range env {
		u = append(u, utf16.Encode([]rune(kv))...)
		u = append(u, 0)
	}
	u = append(u, 0)
	return &u[0]
}

// varrerArquivos (1.12): todo arquivo criado no perfil temporário, em bytes,
// sem a sentinela, os fragmentos de procurarSentinela nem "password=".
func varrerArquivos(t *testing.T, raiz string) int {
	t.Helper()
	n := 0
	err := filepath.WalkDir(raiz, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		n++
		procurarSentinela(t, "arquivo "+strings.TrimPrefix(p, raiz), string(b))
		// também em UTF-16LE (o Windows grava assim em alguns formatos)
		procurarSentinela(t, "arquivo utf16 "+strings.TrimPrefix(p, raiz), utf16ParaTexto(b))
		return nil
	})
	if err != nil {
		t.Fatalf("varrer %s: %v", raiz, err)
	}
	return n
}

func utf16ParaTexto(b []byte) string {
	if len(b) < 2 {
		return ""
	}
	u := make([]uint16, len(b)/2)
	for i := range u {
		u[i] = uint16(b[2*i]) | uint16(b[2*i+1])<<8
	}
	return string(utf16.Decode(u))
}

// 1.11 e 1.12: hubctl config, migrate, status e check em subprocesso.
func TestVazamentoHubctlSubprocesso(t *testing.T) {
	ctx := context.Background()
	pg := subirPostgresTeste(t, ctx)
	amb := novoAmbienteHubctl(t)

	caFile := filepath.Join(amb.perfil, "ca.pem")
	if err := os.WriteFile(caFile, pg.rootPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	dsnBanco := func(senha, banco string) string {
		return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=verify-full", sentinelaUser, senha, pg.host, pg.port, banco)
	}

	t.Run("config_grava_cofre_sem_vazar", func(t *testing.T) {
		console, codigo := amb.rodarNoConsole(t, dsnSentinela(), "config")
		if codigo != 0 {
			t.Fatalf("hubctl config saiu com %d; console: %q", codigo, strings.ReplaceAll(console, sentinelaSenha, "***"))
		}
		procurarSentinela(t, "hubctl config (console)", console)
		if !strings.Contains(console, "segredo gravado cifrado") {
			t.Fatalf("config não confirmou a gravação; console: %q", console)
		}
		if varrerArquivos(t, filepath.Join(amb.perfil, "localappdata")) == 0 {
			t.Fatal("o cofre DPAPI deveria ter criado ao menos um arquivo")
		}
	})

	t.Run("config_sem_console_recusa_sem_vazar", func(t *testing.T) {
		out, errOut := amb.rodar(t, []string{"HUB_APP_DSN=" + dsnSentinela()}, "config")
		procurarSentinela(t, "hubctl config stdout", out)
		procurarSentinela(t, "hubctl config stderr", errOut)
	})

	casos := []struct {
		nome, dsn string
		prepara   func()
	}{
		{"senha_certa", dsnBanco(sentinelaSenha, pgTestDB), func() { pg.definirSenhaSentinela(t, ctx, sentinelaSenha) }},
		{"senha_errada", dsnBanco(sentinelaSenha, pgTestDB), func() { pg.definirSenhaSentinela(t, ctx, "senha-diferente-b08") }},
		{"banco_inexistente", dsnBanco(sentinelaSenha, "db_inexistente_b08"), func() { pg.definirSenhaSentinela(t, ctx, sentinelaSenha) }},
		{"host_inexistente", strings.Replace(dsnSentinela(), "sslmode=require", "sslmode=verify-full", 1), func() {}},
		{"sslmode_fraco", dsnSentinela(), func() {}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			c.prepara()
			env := []string{"HUB_B08_DSN=" + c.dsn, "HUB_DB_CA_FILE=" + caFile}
			for _, sub := range []string{"migrate", "status", "check"} {
				out, errOut := amb.rodar(t, env, sub, "--dsn-env", "HUB_B08_DSN")
				if out == "" && errOut == "" {
					t.Fatalf("hubctl %s não disse nada: o teste não exercitou o comando", sub)
				}
				procurarSentinela(t, "hubctl "+sub+" stdout ("+c.nome+")", out)
				procurarSentinela(t, "hubctl "+sub+" stderr ("+c.nome+")", errOut)
			}
		})
	}

	t.Run("arquivos_do_perfil", func(t *testing.T) {
		// 1.12: TODOS os arquivos do TempDir, inclusive a raiz do perfil, que é
		// o cwd do hubctl (cmd.Dir e lpCurrentDirectory). Varrer só as
		// subpastas deixava passar um log gravado no diretório atual.
		if varrerArquivos(t, amb.perfil) == 0 {
			t.Fatal("o perfil temporário deveria ter ao menos um arquivo")
		}
	})
}
