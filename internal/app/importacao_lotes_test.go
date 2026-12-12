package app_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// Extrato OFX sintetico (R3): duas despesas e uma receita.
const ofxSintetico = `OFXHEADER:100
DATA:OFXSGML
VERSION:102
SECURITY:NONE
ENCODING:USASCII
CHARSET:NONE
COMPRESSION:NONE
OLDFILEUID:NONE
NEWFILEUID:NONE

<OFX>
<BANKMSGSRSV1>
<STMTTRNRS>
<TRNUID>1
<STMTRS>
<CURDEF>BRL
<BANKACCTFROM><BANKID>999<ACCTID>00000-0<ACCTTYPE>CHECKING</BANKACCTFROM>
<BANKTRANLIST>
<DTSTART>20260101
<DTEND>20260131
<STMTTRN>
<TRNTYPE>DEBIT
<DTPOSTED>20260105
<TRNAMT>-10.50
<FITID>lote001
<NAME>Padaria
</STMTTRN>
<STMTTRN>
<TRNTYPE>CREDIT
<DTPOSTED>20260105
<TRNAMT>2500.00
<FITID>lote002
<NAME>Salario
</STMTTRN>
<STMTTRN>
<TRNTYPE>DEBIT
<DTPOSTED>20260107
<TRNAMT>-123.45
<FITID>lote003
<NAME>Mercado
</STMTTRN>
</BANKTRANLIST>
</STMTRS>
</STMTTRNRS>
</BANKMSGSRSV1>
</OFX>
`

func (a *ambiente) lotes() *app.ImportacaoLotesService {
	return app.NovoImportacaoLotesService(a.app)
}

func data(t *testing.T, s string) time.Time {
	t.Helper()
	d, err := time.Parse("2006-01-02", s)
	if err != nil {
		t.Fatalf("data %q: %v", s, err)
	}
	return d
}

func contaDaA(t *testing.T, ctx context.Context, amb *ambiente) *app.Conta {
	t.Helper()
	conta, err := amb.servico().CriarConta(ctx, userA, app.ContaEntrada{Nome: "Corrente", Tipo: "checking"})
	if err != nil {
		t.Fatalf("conta: %v", err)
	}
	return conta
}

func entradaOFX(contaID uuid.UUID) app.EntradaPrevia {
	return app.EntradaPrevia{AlvoTipo: "account", AlvoID: contaID, Formato: "ofx", NomeArquivo: "extrato.ofx", Conteudo: ofxSintetico}
}

// TestPreviaConfirmarEDedupeOFX cobre os itens 1 e 2 da secao 8: mesma previa
// nao muda nada e o mesmo OFX importado 2x cria zero linhas na segunda vez.
func TestPreviaConfirmarEDedupeOFX(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	conta := contaDaA(t, ctx, amb)
	svc := amb.lotes()
	transacoes := app.NovoTransacoesService(amb.app)

	previa, err := svc.Previa(ctx, userA, entradaOFX(conta.ID))
	if err != nil {
		t.Fatalf("previa: %v", err)
	}
	if previa.Novas != 3 || previa.Duplicadas != 0 || len(previa.Linhas) != 3 {
		t.Fatalf("previa = %d novas, %d dup, %d linhas", previa.Novas, previa.Duplicadas, len(previa.Linhas))
	}
	if previa.Linhas[0].Valor != 1050 || previa.Linhas[1].Valor != 250000 {
		t.Fatalf("valores = %d, %d", previa.Linhas[0].Valor, previa.Linhas[1].Valor)
	}

	lote, err := svc.Confirmar(ctx, userA, confirmacaoDaPrevia(conta.ID, previa))
	if err != nil {
		t.Fatalf("confirmar: %v", err)
	}
	if lote.ContagemItens != 3 || lote.ContagemDuplicados != 0 {
		t.Fatalf("lote = %d/%d", lote.ContagemItens, lote.ContagemDuplicados)
	}
	antes := transacoesVisiveis(t, transacoes, userA)
	if len(antes) != 3 {
		t.Fatalf("transacoes = %d, quero 3", len(antes))
	}

	// Segunda previa: tudo duplicado; segunda confirmacao: zero linhas novas.
	previa2, err := svc.Previa(ctx, userA, entradaOFX(conta.ID))
	if err != nil {
		t.Fatalf("previa 2: %v", err)
	}
	if previa2.Novas != 0 || previa2.Duplicadas != 3 {
		t.Fatalf("previa 2 = %d novas, %d dup", previa2.Novas, previa2.Duplicadas)
	}
	lote2, err := svc.Confirmar(ctx, userA, confirmacaoDaPrevia(conta.ID, previa2))
	if err != nil {
		t.Fatalf("confirmar 2: %v", err)
	}
	if lote2.ContagemItens != 0 || lote2.ContagemDuplicados != 3 {
		t.Fatalf("lote 2 = %d/%d", lote2.ContagemItens, lote2.ContagemDuplicados)
	}
	if depois := transacoesVisiveis(t, transacoes, userA); len(depois) != 3 {
		t.Fatalf("transacoes depois = %d, quero 3 (nada novo)", len(depois))
	}
}

