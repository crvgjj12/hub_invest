package httpapi

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// Handlers dos perfis de importacao de CSV (HX12-03).
//
// O perfil guarda o mapeamento de colunas (delimitador, codificacao, formato de
// data e nomes das colunas). O tipo do arquivo e sempre `csv`: o perfil so
// existe para CSV, o OFX tem parser proprio.

// ListImportProfiles lista os perfis do usuario.
func (s *Server) ListImportProfiles(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessao sem sujeito")
		return
	}
	if s.perfisImportacao == nil {
		notImplemented(w)
		return
	}

	perfis, err := s.perfisImportacao.Listar(r.Context(), userID)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	itens := make([]ImportProfile, 0, len(perfis))
	for _, p := range perfis {
		itens = append(itens, perfilParaContrato(p))
	}
	writeJSON(w, http.StatusOK, ImportProfileList{Itens: itens})
}

// CreateImportProfile cria um perfil de CSV.
func (s *Server) CreateImportProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessao sem sujeito")
		return
	}
	if s.perfisImportacao == nil {
		notImplemented(w)
		return
	}

	var corpo ImportProfileCreate
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo invalido: "+err.Error())
		return
	}
	if corpo.Format != Csv {
		WriteError(w, http.StatusBadRequest, "campo_invalido", "perfil de importacao so aceita formato csv")
		return
	}
	entrada := app.PerfilEntrada{
		Nome:        corpo.Name,
		Delimitador: textoOuPadrao(corpo.Delimiter, ";"),
		Codificacao: textoOuPadrao((*string)(corpo.Encoding), "utf-8"),
		DataFormato: nil, // o contrato nao expoe formato de data: o parser detecta
		DecimalSep:  textoOuPadrao((*string)(corpo.DecimalSep), ","),
		DataNome:    corpo.DateColumn,
		DescNome:    corpo.DescriptionColumn,
		AmountNome:  corpo.AmountColumn,
		KindNome:    corpo.KindColumn,
		FitidNome:   corpo.FitidColumn,
		SkipRows:    inteiroOuPadrao(corpo.SkipRows, 1),
	}
	criado, err := s.perfisImportacao.Criar(r.Context(), userID, entrada)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, perfilParaContrato(*criado))
}

// UpdateImportProfile aplica PATCH: campo ausente nao muda.
func (s *Server) UpdateImportProfile(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessao sem sujeito")
		return
	}
	if s.perfisImportacao == nil {
		notImplemented(w)
		return
	}
	perfilID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador nao e um UUID")
		return
	}

	var corpo ImportProfileUpdate
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo invalido: "+err.Error())
		return
	}
	edicao := app.PerfilEdicao{
		Nome:        corpo.Name,
		Delimitador: corpo.Delimiter,
		Codificacao: (*string)(corpo.Encoding),
		DecimalSep:  (*string)(corpo.DecimalSep),
		DescNome:    corpo.DescriptionColumn,
		AmountNome:  corpo.AmountColumn,
		KindNome:    corpo.KindColumn,
		FitidNome:   corpo.FitidColumn,
		SkipRows:    corpo.SkipRows,
	}
	// dateColumn e o nome da coluna de data; o formato nao existe no contrato.
	if corpo.DateColumn != nil {
		edicao.DataNome = corpo.DateColumn
	}
	atualizado, err := s.perfisImportacao.Editar(r.Context(), userID, perfilID, edicao)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusOK, perfilParaContrato(*atualizado))
}

// DeleteImportProfile apaga (soft delete) o perfil.
func (s *Server) DeleteImportProfile(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessao sem sujeito")
		return
	}
	if s.perfisImportacao == nil {
		notImplemented(w)
		return
	}
	perfilID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador nao e um UUID")
		return
	}
	if err := s.perfisImportacao.Apagar(r.Context(), userID, perfilID); err != nil {
		responderErroApp(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// perfilParaContrato converte a visao de aplicacao para o schema.
func perfilParaContrato(p app.PerfilImportacao) ImportProfile {
	formato := Csv
	delim := p.Delimitador
	cod := ImportProfileEncoding(p.Codificacao)
	dec := ImportProfileDecimalSep(p.DecimalSep)
	skip := p.SkipRows
	return ImportProfile{
		Id:                Uuid(p.ID),
		Name:              p.Nome,
		Format:            formato,
		Delimiter:         &delim,
		Encoding:          &cod,
		DecimalSep:        &dec,
		DateColumn:        p.DataNome,
		AmountColumn:      p.AmountNome,
		DescriptionColumn: p.DescNome,
		KindColumn:        p.KindNome,
		FitidColumn:       p.FitidNome,
		SkipRows:          &skip,
		CreatedAt:         p.CriadoEm,
	}
}

func textoOuPadrao(v *string, padrao string) string {
	if v == nil || *v == "" {
		return padrao
	}
	return *v
}

func inteiroOuPadrao(v *int, padrao int) int {
	if v == nil {
		return padrao
	}
	return *v
}
