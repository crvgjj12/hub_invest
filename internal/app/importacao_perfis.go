package app

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

// PerfilImportacao e o mapeamento de colunas de CSV salvo pelo usuario (HX12).
type PerfilImportacao struct {
	ID          uuid.UUID
	Nome        string
	Delimitador string
	Codificacao string
	DataFormato *string
	DecimalSep  string
	DataNome    *string
	DescNome    *string
	AmountNome  *string
	DebitNome   *string
	CreditNome  *string
	KindNome    *string
	FitidNome   *string
	SkipRows    int
	CriadoEm    time.Time
}

// PerfilEntrada sao os campos aceitos na criacao.
type PerfilEntrada struct {
	Nome        string
	Delimitador string
	Codificacao string
	DataFormato *string
	DecimalSep  string
	DataNome    *string
	DescNome    *string
	AmountNome  *string
	DebitNome   *string
	CreditNome  *string
	KindNome    *string
	FitidNome   *string
	SkipRows    int
}

// PerfilEdicao sao os campos aceitos na edicao. Nil significa "nao mexer".
type PerfilEdicao struct {
	Nome        *string
	Delimitador *string
	Codificacao *string
	DataFormato *string
	DecimalSep  *string
	DataNome    *string
	DescNome    *string
	AmountNome  *string
	DebitNome   *string
	CreditNome  *string
	KindNome    *string
	FitidNome   *string
	SkipRows    *int
}

// ImportacaoService implementa os perfis de importacao (HX12-03).
type ImportacaoService struct {
	pool *pgxpool.Pool
}

// NovoImportacaoService cria o servico com o pool do banco.
func NovoImportacaoService(pool *pgxpool.Pool) *ImportacaoService {
	return &ImportacaoService{pool: pool}
}

// Listar devolve os perfis do usuario, por nome.
func (s *ImportacaoService) Listar(ctx context.Context, userID string) ([]PerfilImportacao, error) {
	var saida []PerfilImportacao
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		linhas, err := sqldb.New(tx).ListImportProfiles(ctx)
		if err != nil {
			return err
		}
		saida = make([]PerfilImportacao, 0, len(linhas))
		for _, l := range linhas {
			saida = append(saida, perfilDeLista(l))
		}
		return nil
	})
	return saida, err
}

// Criar grava o perfil. Nome vazio, delimitador desconhecido ou coluna
// duplicada (amount + debito/credito) e 400 antes de tocar o banco.
func (s *ImportacaoService) Criar(ctx context.Context, userID string, in PerfilEntrada) (*PerfilImportacao, error) {
	if err := validarPerfilEntrada(in); err != nil {
		return nil, err
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("%w: user_id", ErrCampoInvalido)
	}

	var saida *PerfilImportacao
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		l, err := sqldb.New(tx).CreateImportProfile(ctx, sqldb.CreateImportProfileParams{
			UserID:     uid,
			Name:       in.Nome,
			Delimiter:  in.Delimitador,
			Encoding:   in.Codificacao,
			DateFormat: textoPtr(in.DataFormato),
			DecimalSep: in.DecimalSep,
			DateNome:   textoPtr(in.DataNome),
			DescNome:   textoPtr(in.DescNome),
			AmountNome: textoPtr(in.AmountNome),
			DebitNome:  textoPtr(in.DebitNome),
			CreditNome: textoPtr(in.CreditNome),
			KindNome:   textoPtr(in.KindNome),
			FitidNome:  textoPtr(in.FitidNome),
			SkipRows:   int32(in.SkipRows),
		})
		if err != nil {
			return classificarErroBanco(err, nil)
		}
		p := perfilDeCriacao(l)
		saida = &p
		return nil
	})
	return saida, err
}