// TestUndoPreservaManualEDa409NaSegunda cobre o item 3 da secao 8.
func TestUndoPreservaManualEDa409NaSegunda(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	conta := contaDaA(t, ctx, amb)
	svc := amb.lotes()
	transacoes := app.NovoTransacoesService(amb.app)

	// Lancamento manual parecido: mesmo alvo, valor e data +1 dia.
	manual := "Compra manual"
	if _, err := transacoes.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 12345, Data: "2026-01-08", Status: "posted",
		Descricao: &manual, ContaID: &conta.ID, Competencia: "2026-01",
	}); err != nil {
		t.Fatalf("manual: %v", err)
	}

	previa, err := svc.Previa(ctx, userA, entradaOFX(conta.ID))
	if err != nil {
		t.Fatalf("previa: %v", err)
	}
	// A linha de 123.45 em 07/01 tem manual em 08/01 (dentro de +-2 dias).
	if !previa.Linhas[2].AvisoManual {
		t.Fatalf("aviso manual = false, quero true")
	}
	lote, err := svc.Confirmar(ctx, userA, confirmacaoDaPrevia(conta.ID, previa))
	if err != nil {
		t.Fatalf("confirmar: %v", err)
	}

	desfeito, err := svc.DesfazerLote(ctx, userA, lote.ID)
	if err != nil {
		t.Fatalf("undo: %v", err)
	}
	if desfeito.DesfeitoEm == nil {
		t.Fatalf("desfeito_em nulo")
	}
	restantes := transacoesVisiveis(t, transacoes, userA)
	if len(restantes) != 1 || restantes[0].Descricao == nil || *restantes[0].Descricao != manual {
		t.Fatalf("restantes = %+v, quero so o manual", restantes)
	}

	if _, err := svc.DesfazerLote(ctx, userA, lote.ID); !errors.Is(err, app.ErrConflito) {
		t.Fatalf("segundo undo = %v, quero ErrConflito", err)
	}
	// O lote desfeito nao esconde o item: a previa volta a ver as 3 linhas.
	previa3, err := svc.Previa(ctx, userA, entradaOFX(conta.ID))
	if err != nil {
		t.Fatalf("previa 3: %v", err)
	}
	if previa3.Novas != 3 {
		t.Fatalf("previa 3 = %d novas, quero 3", previa3.Novas)
	}
}

