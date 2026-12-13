package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/httpapi"
)

type privacidadeFalsa struct {
	dadosPorUsuario map[string]*app.ExportacaoDados
	erroExport      error
	erroDelete      error
	ultimoUser      string
	excluiu         bool
	confirmacao     string
}

func (p *privacidadeFalsa) ExportarDados(ctx context.Context, userID string) (*app.ExportacaoDados, error) {
	p.ultimoUser = userID
	if p.erroExport != nil {
		return nil, p.erroExport
	}
	if d, ok := p.dadosPorUsuario[userID]; ok {
		return d, nil
	}
	return &app.ExportacaoDados{
		Versao:       "2",
		ExportadoEm:  time.Now().UTC(),
		Contas:       []app.Conta{},
		Categorias:   []app.Categoria{},
		Transacoes:   []app.Transacao{},
		Cartoes:      []app.Cartao{},
		Recorrencias: []app.RecorrenciaExport{},
	}, nil
}

func (p *privacidadeFalsa) ExcluirConta(ctx context.Context, userID string, confirmacao string) error {
	p.ultimoUser = userID
	p.confirmacao = confirmacao
	if p.erroDelete != nil {
		return p.erroDelete
	}
	p.excluiu = true
	return nil
}

func servidorComPrivacidade(t *testing.T, svc httpapi.ServicoDePrivacidade, exigirReauth bool) (http.Handler, *ambienteAuthLog) {
	t.Helper()
	amb := novoAmbienteAuthLog(t)
	cfg := amb.cfg(t, true)
	if exigirReauth {
		cfg.RotasQueExigemReauth = []httpapi.Route{
			{Method: http.MethodDelete, Path: "/api/v1/privacy/account"},
		}
	}
	op := httpapi.Opcoes{
		Auth:         cfg,
		ReauthWindow: 5 * time.Minute,
	}
	srv := httpapi.New()
	if svc != nil {
		srv.WithPrivacidade(svc)
	}
	return httpapi.NewHandler(srv, op), amb
}