// Editar altera os campos enviados; nil preserva.
func (s *ImportacaoService) Editar(ctx context.Context, userID string, id uuid.UUID, in PerfilEdicao) (*PerfilImportacao, error) {
	if in.Nome == nil && in.Delimitador == nil && in.Codificacao == nil && in.DataFormato == nil &&
		in.DecimalSep == nil && in.DataNome == nil && in.DescNome == nil && in.AmountNome == nil &&
		in.DebitNome == nil && in.CreditNome == nil && in.KindNome == nil && in.FitidNome == nil &&
		in.SkipRows == nil {
		return nil, fmt.Errorf("%w: informe ao menos um campo", ErrCampoInvalido)
	}
	params := sqldb.UpdateImportProfileParams{ID: id}
	if in.Nome != nil {
		nome := strings.TrimSpace(*in.Nome)
		if err := validarNomePerfil(nome); err != nil {
			return nil, err
		}
		params.Name = pgtype.Text{String: nome, Valid: true}
	}
	if in.Delimitador != nil {
		if err := validarDelimitador(*in.Delimitador); err != nil {
			return nil, err
		}
		params.Delimiter = pgtype.Text{String: *in.Delimitador, Valid: true}
	}
	if in.Codificacao != nil {
		if err := validarCodificacao(*in.Codificacao); err != nil {
			return nil, err
		}
		params.Encoding = pgtype.Text{String: *in.Codificacao, Valid: true}
	}
	if in.DecimalSep != nil {
		if err := validarDecimalSep(*in.DecimalSep); err != nil {
			return nil, err
		}
		params.DecimalSep = pgtype.Text{String: *in.DecimalSep, Valid: true}
	}
	if in.DataFormato != nil {
		params.DateFormat = textoPtr(in.DataFormato)
	}
	if in.DataNome != nil {
		params.DateNome = textoPtr(in.DataNome)
	}
	if in.DescNome != nil {
		params.DescNome = textoPtr(in.DescNome)
	}
	if in.AmountNome != nil {
		params.AmountNome = textoPtr(in.AmountNome)
	}
	if in.DebitNome != nil {
		params.DebitNome = textoPtr(in.DebitNome)
	}
	if in.CreditNome != nil {
		params.CreditNome = textoPtr(in.CreditNome)
	}
	if in.KindNome != nil {
		params.KindNome = textoPtr(in.KindNome)
	}
	if in.FitidNome != nil {
		params.FitidNome = textoPtr(in.FitidNome)
	}
	if in.SkipRows != nil {
		if *in.SkipRows < 0 || *in.SkipRows > 63 {
			return nil, fmt.Errorf("%w: skipRows entre 0 e 63", ErrCampoInvalido)
		}
		params.SkipRows = pgtype.Int4{Int32: int32(*in.SkipRows), Valid: true}
	}
	if err := validarColunas(params.AmountNome.Valid, params.DebitNome.Valid, params.CreditNome.Valid); err != nil {
		return nil, err
	}

	var saida *PerfilImportacao
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		l, err := sqldb.New(tx).UpdateImportProfile(ctx, params)
		if err != nil {
			if err == pgx.ErrNoRows {
				return ErrNaoEncontrado
			}
			return classificarErroBanco(err, nil)
		}
		p := perfilDeAtualizacao(l)
		saida = &p
		return nil
	})
	return saida, err
}

// Apagar faz o soft delete do perfil.
func (s *ImportacaoService) Apagar(ctx context.Context, userID string, id uuid.UUID) error {
	return store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		n, err := sqldb.New(tx).SoftDeleteImportProfile(ctx, id)
		if err != nil {
			return classificarErroBanco(err, nil)
		}
		if n == 0 {
			return ErrNaoEncontrado
		}
		return nil
	})
}

func validarPerfilEntrada(in PerfilEntrada) error {
	if err := validarNomePerfil(strings.TrimSpace(in.Nome)); err != nil {
		return err
	}
	if err := validarDelimitador(in.Delimitador); err != nil {
		return err
	}
	if err := validarCodificacao(in.Codificacao); err != nil {
		return err
	}
	if err := validarDecimalSep(in.DecimalSep); err != nil {
		return err
	}
	if in.SkipRows < 0 || in.SkipRows > 63 {
		return fmt.Errorf("%w: skipRows entre 0 e 63", ErrCampoInvalido)
	}
	return validarColunas(in.AmountNome != nil, in.DebitNome != nil, in.CreditNome != nil)
}

