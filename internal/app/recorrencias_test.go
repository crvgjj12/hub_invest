package app_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// Testes de integração da B07 com Postgres real, papel hub_app e RLS ligado.
// Os 5.x da tarefa. "super" é usado só para preparar e conferir dados.

const usuarioBRec = "22222222-2222-2222-2222-222222222222"

// hojeRec fixa "hoje" para a geração: horizonte de 12 meses a partir de 2026-03.
var hojeRec = time.Date(2026, 3, 15, 12, 0, 0, 0, time.UTC)

func (a *ambiente) recorrencias(hoje time.Time) *app.RecorrenciasService {
	return app.NovoRecorrenciasServiceComRelogio(a.app, func() time.Time { return hoje })
}

func textoRec(s string) *string { return &s }

func entradaRec(conta uuid.UUID, inicio string, fim *string, dia int) app.RecorrenciaEntrada {
	return app.RecorrenciaEntrada{
		Kind: "expense", Valor: 9900, DiaDoMes: dia, ContaID: &conta,
		InicioCompetencia: inicio, FimCompetencia: fim, Descricao: textoRec("Aluguel"),
	}
}

// contarOcorrencias conta as linhas vivas da recorrência (status vazio = todas).
func contarOcorrencias(t *testing.T, ctx context.Context, amb *ambiente, recID uuid.UUID, status string) int {
	t.Helper()
	var n int
	err := amb.super.QueryRow(ctx, `
		select count(*) from app.transactions
		 where recurrence_id = $1 and deleted_at is null and ($2 = '' or status = $2)`,
		recID, status).Scan(&n)
	if err != nil {
		t.Fatalf("contar ocorrências: %v", err)
	}
	return n
}

// statusDaCompetencia lê o status de uma ocorrência específica.
func statusDaCompetencia(t *testing.T, ctx context.Context, amb *ambiente, recID uuid.UUID, comp string) string {
	t.Helper()
	var s string
	err := amb.super.QueryRow(ctx, `
		select status from app.transactions
		 where recurrence_id = $1 and competencia = $2 and deleted_at is null`,
		recID, comp).Scan(&s)
	if err != nil {
		t.Fatalf("status de %s: %v", comp, err)
	}
	return s
}

// 5.1: criar mensal com conta gera uma planned por competência até o fim.
// 5.3: uma ocorrência planned por competência do início ao fim, sem passar.
func TestCriarRecorrenciaComContaGeraAteOFim(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.recorrencias(hojeRec)
	conta := parseUUID(t, criarConta(t, ctx, amb, "Conta"))

	fim := "2026-06"
	rec, err := svc.CriarRecorrencia(ctx, userA, entradaRec(conta, "2026-03", &fim, 5))
	if err != nil {
		t.Fatalf("criar: %v", err)
	}
	if n := contarOcorrencias(t, ctx, amb, rec.ID, "planned"); n != 4 {
		t.Fatalf("ocorrências planned = %d, quer 4 (03 a 06)", n)
	}
	if n := contarOcorrencias(t, ctx, amb, rec.ID, ""); n != 4 {
		t.Fatalf("ocorrências totais = %d, quer 4", n)
	}
}

// Sem fim, a geração vai até hoje + 12 meses (13 competências: 03/2026 a 03/2027).
func TestGeracaoSemFimVaiAoHorizonte(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.recorrencias(hojeRec)
	conta := parseUUID(t, criarConta(t, ctx, amb, "Conta"))

	rec, err := svc.CriarRecorrencia(ctx, userA, entradaRec(conta, "2026-03", nil, 5))
	if err != nil {
		t.Fatalf("criar: %v", err)
	}
	if n := contarOcorrencias(t, ctx, amb, rec.ID, ""); n != 13 {
		t.Fatalf("ocorrências = %d, quer 13 (03/2026 a 03/2027)", n)
	}
}

