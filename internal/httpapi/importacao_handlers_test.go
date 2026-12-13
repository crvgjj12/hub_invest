package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/httpapi"
)

// perfisFalsa e o dublê do servico de perfis de importacao.
type perfisFalsa struct {
	perfis     []app.PerfilImportacao
	erro       error
	recebido   app.PerfilEntrada
	edicao     app.PerfilEdicao
	ultimoUser string
	apagou     bool
	ultimoID   uuid.UUID
}

func (p *perfisFalsa) Listar(ctx context.Context, userID string) ([]app.PerfilImportacao, error) {
	p.ultimoUser = userID
	return p.perfis, p.erro
}

func (p *perfisFalsa) Criar(ctx context.Context, userID string, in app.PerfilEntrada) (*app.PerfilImportacao, error) {
	p.ultimoUser, p.recebido = userID, in
	if p.erro != nil {
		return nil, p.erro
	}
	return &app.PerfilImportacao{
		ID: uuid.New(), Nome: in.Nome, Delimitador: in.Delimitador,
		Codificacao: in.Codificacao, DecimalSep: in.DecimalSep,
		DataNome: in.DataNome, AmountNome: in.AmountNome, CriadoEm: time.Now(),
	}, nil
}

func (p *perfisFalsa) Editar(ctx context.Context, userID string, id uuid.UUID, in app.PerfilEdicao) (*app.PerfilImportacao, error) {
	p.ultimoUser, p.edicao, p.ultimoID = userID, in, id
	if p.erro != nil {
		return nil, p.erro
	}
	return &app.PerfilImportacao{ID: id, Nome: "editado", Delimitador: ";", Codificacao: "utf-8", DecimalSep: ",", CriadoEm: time.Now()}, nil
}

func (p *perfisFalsa) Apagar(ctx context.Context, userID string, id uuid.UUID) error {
	p.ultimoUser, p.apagou, p.ultimoID = userID, true, id
	return p.erro
}

func servidorComPerfis(t *testing.T, perfis httpapi.ServicoDePerfisImportacao, autenticado bool) (http.Handler, string) {
	t.Helper()
	amb := novoAmbienteAuthLog(t)
	var token string
	if autenticado {
		token = amb.token(t, subA, "aal2", time.Now())
	}
	srv := httpapi.NewComServicos(&contaFalsa{}, &categoriaFalsa{}).ComPerfisImportacao(perfis)
	return httpapi.NewHandler(srv, httpapi.Opcoes{Auth: amb.cfg(t, true)}), token
}

func TestImportProfilesSemTokenDa401(t *testing.T) {
	h, _ := servidorComPerfis(t, &perfisFalsa{}, false)
	rec := fazer(t, h, http.MethodGet, "/api/v1/imports/profiles", "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, quer 401", rec.Code)
	}
}

func TestListImportProfiles(t *testing.T) {
	data := "Data"
	svc := &perfisFalsa{perfis: []app.PerfilImportacao{{
		ID: uuid.New(), Nome: "Banco BR", Delimitador: ";", Codificacao: "utf-8",
		DecimalSep: ",", DataNome: &data, SkipRows: 1,
	}}}
	h, token := servidorComPerfis(t, svc, true)
	rec := fazer(t, h, http.MethodGet, "/api/v1/imports/profiles", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var lista httpapi.ImportProfileList
	if err := json.Unmarshal(rec.Body.Bytes(), &lista); err != nil {
		t.Fatalf("corpo: %v", err)
	}
	if len(lista.Itens) != 1 || lista.Itens[0].Name != "Banco BR" {
		t.Fatalf("lista = %+v", lista.Itens)
	}
	// O perfil so existe para CSV: o formato volta fixo no contrato.
	if lista.Itens[0].Format != httpapi.ImportFormatCsv {
		t.Fatalf("format = %q, quer csv", lista.Itens[0].Format)
	}
	if lista.Itens[0].DateColumn == nil || *lista.Itens[0].DateColumn != "Data" {
		t.Fatalf("dateColumn = %v", lista.Itens[0].DateColumn)
	}
}

func TestCreateImportProfile(t *testing.T) {
	svc := &perfisFalsa{}
	h, token := servidorComPerfis(t, svc, true)
	rec := fazer(t, h, http.MethodPost, "/api/v1/imports/profiles", token,
		`{"name":"Banco BR","format":"csv","delimiter":";","decimalSep":",","encoding":"utf-8","dateColumn":"Data","amountColumn":"Valor","skipRows":1}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if svc.recebido.Nome != "Banco BR" || svc.recebido.AmountNome == nil || *svc.recebido.AmountNome != "Valor" {
		t.Fatalf("entrada = %+v", svc.recebido)
	}
	if svc.recebido.Delimitador != ";" || svc.recebido.DecimalSep != "," {
		t.Fatalf("delimitador/decimal = %q/%q", svc.recebido.Delimitador, svc.recebido.DecimalSep)
	}
}

// Perfil e sempre CSV: formato ofx no corpo e erro do cliente.
func TestCreateImportProfileFormatoOfxDa400(t *testing.T) {
	h, token := servidorComPerfis(t, &perfisFalsa{}, true)
	rec := fazer(t, h, http.MethodPost, "/api/v1/imports/profiles", token,
		`{"name":"OFX","format":"ofx"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, quer 400: %s", rec.Code, rec.Body.String())
	}
}

func TestUpdateImportProfile(t *testing.T) {
	svc := &perfisFalsa{}
	h, token := servidorComPerfis(t, svc, true)
	id := uuid.New()
	rec := fazer(t, h, http.MethodPatch, "/api/v1/imports/profiles/"+id.String(), token,
		`{"name":"Renomeado","amountColumn":"Valor"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if svc.ultimoID != id || svc.edicao.Nome == nil || *svc.edicao.Nome != "Renomeado" {
		t.Fatalf("edicao = %+v", svc.edicao)
	}
}

func TestDeleteImportProfile(t *testing.T) {
	svc := &perfisFalsa{}
	h, token := servidorComPerfis(t, svc, true)
	rec := fazer(t, h, http.MethodDelete, "/api/v1/imports/profiles/"+uuid.New().String(), token, "")
	if rec.Code != http.StatusNoContent || !svc.apagou {
		t.Fatalf("status = %d, apagou = %v", rec.Code, svc.apagou)
	}
}

// Perfil de outro usuario nao existe para este: 404.
func TestImportProfileDeOutroUsuarioDa404(t *testing.T) {
	svc := &perfisFalsa{erro: app.ErrNaoEncontrado}
	h, token := servidorComPerfis(t, svc, true)
	rec := fazer(t, h, http.MethodPatch, "/api/v1/imports/profiles/"+uuid.New().String(), token,
		`{"name":"x"}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, quer 404: %s", rec.Code, rec.Body.String())
	}
}