func fazerComKey(t *testing.T, h http.Handler, method, caminho, token, key, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	var r *http.Request
	if corpo == "" {
		r = httptest.NewRequest(method, "http://127.0.0.1:3333"+caminho, nil)
	} else {
		r = httptest.NewRequest(method, "http://127.0.0.1:3333"+caminho, strings.NewReader(corpo))
	}
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	if key != "" {
		r.Header.Set("Idempotency-Key", key)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func TestExportUserData_Sucesso(t *testing.T) {
	contaID := uuid.New()
	catID := uuid.New()
	cardID := uuid.New()
	txID := uuid.New()
	recID := uuid.New()
	centroID := uuid.New()
	orcamentoID := uuid.New()
	sazonalID := uuid.New()
	tagID := uuid.New()
	divisaoID := uuid.New()
	regraID := uuid.New()
	agora := time.Now().UTC().Truncate(time.Second)
	// Data de agendamento propositalmente diferente de PagoEm, para pegar troca.
	agendada := agora.Add(48 * time.Hour)
	// Criação propositalmente diferente de atualização, para pegar troca entre os campos.
	criadoOrc := agora.Add(-48 * time.Hour)
	criadoSaz := agora.Add(-72 * time.Hour)

	cor := "#123456"
	obs := "observacao do dono"
	nec := "essencial"

	svc := &privacidadeFalsa{
		dadosPorUsuario: map[string]*app.ExportacaoDados{
			subA: {
				Versao:      "2",
				ExportadoEm: agora,
				Contas: []app.Conta{
					{ID: contaID, Nome: "Corrente", Tipo: "checking", CriadaEm: agora, AtualizadaEm: agora, ExcluidaEm: &agora},
				},
				Categorias: []app.Categoria{
					{ID: catID, Nome: "Mercado", Tipo: "expense", Natureza: "essential", Cor: &cor, CriadaEm: agora, AtualizadaEm: agora, ExcluidaEm: &agora},
				},
				Transacoes: []app.Transacao{
					{ID: txID, ContaID: &contaID, CategoriaID: &catID, Tipo: "expense", Status: "confirmed", Valor: 4200, Data: agora, Competencia: "2026-12", CriadaEm: agora, AtualizadaEm: agora,
						Observacao: &obs, Necessidade: &nec, CentroID: &centroID, ExcluidaEm: &agora},
				},
				Cartoes: []app.Cartao{
					{ID: cardID, ContaPagamentoID: &contaID, Nome: "Visa", LimiteCredito: 500000, DiaFechamento: 5, DiaVencimento: 12, CriadoEm: agora, AtualizadoEm: agora, ExcluidoEm: &agora},
				},
				Recorrencias: []app.RecorrenciaExport{
					{ID: recID, ContaID: &contaID, Tipo: "expense", Valor: 10000, DiaDoMes: 10, CompetenciaInicio: "2026-01", Ativa: true, CriadaEm: agora, AtualizadaEm: agora, ExcluidaEm: &agora},
				},
				Orcamentos: []app.OrcamentoExport{
					{ID: orcamentoID, CategoriaID: catID, Competencia: "2026-12", Valor: 50000, Rollover: true, LimiarAvisado: 80, CriadoEm: criadoOrc, AtualizadoEm: agora, ExcluidoEm: &agora},
				},
				Sazonais: []app.SazonalExport{
					{ID: sazonalID, Nome: "IPVA", CategoriaID: catID, Valor: 100000, Inicio: "2026-01", Vencimento: "2026-01", CriadaEm: criadoSaz, AtualizadaEm: agora, ExcluidaEm: &agora},
				},
				EncargosTransacoes: []app.EncargosTransacao{
					{TransacaoID: txID, PagoEm: &agora, AgendadaPara: &agendada, MultaBp: 200, JurosMesBp: 100, EncargosAtraso: 300},
				},
				EncargosRecorrencias: []app.EncargosRecorrencia{
					{RecorrenciaID: recID, MultaBp: 150, JurosMesBp: 90},
				},
				Tags: []app.TagExport{
					{ID: tagID, Nome: "viagem", CriadaEm: agora},
				},
				EtiquetasTransacao: []app.EtiquetaTransacaoExport{
					{TransacaoID: txID, TagID: tagID, CriadaEm: agora},
				},
				DivisoesTransacao: []app.DivisaoTransacaoExport{
					{ID: divisaoID, TransacaoID: txID, CategoriaID: catID, Valor: 4200, CriadaEm: agora},
				},
				CentrosCusto: []app.CentroCustoExport{
					{ID: centroID, Nome: "Reforma", CriadoEm: agora, AtualizadoEm: agora, ExcluidoEm: &agora},
				},
				RegrasCategoria: []app.RegraCategoriaExport{
					{ID: regraID, PadraoNorm: "padaria do ze", CategoriaID: catID, CriadaEm: agora},
				},
				CorrecoesCategoria: []app.CorrecaoCategoriaExport{
					{PadraoNorm: "padaria do ze", ParaCategoriaID: catID, Contagem: 3, Dispensada: true, AtualizadaEm: agora},
				},
			},
			subB: {
				Versao:      "2",
				ExportadoEm: agora,
				Contas:      []app.Conta{{ID: uuid.New(), Nome: "Conta B", Tipo: "checking", CriadaEm: agora, AtualizadaEm: agora}},
			},
		},
	}

	h, amb := servidorComPrivacidade(t, svc, false)
	tokenA := amb.token(t, subA, "aal2", time.Now())

	rec := fazerComKey(t, h, http.MethodGet, "/api/v1/privacy/export", tokenA, "chave-export-12345678", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200: %s", rec.Code, rec.Body.String())
	}
	if svc.ultimoUser != subA {
		t.Fatalf("ultimoUser = %q, quer %q", svc.ultimoUser, subA)
	}

	var out httpapi.UserDataExport
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("json inválido: %v", err)
	}
	if out.Version != "2" {
		t.Errorf("version = %q, quer 1", out.Version)
	}
	if len(out.Accounts) != 1 || out.Accounts[0].Name != "Corrente" {
		t.Errorf("accounts inesperadas: %+v", out.Accounts)
	}
	if len(out.Categories) != 1 || out.Categories[0].Name != "Mercado" {
		t.Errorf("categories inesperadas: %+v", out.Categories)
	}
	if len(out.Transactions) != 1 || out.Transactions[0].Amount != 4200 {
		t.Errorf("transactions inesperadas: %+v", out.Transactions)
	}
	if len(out.Cards) != 1 || out.Cards[0].Name != "Visa" {
		t.Errorf("cards inesperados: %+v", out.Cards)
	}
	if len(out.Recurrences) != 1 || out.Recurrences[0].DayOfMonth != 10 {
		t.Errorf("recurrences inesperadas: %+v", out.Recurrences)
	}

	// Campos que a tela não mostra e que o export precisa devolver.
	if out.Transactions[0].Notes == nil || *out.Transactions[0].Notes != obs {
		t.Errorf("notes = %v, quer %q", out.Transactions[0].Notes, obs)
	}
	if out.Transactions[0].Necessity == nil || *out.Transactions[0].Necessity != httpapi.Essencial {
		t.Errorf("necessity = %v, quer essencial", out.Transactions[0].Necessity)
	}
	if out.Transactions[0].CostCenterId == nil || uuid.UUID(*out.Transactions[0].CostCenterId) != centroID {
		t.Errorf("costCenterId = %v, quer %s", out.Transactions[0].CostCenterId, centroID)
	}

	// Data do export e lixeira de todas as entidades, não só a transação.
	if !out.ExportedAt.Equal(agora) {
		t.Errorf("exportedAt = %v, quer %v", out.ExportedAt, agora)
	}
	if out.Accounts[0].DeletedAt == nil || !out.Accounts[0].DeletedAt.Equal(agora) {
		t.Errorf("account deletedAt = %v, quer %v", out.Accounts[0].DeletedAt, agora)
	}
	if out.Categories[0].DeletedAt == nil || !out.Categories[0].DeletedAt.Equal(agora) {
		t.Errorf("category deletedAt = %v, quer %v", out.Categories[0].DeletedAt, agora)
	}
	if out.Transactions[0].DeletedAt == nil || !out.Transactions[0].DeletedAt.Equal(agora) {
		t.Errorf("transaction deletedAt = %v, quer %v", out.Transactions[0].DeletedAt, agora)
	}
	if out.Cards[0].DeletedAt == nil || !out.Cards[0].DeletedAt.Equal(agora) {
		t.Errorf("card deletedAt = %v, quer %v", out.Cards[0].DeletedAt, agora)
	}
	if out.Recurrences[0].DeletedAt == nil || !out.Recurrences[0].DeletedAt.Equal(agora) {
		t.Errorf("recurrence deletedAt = %v, quer %v", out.Recurrences[0].DeletedAt, agora)
	}

	// Cobranças e coleções novas no JSON HTTP.
	if out.TransactionBilling == nil || len(*out.TransactionBilling) != 1 {
		t.Fatalf("transactionBilling inesperado: %+v", out.TransactionBilling)
	}
	cobranca := (*out.TransactionBilling)[0]
	if cobranca.LateFeeBp != 200 || cobranca.InterestMonthBp != 100 || cobranca.LateCharges != 300 {
		t.Errorf("encargos inesperados: %+v", cobranca)
	}
	if uuid.UUID(cobranca.TransactionId) != txID {
		t.Errorf("transactionId = %s, quer %s", cobranca.TransactionId, txID)
	}
	// paidOn e scheduledFor são datas distintas: trocar uma pela outra falha aqui.
	if cobranca.PaidOn == nil || diaDe(cobranca.PaidOn.Time) != diaDe(agora) {
		t.Errorf("paidOn = %v, quer dia de %v", cobranca.PaidOn, agora)
	}
	if cobranca.ScheduledFor == nil || diaDe(cobranca.ScheduledFor.Time) != diaDe(agendada) {
		t.Errorf("scheduledFor = %v, quer dia de %v", cobranca.ScheduledFor, agendada)
	}
	if out.RecurrenceCharges == nil || len(*out.RecurrenceCharges) != 1 {
		t.Fatalf("recurrenceCharges inesperado: %+v", out.RecurrenceCharges)
	}
	encargoRec := (*out.RecurrenceCharges)[0]
	if encargoRec.InterestMonthBp != 90 || encargoRec.LateFeeBp != 150 ||
		uuid.UUID(encargoRec.RecurrenceId) != recID {
		t.Errorf("recurrenceCharges inesperado: %+v", encargoRec)
	}
	if out.Budgets == nil || len(*out.Budgets) != 1 {
		t.Fatalf("budgets inesperados: %+v", out.Budgets)
	}
	orc := (*out.Budgets)[0]
	if uuid.UUID(orc.Id) != orcamentoID || uuid.UUID(orc.CategoryId) != catID ||
		orc.Competencia != "2026-12" || orc.Amount != 50000 || !orc.Rollover || orc.AlertedThreshold != 80 ||
		orc.DeletedAt == nil || !orc.DeletedAt.Equal(agora) {
		t.Errorf("budget inesperado: %+v", orc)
	}
	if !orc.CreatedAt.Equal(criadoOrc) {
		t.Errorf("budget createdAt = %v, quer %v", orc.CreatedAt, criadoOrc)
	}
	if !orc.UpdatedAt.Equal(agora) {
		t.Errorf("budget updatedAt = %v, quer %v", orc.UpdatedAt, agora)
	}
	if out.SeasonalExpenses == nil || len(*out.SeasonalExpenses) != 1 {
		t.Fatalf("seasonalExpenses inesperados: %+v", out.SeasonalExpenses)
	}
	saz := (*out.SeasonalExpenses)[0]
	if uuid.UUID(saz.Id) != sazonalID || saz.Name != "IPVA" || uuid.UUID(saz.CategoryId) != catID ||
		saz.Amount != 100000 || saz.Inicio != "2026-01" || saz.Vencimento != "2026-01" ||
		saz.DeletedAt == nil || !saz.DeletedAt.Equal(agora) {
		t.Errorf("seasonalExpense inesperado: %+v", saz)
	}
	if !saz.CreatedAt.Equal(criadoSaz) {
		t.Errorf("seasonalExpense createdAt = %v, quer %v", saz.CreatedAt, criadoSaz)
	}
	if !saz.UpdatedAt.Equal(agora) {
		t.Errorf("seasonalExpense updatedAt = %v, quer %v", saz.UpdatedAt, agora)
	}

	// Tags, divisoes, centros, regras e correcoes novas no JSON HTTP.
	if out.Tags == nil || len(*out.Tags) != 1 {
		t.Fatalf("tags inesperadas: %+v", out.Tags)
	}
	if tg := (*out.Tags)[0]; uuid.UUID(tg.Id) != tagID || tg.Name != "viagem" {
		t.Errorf("tag inesperada: %+v", tg)
	}
	if out.TransactionTags == nil || len(*out.TransactionTags) != 1 {
		t.Fatalf("transactionTags inesperadas: %+v", out.TransactionTags)
	}
	if tt := (*out.TransactionTags)[0]; uuid.UUID(tt.TransactionId) != txID || uuid.UUID(tt.TagId) != tagID {
		t.Errorf("transactionTag inesperada: %+v", tt)
	}
	if out.TransactionSplits == nil || len(*out.TransactionSplits) != 1 {
		t.Fatalf("transactionSplits inesperadas: %+v", out.TransactionSplits)
	}
	if d := (*out.TransactionSplits)[0]; uuid.UUID(d.Id) != divisaoID || d.Amount != 4200 ||
		uuid.UUID(d.TransactionId) != txID || uuid.UUID(d.CategoryId) != catID {
		t.Errorf("transactionSplit inesperada: %+v", d)
	}
	if out.CostCenters == nil || len(*out.CostCenters) != 1 {
		t.Fatalf("costCenters inesperados: %+v", out.CostCenters)
	}
	if cc := (*out.CostCenters)[0]; uuid.UUID(cc.Id) != centroID || cc.Name != "Reforma" ||
		cc.DeletedAt == nil || !cc.DeletedAt.Equal(agora) {
		t.Errorf("costCenter inesperado: %+v", cc)
	}
	if out.CategoryRules == nil || len(*out.CategoryRules) != 1 {
		t.Fatalf("categoryRules inesperadas: %+v", out.CategoryRules)
	}
	if rg := (*out.CategoryRules)[0]; uuid.UUID(rg.Id) != regraID || rg.PatternNorm != "padaria do ze" ||
		uuid.UUID(rg.CategoryId) != catID {
		t.Errorf("categoryRule inesperada: %+v", rg)
	}
	if out.CategoryCorrections == nil || len(*out.CategoryCorrections) != 1 {
		t.Fatalf("categoryCorrections inesperadas: %+v", out.CategoryCorrections)
	}
	if co := (*out.CategoryCorrections)[0]; co.PatternNorm != "padaria do ze" ||
		uuid.UUID(co.ToCategoryId) != catID || co.Count != 3 || !co.Dismissed {
		t.Errorf("categoryCorrection inesperada: %+v", co)
	}
}

// diaDe compara datas por dia de calendário: o contrato devolve data sem hora.
func diaDe(t time.Time) string { return t.Format("2006-01-02") }

func TestExportUserData_ErrosDeBorda(t *testing.T) {
	svc := &privacidadeFalsa{}
	h, amb := servidorComPrivacidade(t, svc, false)
	tokenA := amb.token(t, subA, "aal2", time.Now())

	recSemAuth := fazerComKey(t, h, http.MethodGet, "/api/v1/privacy/export", "", "chave-export-12345678", "")
	if recSemAuth.Code != http.StatusUnauthorized {
		t.Errorf("sem auth = %d, quer 401", recSemAuth.Code)
	}

	recSemKey := fazerComKey(t, h, http.MethodGet, "/api/v1/privacy/export", tokenA, "", "")
	if recSemKey.Code != http.StatusBadRequest {
		t.Errorf("sem Idempotency-Key = %d, quer 400", recSemKey.Code)
	}
}

func TestDeleteUserData_Sucesso(t *testing.T) {
	svc := &privacidadeFalsa{}
	h, amb := servidorComPrivacidade(t, svc, true)
	tokenA := amb.token(t, subA, "aal2", time.Now())

	rec := fazerComKey(t, h, http.MethodDelete, "/api/v1/privacy/account", tokenA, "chave-delete-12345678", `{"confirmation":"EXCLUIR TUDO"}`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, quer 204: %s", rec.Code, rec.Body.String())
	}
	if !svc.excluiu || svc.ultimoUser != subA || svc.confirmacao != "EXCLUIR TUDO" {
		t.Fatalf("chamada inesperada: excluiu=%v user=%q conf=%q", svc.excluiu, svc.ultimoUser, svc.confirmacao)
	}
}

func TestDeleteUserData_LoginNaoRemovido(t *testing.T) {
	svc := &privacidadeFalsa{erroDelete: fmt.Errorf("%w", app.ErrLoginNaoRemovido)}
	h, amb := servidorComPrivacidade(t, svc, true)
	tokenA := amb.token(t, subA, "aal2", time.Now())

	rec := fazerComKey(t, h, http.MethodDelete, "/api/v1/privacy/account", tokenA, "chave-delete-12345678", `{"confirmation":"EXCLUIR TUDO"}`)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, quer 502: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"code":"login_nao_removido"`) {
		t.Fatalf("código ausente: %s", rec.Body.String())
	}
}

func TestDeleteUserData_ConfirmacaoInvalida(t *testing.T) {
	svc := &privacidadeFalsa{}
	h, amb := servidorComPrivacidade(t, svc, true)
	tokenA := amb.token(t, subA, "aal2", time.Now())

	rec := fazerComKey(t, h, http.MethodDelete, "/api/v1/privacy/account", tokenA, "chave-delete-12345678", `{"confirmation":"apagar"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, quer 400: %s", rec.Code, rec.Body.String())
	}
	if svc.excluiu {
		t.Fatal("não deveria chamar ExcluirConta com confirmação inválida")
	}
}

func TestDeleteUserData_ReauthExpirada(t *testing.T) {
	svc := &privacidadeFalsa{}
	h, amb := servidorComPrivacidade(t, svc, true)
	tokenAntigo := amb.token(t, subA, "aal2", time.Now().Add(-10*time.Minute))

	rec := fazerComKey(t, h, http.MethodDelete, "/api/v1/privacy/account", tokenAntigo, "chave-delete-12345678", `{"confirmation":"EXCLUIR TUDO"}`)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, quer 401 (reauth): %s", rec.Code, rec.Body.String())
	}
	if svc.excluiu {
		t.Fatal("não deveria chamar ExcluirConta com reauth expirada")
	}
}

func TestDeleteUserData_SemServico501(t *testing.T) {
	h, amb := servidorComPrivacidade(t, nil, false)
	tokenA := amb.token(t, subA, "aal2", time.Now())

	rec := fazerComKey(t, h, http.MethodDelete, "/api/v1/privacy/account", tokenA, "chave-delete-12345678", `{"confirmation":"EXCLUIR TUDO"}`)
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d, quer 501: %s", rec.Code, rec.Body.String())
	}
}