// TestCSVComPerfilSalvo cobre o item 2: importa sem remapear, com decimalSep.
func TestCSVComPerfilSalvo(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	conta := contaDaA(t, ctx, amb)
	svc := amb.lotes()
	perfis := app.NovoImportacaoService(amb.app)
	nome := app.PerfilEntrada{
		Nome: "Banco BR", Delimitador: ";", Codificacao: "utf-8", DecimalSep: ",",
		DataNome: texto("Data"), DescNome: texto("Descricao"),
		AmountNome: texto("Valor"), KindNome: texto("Tipo"), SkipRows: 1,
	}
	perfil, err := perfis.Criar(ctx, userA, nome)
	if err != nil {
		t.Fatalf("perfil: %v", err)
	}
	csvTexto := "Data;Descricao;Valor;Tipo\n05/01/2026;Mercado;1.234,56;D\n06/01/2026;Salario;5.500;C\n"
	previa, err := svc.Previa(ctx, userA, app.EntradaPrevia{
		AlvoTipo: "account", AlvoID: conta.ID,
		Formato: "csv", NomeArquivo: "banco.csv", Conteudo: csvTexto,
		PerfilID: &perfil.ID,
	})
	if err != nil {
		t.Fatalf("previa csv: %v", err)
	}
	if previa.Novas != 2 {
		t.Fatalf("novas = %d, quero 2", previa.Novas)
	}
	if previa.Linhas[0].Valor != 123456 || previa.Linhas[1].Valor != 550000 {
		t.Fatalf("valores = %d, %d", previa.Linhas[0].Valor, previa.Linhas[1].Valor)
	}
	lote, err := svc.Confirmar(ctx, userA, app.EntradaConfirmacao{
		AlvoTipo: "account", AlvoID: conta.ID,
		Formato: "csv", NomeArquivo: "banco.csv", PerfilID: &perfil.ID,
		Itens: itensDaPrevia(previa),
	})
	if err != nil {
		t.Fatalf("confirmar csv: %v", err)
	}
	if lote.ContagemItens != 2 {
		t.Fatalf("importados = %d, quero 2", lote.ContagemItens)
	}
}

// TestAlvoDeOutroUsuarioDa404 cobre a checklist de seguranca.
func TestAlvoDeOutroUsuarioDa404(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	conta := contaDaA(t, ctx, amb)
	svc := amb.lotes()
	_, err := svc.Previa(ctx, userBRegras, entradaOFX(conta.ID))
	if !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("previa como B = %v, quero ErrNaoEncontrado", err)
	}
}

// TestPreviaRecusaExtratoAcimaDe5MB trava o teto do contrato (413/400).
func TestPreviaRecusaExtratoAcimaDe5MB(t *testing.T) {
	svc := app.NovoImportacaoLotesService(nil)
	_, err := svc.Previa(context.Background(), userA, app.EntradaPrevia{
		AlvoTipo: "account", AlvoID: uuid.New(), Formato: "ofx", NomeArquivo: "x.ofx",
		Conteudo: strings.Repeat("a", app.LimiteExtratoBytes+1),
	})
	if !errors.Is(err, app.ErrCampoInvalido) {
		t.Fatalf("err = %v, quero ErrCampoInvalido", err)
	}
}

func confirmacaoDaPrevia(contaID uuid.UUID, previa *app.PreviaImportacao) app.EntradaConfirmacao {
	return app.EntradaConfirmacao{
		AlvoTipo: "account", AlvoID: contaID,
		Formato: previa.Formato, NomeArquivo: "extrato.ofx",
		Itens: itensDaPrevia(previa),
	}
}

func itensDaPrevia(previa *app.PreviaImportacao) []app.ItemConfirmacao {
	itens := make([]app.ItemConfirmacao, 0, len(previa.Linhas))
	for _, l := range previa.Linhas {
		itens = append(itens, app.ItemConfirmacao{
			Data: l.Data, Valor: l.Valor, Tipo: l.Tipo,
			Descricao: l.Descricao, Fitid: l.Fitid,
		})
	}
	return itens
}

func transacoesVisiveis(t *testing.T, svc *app.TransacoesService, userID string) []app.Transacao {
	t.Helper()
	lista, _, err := svc.ListarTransacoes(context.Background(), userID, app.Pagina{Limite: 50}, app.FiltrosTransacao{})
	if err != nil {
		t.Fatalf("listar transacoes: %v", err)
	}
	return lista
}