// 5.1: com cartão funciona; conta e cartão juntos é recusado pela aplicação e
// pelo banco.
func TestRecorrenciaContaOuCartaoNuncaOsDois(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.recorrencias(hojeRec)
	conta := parseUUID(t, criarConta(t, ctx, amb, "Conta"))
	cartaoID, _ := criarCartao(t, ctx, amb, "Cartão")
	cartao := parseUUID(t, cartaoID)

	fim := "2026-04"
	comCartao := app.RecorrenciaEntrada{
		Kind: "expense", Valor: 500, DiaDoMes: 10, CartaoID: &cartao,
		InicioCompetencia: "2026-03", FimCompetencia: &fim,
	}
	if _, err := svc.CriarRecorrencia(ctx, userA, comCartao); err != nil {
		t.Fatalf("criar com cartão: %v", err)
	}

	ambos := entradaRec(conta, "2026-03", &fim, 10)
	ambos.CartaoID = &cartao
	if _, err := svc.CriarRecorrencia(ctx, userA, ambos); !errors.Is(err, app.ErrRegraDeNegocio) {
		t.Fatalf("conta e cartão juntos: erro = %v, quer regra de negócio", err)
	}

	// Mesma regra no banco, sem passar pela aplicação.
	_, err := amb.super.Exec(ctx, `
		insert into app.recurrences (user_id, account_id, card_id, kind, amount, day_of_month, start_comp)
		values ($1, $2, $3, 'expense', 500, 10, '2026-03')`, userA, conta, cartao)
	if err == nil {
		t.Fatalf("banco aceitou conta e cartão juntos")
	}
}

// 5.2: fim anterior ao início é recusado.
func TestRecorrenciaFimAntesDoInicioRecusado(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.recorrencias(hojeRec)
	conta := parseUUID(t, criarConta(t, ctx, amb, "Conta"))

	fim := "2026-01"
	if _, err := svc.CriarRecorrencia(ctx, userA, entradaRec(conta, "2026-03", &fim, 5)); !errors.Is(err, app.ErrRegraDeNegocio) {
		t.Fatalf("fim antes do início: erro = %v, quer regra de negócio", err)
	}
}

// 5.4: dez gerações simultâneas, com as linhas apagadas, criam exatamente uma
// linha por competência, sem erro.
func TestGeracaoConcorrenteUmaLinhaPorCompetencia(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.recorrencias(hojeRec)
	conta := parseUUID(t, criarConta(t, ctx, amb, "Conta"))

	fim := "2026-05"
	rec, err := svc.CriarRecorrencia(ctx, userA, entradaRec(conta, "2026-03", &fim, 5))
	if err != nil {
		t.Fatalf("criar: %v", err)
	}
	// Apaga o que a criação gerou, para a corrida ter trabalho a fazer.
	if _, err := amb.super.Exec(ctx, `delete from app.transactions where recurrence_id = $1`, rec.ID); err != nil {
		t.Fatalf("limpar: %v", err)
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	total := 0
	var erros []error
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			n, err := svc.GerarOcorrencias(ctx, userA, rec.ID)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				erros = append(erros, err)
				return
			}
			total += n
		}()
	}
	wg.Wait()

	if len(erros) > 0 {
		t.Fatalf("gerações simultâneas com erro: %v", erros[0])
	}
	if total != 3 {
		t.Fatalf("linhas criadas somando as 10 gerações = %d, quer 3", total)
	}
	if n := contarOcorrencias(t, ctx, amb, rec.ID, ""); n != 3 {
		t.Fatalf("linhas no banco = %d, quer 3", n)
	}
}

