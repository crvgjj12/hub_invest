package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crvgjj12/hub_invest/internal/auth"
	"github.com/crvgjj12/hub_invest/internal/store"
)

// ErrLoginNaoRemovido sinaliza que os dados já saíram, mas o login (auth.users)
// não pôde ser removido: o handler responde 502 e o cliente pode tentar de novo.
var ErrLoginNaoRemovido = errors.New("login não removido")

// ConfirmacaoExclusaoConta é o texto exato exigido para confirmar a exclusão LGPD.
const ConfirmacaoExclusaoConta = "EXCLUIR TUDO"

// Cartao representa um cartão de crédito para exportação LGPD.
type Cartao struct {
	ID               uuid.UUID
	ContaPagamentoID *uuid.UUID
	ParentCardID     *uuid.UUID
	Nome             string
	HolderName       *string
	Bandeira         *string
	LimiteCredito    int64
	// LimiteDisponivel é derivado (limite menos o usado); nil quando o chamador
	// não calculou, como na exportação LGPD.
	LimiteDisponivel *int64
	DiaFechamento    int
	DiaVencimento    int
	// ClosingAlertDays é sempre informado; 0 desliga o alerta (HX5).
	ClosingAlertDays *int
	CriadoEm         time.Time
	AtualizadoEm     time.Time
	ExcluidoEm       *time.Time
}

// RecorrenciaExport representa uma recorrência para exportação LGPD.
type RecorrenciaExport struct {
	ID                uuid.UUID
	ContaID           *uuid.UUID
	CartaoID          *uuid.UUID
	CategoriaID       *uuid.UUID
	Tipo              string
	Valor             int64
	Descricao         *string
	DiaDoMes          int
	CompetenciaInicio string
	CompetenciaFim    *string
	Ativa             bool
	CriadaEm          time.Time
	AtualizadaEm      time.Time
	ExcluidaEm        *time.Time
}

// OrcamentoExport representa um orçamento mensal para exportação LGPD.
type OrcamentoExport struct {
	ID            uuid.UUID
	CategoriaID   uuid.UUID
	Competencia   string
	Valor         int64
	Rollover      bool
	LimiarAvisado int
	CriadoEm      time.Time
	AtualizadoEm  time.Time
	ExcluidoEm    *time.Time
}

// SazonalExport representa uma despesa sazonal para exportação LGPD.
type SazonalExport struct {
	ID           uuid.UUID
	Nome         string
	CategoriaID  uuid.UUID
	Valor        int64
	Inicio       string
	Vencimento   string
	CriadaEm     time.Time
	AtualizadaEm time.Time
	ExcluidaEm   *time.Time
}

// EncargosTransacao é a linha de cobrança de uma transação (contas a pagar).
// Só entra no export quando algum valor difere do padrão.
type EncargosTransacao struct {
	TransacaoID    uuid.UUID
	PagoEm         *time.Time
	AgendadaPara   *time.Time
	MultaBp        int
	JurosMesBp     int
	EncargosAtraso int64
}

// EncargosRecorrencia é a linha de cobrança de uma recorrência.
type EncargosRecorrencia struct {
	RecorrenciaID uuid.UUID
	MultaBp       int
	JurosMesBp    int
}

// ExportacaoDados reúne todos os dados do usuário no schema app.
type ExportacaoDados struct {
	Versao             string
	ExportadoEm        time.Time
	Contas             []Conta
	Categorias         []Categoria
	Transacoes         []Transacao
	Cartoes            []Cartao
	Recorrencias       []RecorrenciaExport
	Orcamentos         []OrcamentoExport
	Sazonais           []SazonalExport
	Metas              []MetaExport
	ContribuicoesMeta  []ContribuicaoMetaExport
	Faturas            []FaturaExport
	Parcelamentos      []ParcelamentoExport
	Tags               []TagExport
	EtiquetasTransacao []EtiquetaTransacaoExport
	DivisoesTransacao  []DivisaoTransacaoExport
	CentrosCusto       []CentroCustoExport
	RegrasCategoria    []RegraCategoriaExport
	CorrecoesCategoria []CorrecaoCategoriaExport
	MarcasAssinatura   []MarcaAssinaturaExport
	MarcasCategoriaIR  []MarcaCategoriaIRExport
	DocumentosIR       []DocumentoIRExport
	// EncargosTransacoes e EncargosRecorrencias: só linhas com algum valor fora
	// do padrão, como o contrato pede.
	EncargosTransacoes   []EncargosTransacao
	EncargosRecorrencias []EncargosRecorrencia
	LotesImportacao      []LoteImportacaoExport
	PerfisImportacao     []PerfilImportacaoExport
	ItensImportados      []ItemImportadoExport
	Anexos               []AnexoExport
}