func validarNomePerfil(nome string) error {
	if n := utf8.RuneCountInString(nome); n < 1 || n > 80 {
		return fmt.Errorf("%w: nome entre 1 e 80 caracteres", ErrCampoInvalido)
	}
	return nil
}

func validarDelimitador(d string) error {
	switch d {
	case ",", ";", "\t":
		return nil
	}
	return fmt.Errorf("%w: delimitador precisa ser , ; ou tab", ErrCampoInvalido)
}

func validarCodificacao(e string) error {
	switch e {
	case "utf-8", "iso-8859-1":
		return nil
	}
	return fmt.Errorf("%w: codificacao precisa ser utf-8 ou iso-8859-1", ErrCampoInvalido)
}

func validarDecimalSep(d string) error {
	switch d {
	case ".", ",":
		return nil
	}
	return fmt.Errorf("%w: decimalSep precisa ser . ou ,", ErrCampoInvalido)
}

// validarColunas espelha o parser: ou uma coluna de valor, ou o par debito e
// credito; nunca os dois jeitos misturados.
func validarColunas(amount, debit, credit bool) error {
	if amount && (debit || credit) {
		return fmt.Errorf("%w: use amount ou debito/credito, nao os dois", ErrCampoInvalido)
	}
	if debit != credit {
		return fmt.Errorf("%w: debito e credito precisam vir juntos", ErrCampoInvalido)
	}
	return nil
}

// textoPtr converte o ponteiro opcional para o tipo anulavel do banco.
func textoPtr(v *string) pgtype.Text {
	if v == nil || strings.TrimSpace(*v) == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: strings.TrimSpace(*v), Valid: true}
}

func textoOpcional(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	s := t.String
	return &s
}

func perfilDeLista(l sqldb.ListImportProfilesRow) PerfilImportacao {
	return PerfilImportacao{
		ID: l.ID, Nome: l.Name, Delimitador: l.Delimiter, Codificacao: l.Encoding,
		DataFormato: textoOpcional(l.DateFormat), DecimalSep: l.DecimalSep,
		DataNome: textoOpcional(l.DateNome), DescNome: textoOpcional(l.DescNome),
		AmountNome: textoOpcional(l.AmountNome), DebitNome: textoOpcional(l.DebitNome),
		CreditNome: textoOpcional(l.CreditNome), KindNome: textoOpcional(l.KindNome),
		FitidNome: textoOpcional(l.FitidNome), SkipRows: int(l.SkipRows), CriadoEm: l.CreatedAt,
	}
}

func perfilDeCriacao(l sqldb.CreateImportProfileRow) PerfilImportacao {
	return PerfilImportacao{
		ID: l.ID, Nome: l.Name, Delimitador: l.Delimiter, Codificacao: l.Encoding,
		DataFormato: textoOpcional(l.DateFormat), DecimalSep: l.DecimalSep,
		DataNome: textoOpcional(l.DateNome), DescNome: textoOpcional(l.DescNome),
		AmountNome: textoOpcional(l.AmountNome), DebitNome: textoOpcional(l.DebitNome),
		CreditNome: textoOpcional(l.CreditNome), KindNome: textoOpcional(l.KindNome),
		FitidNome: textoOpcional(l.FitidNome), SkipRows: int(l.SkipRows), CriadoEm: l.CreatedAt,
	}
}

func perfilDeAtualizacao(l sqldb.UpdateImportProfileRow) PerfilImportacao {
	return PerfilImportacao{
		ID: l.ID, Nome: l.Name, Delimitador: l.Delimiter, Codificacao: l.Encoding,
		DataFormato: textoOpcional(l.DateFormat), DecimalSep: l.DecimalSep,
		DataNome: textoOpcional(l.DateNome), DescNome: textoOpcional(l.DescNome),
		AmountNome: textoOpcional(l.AmountNome), DebitNome: textoOpcional(l.DebitNome),
		CreditNome: textoOpcional(l.CreditNome), KindNome: textoOpcional(l.KindNome),
		FitidNome: textoOpcional(l.FitidNome), SkipRows: int(l.SkipRows), CriadoEm: l.CreatedAt,
	}
}