// 5.5: duas confirmações simultâneas da mesma competência: uma posted, e as
// duas devolvem a mesma transação.
func TestConfirmacaoConcorrenteDevolveAMesmaTransacao(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.recorrencias(hojeRec)
	conta := parseUUID(t, criarConta(t, ctx, amb, "Conta"))

	fim := "2026-04"
	rec, err := svc.CriarRecorrencia(ctx, userA, entradaRec(conta, "2026-03", &fim, 5))
	if err != nil {
		t.Fatalf("criar: %v", err)
	}

	var wg sync.WaitGroup
	ids := make([]uuid.UUID, 2)
	erros := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			tx, err := svc.ConfirmarOcorrencia(ctx, userA, rec.ID, "2026-03")
			if err != nil {
				erros[i] = err
				return
			}
			ids[i] = tx.ID
		}(i)
	}
	wg.Wait()

	for _, err := range erros {
		if err != nil {
			t.Fatalf("confirmação simultânea com erro: %v", err)
		}
	}
	if ids[0] != ids[1] {
		t.Fatalf("duas confirmações devolveram transações diferentes: %s e %s", ids[0], ids[1])
	}
	if s := statusDaCompetencia(t, ctx, amb, rec.ID, "2026-03"); s != "posted" {
		t.Fatalf("status = %q, quer posted", s)
	}
}

// 5.6: gerar de novo não cria duplicata e não mexe na ocorrência posted.
func TestGeracaoRepetidaNaoDuplicaNemAlteraPosted(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.recorrencias(hojeRec)
	conta := parseUUID(t, criarConta(t, ctx, amb, "Conta"))

	fim := "2026-04"
	rec, err := svc.CriarRecorrencia(ctx, userA, entradaRec(conta, "2026-03", &fim, 5))
	if err != nil {
		t.Fatalf("criar: %v", err)
	}
	if _, err := svc.ConfirmarOcorrencia(ctx, userA, rec.ID, "2026-03"); err != nil {
		t.Fatalf("confirmar: %v", err)
	}

	n, err := svc.GerarOcorrencias(ctx, userA, rec.ID)
	if err != nil {
		t.Fatalf("gerar de novo: %v", err)
	}
	if n != 0 {
		t.Fatalf("gerou %d linhas de novo, quer 0", n)
	}
	if total := contarOcorrencias(t, ctx, amb, rec.ID, ""); total != 2 {
		t.Fatalf("linhas = %d, quer 2", total)
	}
	if s := statusDaCompetencia(t, ctx, amb, rec.ID, "2026-03"); s != "posted" {
		t.Fatalf("posted virou %q", s)
	}
}

// 5.7: ocorrência excluída não volta quando a geração roda de novo.
func TestOcorrenciaExcluidaNaoRessuscita(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.recorrencias(hojeRec)
	conta := parseUUID(t, criarConta(t, ctx, amb, "Conta"))

	fim := "2026-04"
	rec, err := svc.CriarRecorrencia(ctx, userA, entradaRec(conta, "2026-03", &fim, 5))
	if err != nil {
		t.Fatalf("criar: %v", err)
	}
	if _, err := amb.super.Exec(ctx, `
		update app.transactions set deleted_at = now()
		 where recurrence_id = $1 and competencia = '2026-04'`, rec.ID); err != nil {
		t.Fatalf("excluir ocorrência: %v", err)
	}

	n, err := svc.GerarOcorrencias(ctx, userA, rec.ID)
	if err != nil {
		t.Fatalf("gerar: %v", err)
	}
	if n != 0 {
		t.Fatalf("gerou %d, quer 0: a excluída ressuscitou", n)
	}
	if vivas := contarOcorrencias(t, ctx, amb, rec.ID, ""); vivas != 1 {
		t.Fatalf("linhas vivas = %d, quer 1", vivas)
	}
}