// PrivacidadeService implementa exportação e exclusão LGPD.
type PrivacidadeService struct {
	pool      *pgxpool.Pool
	removedor auth.RemovedorDeLogin
}

// NovoPrivacidadeService cria o serviço de privacidade com o pool do banco.
func NovoPrivacidadeService(pool *pgxpool.Pool) *PrivacidadeService {
	return &PrivacidadeService{pool: pool}
}

// ComRemovedorDeLogin liga a remoção de auth.users (D39-A). Sem ele, a conta
// é apagada só no schema app e o modo local continua funcionando.
func (s *PrivacidadeService) ComRemovedorDeLogin(r auth.RemovedorDeLogin) *PrivacidadeService {
	s.removedor = r
	return s
}

// ExportarDados devolve todos os registros do usuário autenticado (filtrado por RLS).
func (s *PrivacidadeService) ExportarDados(ctx context.Context, userID string) (*ExportacaoDados, error) {
	out := &ExportacaoDados{
		Versao:               "2",
		ExportadoEm:          time.Now().UTC(),
		Contas:               make([]Conta, 0),
		Categorias:           make([]Categoria, 0),
		Transacoes:           make([]Transacao, 0),
		Cartoes:              make([]Cartao, 0),
		Recorrencias:         make([]RecorrenciaExport, 0),
		Orcamentos:           make([]OrcamentoExport, 0),
		Sazonais:             make([]SazonalExport, 0),
		Metas:                make([]MetaExport, 0),
		ContribuicoesMeta:    make([]ContribuicaoMetaExport, 0),
		Faturas:              make([]FaturaExport, 0),
		Parcelamentos:        make([]ParcelamentoExport, 0),
		Tags:                 make([]TagExport, 0),
		EtiquetasTransacao:   make([]EtiquetaTransacaoExport, 0),
		DivisoesTransacao:    make([]DivisaoTransacaoExport, 0),
		CentrosCusto:         make([]CentroCustoExport, 0),
		RegrasCategoria:      make([]RegraCategoriaExport, 0),
		CorrecoesCategoria:   make([]CorrecaoCategoriaExport, 0),
		MarcasAssinatura:     make([]MarcaAssinaturaExport, 0),
		MarcasCategoriaIR:    make([]MarcaCategoriaIRExport, 0),
		DocumentosIR:         make([]DocumentoIRExport, 0),
		EncargosTransacoes:   make([]EncargosTransacao, 0),
		EncargosRecorrencias: make([]EncargosRecorrencia, 0),
		LotesImportacao:      make([]LoteImportacaoExport, 0),
		PerfisImportacao:     make([]PerfilImportacaoExport, 0),
		ItensImportados:      make([]ItemImportadoExport, 0),
		Anexos:               make([]AnexoExport, 0),
	}

	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		var err error
		if out.Contas, err = listarContasExport(ctx, tx); err != nil {
			return err
		}
		if out.Categorias, err = listarCategoriasExport(ctx, tx); err != nil {
			return err
		}
		if out.Transacoes, err = listarTransacoesExport(ctx, tx); err != nil {
			return err
		}
		if out.Cartoes, err = listarCartoesExport(ctx, tx); err != nil {
			return err
		}
		if out.Recorrencias, err = listarRecorrenciasExport(ctx, tx); err != nil {
			return err
		}
		if out.Orcamentos, err = listarOrcamentosExport(ctx, tx); err != nil {
			return err
		}
		if out.Sazonais, err = listarSazonaisExport(ctx, tx); err != nil {
			return err
		}
		if out.EncargosTransacoes, err = listarEncargosTransacoesExport(ctx, tx); err != nil {
			return err
		}
		if out.EncargosRecorrencias, err = listarEncargosRecorrenciasExport(ctx, tx); err != nil {
			return err
		}
		if out.Metas, err = listarMetasExport(ctx, tx); err != nil {
			return err
		}
		if out.ContribuicoesMeta, err = listarContribuicoesMetaExport(ctx, tx); err != nil {
			return err
		}
		if out.Faturas, err = listarFaturasExport(ctx, tx); err != nil {
			return err
		}
		if out.Parcelamentos, err = listarParcelamentosExport(ctx, tx); err != nil {
			return err
		}
		if out.Tags, err = listarTagsExport(ctx, tx); err != nil {
			return err
		}
		if out.EtiquetasTransacao, err = listarEtiquetasTransacaoExport(ctx, tx); err != nil {
			return err
		}
		if out.DivisoesTransacao, err = listarDivisoesTransacaoExport(ctx, tx); err != nil {
			return err
		}
		if out.CentrosCusto, err = listarCentrosCustoExport(ctx, tx); err != nil {
			return err
		}
		if out.RegrasCategoria, err = listarRegrasCategoriaExport(ctx, tx); err != nil {
			return err
		}
		if out.CorrecoesCategoria, err = listarCorrecoesCategoriaExport(ctx, tx); err != nil {
			return err
		}
		if out.LotesImportacao, err = listarLotesImportacaoExport(ctx, tx); err != nil {
			return err
		}
		if out.PerfisImportacao, err = listarPerfisImportacaoExport(ctx, tx); err != nil {
			return err
		}
		if out.ItensImportados, err = listarItensImportadosExport(ctx, tx); err != nil {
			return err
		}
		if out.Anexos, err = listarAnexosExport(ctx, tx); err != nil {
			return err
		}
		if out.MarcasAssinatura, err = listarMarcasAssinaturaExport(ctx, tx); err != nil {
			return err
		}
		if out.MarcasCategoriaIR, err = listarMarcasCategoriaIRExport(ctx, tx); err != nil {
			return err
		}
		if out.DocumentosIR, err = listarDocumentosIRExport(ctx, tx); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ExcluirConta apaga os dados (app.privacy_delete_my_account) e, quando há
// removedor configurado, apaga também o login (auth.users) — dados primeiro,
// login depois (D39-A). Falha no login devolve ErrLoginNaoRemovido e a retentativa
// funciona porque as duas etapas são idempotentes.
func (s *PrivacidadeService) ExcluirConta(ctx context.Context, userID string, confirmacao string) error {
	if confirmacao != ConfirmacaoExclusaoConta {
		return fmt.Errorf("%w: confirmação deve ser exatamente %s", ErrCampoInvalido, ConfirmacaoExclusaoConta)
	}
	if err := excluirDadosDoUsuario(ctx, s.pool, userID); err != nil {
		return err
	}
	if s.removedor == nil {
		return nil
	}
	if err := s.removedor.RemoverLogin(ctx, userID); err != nil {
		return fmt.Errorf("%w", ErrLoginNaoRemovido)
	}
	return nil
}

// excluirDadosDoUsuario é a etapa de banco numa variável para o teste de ordem
// provar que ela roda (e fecha) antes de qualquer chamada HTTP.
var excluirDadosDoUsuario = func(ctx context.Context, pool *pgxpool.Pool, userID string) error {
	return store.WithUser(ctx, pool, userID, func(tx pgx.Tx) error {
		var contagens []byte
		return tx.QueryRow(ctx, "select app.privacy_delete_my_account()").Scan(&contagens)
	})
}

func listarContasExport(ctx context.Context, tx pgx.Tx) ([]Conta, error) {
	rows, err := tx.Query(ctx, `
		select id, name, kind, institution, opening_balance, archived, created_at, updated_at, deleted_at
		from app.accounts
		order by created_at, id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Conta, 0)
	for rows.Next() {
		var c Conta
		if err := rows.Scan(&c.ID, &c.Nome, &c.Tipo, &c.Instituicao, &c.SaldoInicial, &c.Arquivada, &c.CriadaEm, &c.AtualizadaEm, &c.ExcluidaEm); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func listarCategoriasExport(ctx context.Context, tx pgx.Tx) ([]Categoria, error) {
	rows, err := tx.Query(ctx, `
		select id, parent_id, name, kind, nature, color, created_at, updated_at, deleted_at
		from app.categories
		order by created_at, id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Categoria, 0)
	for rows.Next() {
		var c Categoria
		if err := rows.Scan(&c.ID, &c.PaiID, &c.Nome, &c.Tipo, &c.Natureza, &c.Cor, &c.CriadaEm, &c.AtualizadaEm, &c.ExcluidaEm); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func listarTransacoesExport(ctx context.Context, tx pgx.Tx) ([]Transacao, error) {
	rows, err := tx.Query(ctx, `
		select id, account_id, card_id, category_id, transfer_account_id, invoice_id,
		       refund_of_id, recurrence_id, installment_plan_id,
		       kind, status, amount, occurred_on, competencia, description,
		       notes, necessity, cost_center_id, deleted_at, created_at, updated_at
		from app.transactions
		order by occurred_on, id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Transacao, 0)
	for rows.Next() {
		var t Transacao
		if err := rows.Scan(
			&t.ID, &t.ContaID, &t.CartaoID, &t.CategoriaID, &t.ContaDestinoID, &t.FaturaID,
			&t.EstornoDeID, &t.RecorrenciaID, &t.PlanoParceladoID,
			&t.Tipo, &t.Status, &t.Valor, &t.Data, &t.Competencia, &t.Descricao,
			&t.Observacao, &t.Necessidade, &t.CentroID, &t.ExcluidaEm, &t.CriadaEm, &t.AtualizadaEm,
		); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func listarCartoesExport(ctx context.Context, tx pgx.Tx) ([]Cartao, error) {
	rows, err := tx.Query(ctx, `
		select id, payment_account_id, parent_card_id, name, holder_name, brand,
		       credit_limit, closing_day, due_day, closing_alert_days,
		       created_at, updated_at, deleted_at
		from app.cards
		order by created_at, id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Cartao, 0)
	for rows.Next() {
		var c Cartao
		var alerta int
		if err := rows.Scan(
			&c.ID, &c.ContaPagamentoID, &c.ParentCardID, &c.Nome, &c.HolderName,
			&c.Bandeira, &c.LimiteCredito, &c.DiaFechamento, &c.DiaVencimento,
			&alerta, &c.CriadoEm, &c.AtualizadoEm, &c.ExcluidoEm,
		); err != nil {
			return nil, err
		}
		c.ClosingAlertDays = &alerta
		out = append(out, c)
	}
	return out, rows.Err()
}

func listarRecorrenciasExport(ctx context.Context, tx pgx.Tx) ([]RecorrenciaExport, error) {
	rows, err := tx.Query(ctx, `
		select id, account_id, card_id, category_id, kind, amount, description,
		       day_of_month, start_comp, end_comp, active, created_at, updated_at, deleted_at
		from app.recurrences
		order by created_at, id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]RecorrenciaExport, 0)
	for rows.Next() {
		var r RecorrenciaExport
		if err := rows.Scan(
			&r.ID, &r.ContaID, &r.CartaoID, &r.CategoriaID, &r.Tipo, &r.Valor, &r.Descricao,
			&r.DiaDoMes, &r.CompetenciaInicio, &r.CompetenciaFim, &r.Ativa,
			&r.CriadaEm, &r.AtualizadaEm, &r.ExcluidaEm,
		); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func listarOrcamentosExport(ctx context.Context, tx pgx.Tx) ([]OrcamentoExport, error) {
	rows, err := tx.Query(ctx, `
		select id, category_id, competencia, amount, rollover, alerted_threshold, created_at, updated_at, deleted_at
		from app.budgets
		order by competencia, created_at, id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]OrcamentoExport, 0)
	for rows.Next() {
		var o OrcamentoExport
		if err := rows.Scan(&o.ID, &o.CategoriaID, &o.Competencia, &o.Valor, &o.Rollover,
			&o.LimiarAvisado, &o.CriadoEm, &o.AtualizadoEm, &o.ExcluidoEm); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func listarSazonaisExport(ctx context.Context, tx pgx.Tx) ([]SazonalExport, error) {
	rows, err := tx.Query(ctx, `
		select id, name, category_id, amount, inicio, vencimento, created_at, updated_at, deleted_at
		from app.seasonal_expenses
		order by created_at, id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]SazonalExport, 0)
	for rows.Next() {
		var z SazonalExport
		if err := rows.Scan(&z.ID, &z.Nome, &z.CategoriaID, &z.Valor, &z.Inicio, &z.Vencimento,
			&z.CriadaEm, &z.AtualizadaEm, &z.ExcluidaEm); err != nil {
			return nil, err
		}
		out = append(out, z)
	}
	return out, rows.Err()
}

// listarEncargosTransacoesExport devolve só transações com cobrança fora do
// padrão (paga, agendada, multa/juros/encargos); o resto fica implícito.
func listarEncargosTransacoesExport(ctx context.Context, tx pgx.Tx) ([]EncargosTransacao, error) {
	rows, err := tx.Query(ctx, `
		select id, paid_on, scheduled_for, late_fee_bp, interest_month_bp, late_charges
		from app.transactions
		where paid_on is not null or scheduled_for is not null
		   or late_fee_bp <> 0 or interest_month_bp <> 0 or late_charges <> 0
		order by id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]EncargosTransacao, 0)
	for rows.Next() {
		var e EncargosTransacao
		if err := rows.Scan(&e.TransacaoID, &e.PagoEm, &e.AgendadaPara,
			&e.MultaBp, &e.JurosMesBp, &e.EncargosAtraso); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// listarEncargosRecorrenciasExport: mesma regra, para recorrências.
func listarEncargosRecorrenciasExport(ctx context.Context, tx pgx.Tx) ([]EncargosRecorrencia, error) {
	rows, err := tx.Query(ctx, `
		select id, late_fee_bp, interest_month_bp
		from app.recurrences
		where late_fee_bp <> 0 or interest_month_bp <> 0
		order by id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]EncargosRecorrencia, 0)
	for rows.Next() {
		var e EncargosRecorrencia
		if err := rows.Scan(&e.RecorrenciaID, &e.MultaBp, &e.JurosMesBp); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