// 5.8: editar a regra não altera a ocorrência posted; a planned muda.
func TestEditarRegraNaoAlteraPosted(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.recorrencias(hojeRec)
	conta := parseUUID(t, criarConta(t, ctx, amb, "Conta"))

	fim := "2026-04"
	rec, err := svc.CriarRecorrencia(ctx, userA, entradaRec(conta, "2026-03", &fim, 5))
	if err != nil {
		t.Fatalf("criar: %v", err)
	}
	if _, err := svc.ConfirmarOcorrencia(ctx, userA, rec.ID, "2026-03"); err != nil {
		t.Fatalf("confirmar: %v", err)
	}

	novo := int64(12000)
	if _, err := svc.EditarRecorrencia(ctx, userA, rec.ID, app.RecorrenciaEdicao{Valor: &novo}); err != nil {
		t.Fatalf("editar: %v", err)
	}

	var posted, planned int64
	if err := amb.super.QueryRow(ctx, `select amount from app.transactions where recurrence_id=$1 and competencia='2026-03'`, rec.ID).Scan(&posted); err != nil {
		t.Fatal(err)
	}
	if err := amb.super.QueryRow(ctx, `select amount from app.transactions where recurrence_id=$1 and competencia='2026-04'`, rec.ID).Scan(&planned); err != nil {
		t.Fatal(err)
	}
	if posted != 9900 {
		t.Fatalf("posted mudou para %d, quer 9900", posted)
	}
	if planned != 12000 {
		t.Fatalf("planned = %d, quer 12000", planned)
	}
}

// 5.9: excluir some da listagem; as planned futuras somem; a posted fica.
func TestExcluirRecorrenciaTiraPlannedFicaPosted(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.recorrencias(hojeRec)
	conta := parseUUID(t, criarConta(t, ctx, amb, "Conta"))

	fim := "2026-06"
	rec, err := svc.CriarRecorrencia(ctx, userA, entradaRec(conta, "2026-03", &fim, 5))
	if err != nil {
		t.Fatalf("criar: %v", err)
	}
	if _, err := svc.ConfirmarOcorrencia(ctx, userA, rec.ID, "2026-03"); err != nil {
		t.Fatalf("confirmar: %v", err)
	}

	if err := svc.ExcluirRecorrencia(ctx, userA, rec.ID); err != nil {
		t.Fatalf("excluir: %v", err)
	}
	if _, err := svc.ObterRecorrencia(ctx, userA, rec.ID); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("recorrência excluída ainda aparece: %v", err)
	}
	lista, _, err := svc.ListarRecorrencias(ctx, userA, app.Pagina{})
	if err != nil {
		t.Fatalf("listar: %v", err)
	}
	for _, l := range lista {
		if l.ID == rec.ID {
			t.Fatalf("excluída apareceu na listagem")
		}
	}
	if n := contarOcorrencias(t, ctx, amb, rec.ID, "planned"); n != 0 {
		t.Fatalf("planned vivas após excluir = %d, quer 0", n)
	}
	if n := contarOcorrencias(t, ctx, amb, rec.ID, "posted"); n != 1 {
		t.Fatalf("posted após excluir = %d, quer 1", n)
	}
}

// 5.10: dia 31 em fevereiro cai no último dia do mês (28 em 2027, 29 em 2028).
func TestDiaTrintaEUmEmFevereiro(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	conta := parseUUID(t, criarConta(t, ctx, amb, "Conta"))

	casos := []struct {
		hoje time.Time
		comp string
		quer string
	}{
		{time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC), "2027-02", "2027-02-28"},
		{time.Date(2028, 1, 15, 0, 0, 0, 0, time.UTC), "2028-02", "2028-02-29"},
	}
	for _, c := range casos {
		svc := amb.recorrencias(c.hoje)
		fim := c.comp
		rec, err := svc.CriarRecorrencia(ctx, userA, entradaRec(conta, c.comp, &fim, 31))
		if err != nil {
			t.Fatalf("criar %s: %v", c.comp, err)
		}
		var data string
		if err := amb.super.QueryRow(ctx, `select occurred_on::text from app.transactions where recurrence_id=$1`, rec.ID).Scan(&data); err != nil {
			t.Fatalf("ler data: %v", err)
		}
		if data != c.quer {
			t.Fatalf("competência %s: data = %s, quer %s", c.comp, data, c.quer)
		}
	}
}

// 5.11: usuário B não lê, edita, confirma nem exclui a recorrência de A.
func TestRecorrenciaDeOutroUsuarioNaoEhAcessivel(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.recorrencias(hojeRec)
	conta := parseUUID(t, criarConta(t, ctx, amb, "Conta"))

	fim := "2026-04"
	rec, err := svc.CriarRecorrencia(ctx, userA, entradaRec(conta, "2026-03", &fim, 5))
	if err != nil {
		t.Fatalf("criar: %v", err)
	}

	if _, err := svc.ObterRecorrencia(ctx, usuarioBRec, rec.ID); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("B leu: %v", err)
	}
	novo := int64(1)
	if _, err := svc.EditarRecorrencia(ctx, usuarioBRec, rec.ID, app.RecorrenciaEdicao{Valor: &novo}); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("B editou: %v", err)
	}
	if _, err := svc.ConfirmarOcorrencia(ctx, usuarioBRec, rec.ID, "2026-03"); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("B confirmou: %v", err)
	}
	if err := svc.ExcluirRecorrencia(ctx, usuarioBRec, rec.ID); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("B excluiu: %v", err)
	}
	if _, err := svc.GerarOcorrencias(ctx, usuarioBRec, rec.ID); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("B gerou para a série de A: %v", err)
	}

	lista, _, err := svc.ListarRecorrencias(ctx, usuarioBRec, app.Pagina{})
	if err != nil {
		t.Fatalf("listar como B: %v", err)
	}
	if len(lista) != 0 {
		t.Fatalf("B viu %d recorrências, quer 0", len(lista))
	}
	// A continua intacta.
	if n := contarOcorrencias(t, ctx, amb, rec.ID, ""); n != 2 {
		t.Fatalf("ocorrências de A mudaram: %d", n)
	}
}

// 5.12: conta/categoria de outro usuário e id inexistente dão a MESMA mensagem.
func TestReferenciaDeOutroUsuarioEInexistenteMesmaMensagem(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.recorrencias(hojeRec)
	contaB, err := amb.servico().CriarConta(ctx, usuarioBRec, app.ContaEntrada{Nome: "Conta de B", Tipo: "checking"})
	if err != nil {
		t.Fatalf("conta de B: %v", err)
	}

	outro := contaB.ID
	inexistente := uuid.New()
	fim := "2026-04"
	errOutro := errOf(svc.CriarRecorrencia(ctx, userA, entradaRec(outro, "2026-03", &fim, 5)))
	errNada := errOf(svc.CriarRecorrencia(ctx, userA, entradaRec(inexistente, "2026-03", &fim, 5)))

	if errOutro == nil || errNada == nil {
		t.Fatalf("referência inválida foi aceita: outro=%v inexistente=%v", errOutro, errNada)
	}
	if errOutro.Error() != errNada.Error() {
		t.Fatalf("mensagens diferentes (oráculo de existência): %q x %q", errOutro, errNada)
	}
	var ref *app.ErroDeReferencia
	if !errors.As(errOutro, &ref) || ref.Campo != "accountId" {
		t.Fatalf("campo = %+v, quer accountId", ref)
	}
	if !errors.Is(errOutro, app.ErrCampoInvalido) {
		t.Fatalf("erro não é campo_invalido: %v", errOutro)
	}

	// Categoria de outro usuário: mesma regra.
	catB, err := amb.categorias().CriarCategoria(ctx, usuarioBRec, app.CategoriaEntrada{Nome: "Cat B", Tipo: "expense", Natureza: "variable"})
	if err != nil {
		t.Fatalf("categoria de B: %v", err)
	}
	conta := parseUUID(t, criarConta(t, ctx, amb, "Conta"))
	catOutro := catB.ID
	e := entradaRec(conta, "2026-03", &fim, 5)
	e.CategoriaID = &catOutro
	if _, err := svc.CriarRecorrencia(ctx, userA, e); !errors.Is(err, app.ErrCampoInvalido) {
		t.Fatalf("categoria de outro usuário: erro = %v", err)
	}
}

// errOf descarta o valor e devolve só o erro (ajuda nas comparações acima).
func errOf[T any](_ T, err error) error { return err }

// 5.13: cinco recorrências criadas no mesmo instante, paginadas de dois em dois:
// três páginas, sem repetir nem perder.
func TestPaginacaoDeRecorrenciasNoMesmoInstante(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.recorrencias(hojeRec)
	conta := parseUUID(t, criarConta(t, ctx, amb, "Conta"))

	instante := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	criadas := map[uuid.UUID]bool{}
	for i := 0; i < 5; i++ {
		var id uuid.UUID
		if err := amb.super.QueryRow(ctx, `
			insert into app.recurrences (user_id, account_id, kind, amount, day_of_month, start_comp, created_at, updated_at)
			values ($1, $2, 'expense', 100, 5, '2026-03', $3, $3) returning id`,
			userA, conta, instante).Scan(&id); err != nil {
			t.Fatalf("inserir: %v", err)
		}
		criadas[id] = true
	}

	vistas := map[uuid.UUID]int{}
	cursor := ""
	paginas := 0
	for {
		lista, prox, err := svc.ListarRecorrencias(ctx, userA, app.Pagina{Cursor: cursor, Limite: 2})
		if err != nil {
			t.Fatalf("página %d: %v", paginas+1, err)
		}
		paginas++
		for _, r := range lista {
			vistas[r.ID]++
		}
		if prox == nil || !prox.TemMais {
			break
		}
		cursor = prox.Cursor
		if paginas > 10 {
			t.Fatalf("paginação não termina")
		}
	}
	if paginas != 3 {
		t.Fatalf("páginas = %d, quer 3", paginas)
	}
	if len(vistas) != 5 {
		t.Fatalf("recebeu %d recorrências distintas, quer 5", len(vistas))
	}
	for id, n := range vistas {
		if n != 1 {
			t.Fatalf("recorrência %s apareceu %d vezes", id, n)
		}
		if !criadas[id] {
			t.Fatalf("recorrência inesperada %s", id)
		}
	}
}

// Cursor adulterado é recusado.
func TestCursorDeRecorrenciaInvalido(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.recorrencias(hojeRec)

	if _, _, err := svc.ListarRecorrencias(ctx, userA, app.Pagina{Cursor: "não-é-base64!!"}); !errors.Is(err, app.ErrCursorInvalido) {
		t.Fatalf("cursor inválido: erro = %v", err)
	}
}

// 5.14: a migration 00010 falha de forma clara quando já há duplicata.
func TestMigracao00010FalhaComMensagemClara(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.recorrencias(hojeRec)
	conta := parseUUID(t, criarConta(t, ctx, amb, "Conta"))

	fim := "2026-04"
	rec, err := svc.CriarRecorrencia(ctx, userA, entradaRec(conta, "2026-03", &fim, 5))
	if err != nil {
		t.Fatalf("criar: %v", err)
	}
	// Simula o banco anterior ao índice: remove o índice e duplica uma ocorrência.
	if _, err := amb.super.Exec(ctx, `drop index if exists app.transactions_recorrencia_competencia_uq`); err != nil {
		t.Fatalf("remover índice: %v", err)
	}
	if _, err := amb.super.Exec(ctx, `
		insert into app.transactions (user_id, account_id, kind, status, amount, occurred_on, competencia, recurrence_id)
		select user_id, account_id, kind, status, amount, occurred_on, competencia, recurrence_id
		  from app.transactions where recurrence_id = $1 and competencia = '2026-03'`, rec.ID); err != nil {
		t.Fatalf("duplicar: %v", err)
	}

	sql, err := os.ReadFile("../store/migrations/00010_recorrencias_idempotencia.sql")
	if err != nil {
		t.Fatalf("ler migration: %v", err)
	}
	_, err = amb.super.Exec(ctx, string(sql))
	if err == nil {
		t.Fatalf("migration 00010 passou com duplicata")
	}
	if !strings.Contains(err.Error(), "B07: nao e possivel criar o indice unico") {
		t.Fatalf("mensagem não é clara: %v", err)
	}
	if !strings.Contains(err.Error(), "competencia=2026-03") {
		t.Fatalf("mensagem não nomeia a competência duplicada: %v", err)
	}
}
