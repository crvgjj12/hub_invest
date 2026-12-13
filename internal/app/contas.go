// Package app contém os casos de uso: orquestra domínio, banco e regras de
// negócio, sem saber de HTTP nem de SQL concreto.
//
// A camada existe para uma coisa: um handler não decide nada além de
// "traduzir HTTP para chamada". Toda regra vive aqui, para ser testável sem
// subir servidor.
package app

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crvgjj12/hub_invest/internal/domain"
	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

// Erros de aplicação. Os handlers traduzem para HTTP; o domínio não conhece
// código de status.
var (
	ErrNaoEncontrado = errors.New("não encontrado")
	ErrCampoInvalido = errors.New("campo inválido")
	ErrConflito      = errors.New("conflito")
)

// limiarJSSeguro é o maior inteiro que o JavaScript representa sem perder
// precisão (2^53-1). O banco aplica o mesmo limite.
const limiarJSSeguro int64 = 9007199254740991

// ContasService implementa os casos de uso de contas.
//
// Também é o serviço do calendário de contas a pagar/receber (HX4): o nome da
// tabela é o mesmo (`contas`), e a aula da HX4-03 fixa este tipo.
type ContasService struct {
	pool  *pgxpool.Pool
	agora func() time.Time
}

// NovoContasService cria o serviço com o pool do banco.
func NovoContasService(pool *pgxpool.Pool) *ContasService {
	return &ContasService{pool: pool, agora: time.Now}
}

// NovoContasServiceComRelogio permite fixar "hoje" (testes).
func NovoContasServiceComRelogio(pool *pgxpool.Pool, agora func() time.Time) *ContasService {
	return &ContasService{pool: pool, agora: agora}
}

// Conta é a visão de conta usada pela API.
type Conta struct {
	ID           uuid.UUID
	Nome         string
	Tipo         string
	Instituicao  *string
	SaldoInicial int64
	Arquivada    bool
	CriadaEm     time.Time
	AtualizadaEm time.Time
	// Saldo: calculado a partir das transações. Só a listagem preenche.
	Saldo *int64
	// ExcluidaEm: lixeira. Só a exportação LGPD preenche.
	ExcluidaEm *time.Time
}

// ContaEntrada são os campos aceitos na criação.
//
// Tipo próprio e explícito: nunca aceitar a struct do banco no handler, que
// abriria a porta para mass assignment.
type ContaEntrada struct {
	Nome         string
	Tipo         string
	Instituicao  *string
	SaldoInicial int64
}

// ContaEdicao são os campos aceitos na edição. Nil significa "não mexer".
type ContaEdicao struct {
	Nome         *string
	Tipo         *string
	Instituicao  *string
	SaldoInicial *int64
	Arquivada    *bool
}

// ListarContas devolve uma página de contas.
//
// Mesma paginação de categorias: cursor sobre (nome, id), ordem estável.
func (s *ContasService) ListarContas(ctx context.Context, userID string, pagina Pagina, filtros FiltrosConta) ([]Conta, *ProximoCursor, error) {
	if err := validarLimiteExplicito(pagina.Limite); err != nil {
		return nil, nil, err
	}
	limite := normalizarLimite(pagina.Limite)

	cursorNome, cursorID, err := decodificarCursor(pagina.Cursor)
	if err != nil {
		return nil, nil, err
	}

	params := sqldb.ListAccountsParams{
		CursorName: cursorNome,
		CursorID:   cursorID,
		Limite:     int32(limite) + 1, // uma a mais revela se há próxima página
	}
	if filtros.Arquivada != nil {
		params.Archived = pgtype.Bool{Bool: *filtros.Arquivada, Valid: true}
	}

	var saida []Conta
	var proximo *ProximoCursor
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		linhas, err := sqldb.New(tx).ListAccounts(ctx, params)
		if err != nil {
			return err
		}
		saida = make([]Conta, 0, len(linhas))
		for _, l := range linhas {
			saida = append(saida, Conta{
				ID:           l.ID,
				Nome:         l.Name,
				Tipo:         l.Kind,
				Instituicao:  textoParaPtr(l.Institution),
				SaldoInicial: l.OpeningBalance,
				Arquivada:    l.Archived,
				CriadaEm:     l.CreatedAt,
				AtualizadaEm: l.UpdatedAt,
			})
		}
		// Uma consulta só para a página inteira: o saldo nunca é gravado.
		if len(saida) > 0 {
			saldos, err := sqldb.New(tx).DashboardSaldoPorConta(ctx)
			if err != nil {
				return err
			}
			porConta := make(map[uuid.UUID]int64, len(saldos))
			for _, s := range saldos {
				porConta[s.AccountID] = s.Saldo
			}
			for i := range saida {
				if v, ok := porConta[saida[i].ID]; ok {
					saldo := v
					saida[i].Saldo = &saldo
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}

	if len(saida) > limite {
		saida = saida[:limite]
		ultimo := saida[len(saida)-1]
		proximo = &ProximoCursor{
			Cursor:  codificarCursor(ultimo.Nome, ultimo.ID),
			TemMais: true,
		}
	}
	return saida, proximo, nil
}

// ObterConta devolve uma conta pelo id.
func (s *ContasService) ObterConta(ctx context.Context, userID string, id uuid.UUID) (*Conta, error) {
	var saida *Conta
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		l, err := sqldb.New(tx).GetAccount(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNaoEncontrado
			}
			return err
		}
		c := Conta{
			ID:           l.ID,
			Nome:         l.Name,
			Tipo:         l.Kind,
			Instituicao:  textoParaPtr(l.Institution),
			SaldoInicial: l.OpeningBalance,
			Arquivada:    l.Archived,
			CriadaEm:     l.CreatedAt,
			AtualizadaEm: l.UpdatedAt,
		}
		saida = &c
		return nil
	})
	return saida, err
}

// CriarConta valida e cria a conta.
func (s *ContasService) CriarConta(ctx context.Context, userID string, in ContaEntrada) (*Conta, error) {
	if err := validarContaEntrada(in); err != nil {
		return nil, err
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("%w: user_id", ErrCampoInvalido)
	}

	var saida *Conta
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		l, err := sqldb.New(tx).CreateAccount(ctx, sqldb.CreateAccountParams{
			UserID:         uid,
			Name:           in.Nome,
			Kind:           in.Tipo,
			Institution:    ptrParaTexto(in.Instituicao),
			OpeningBalance: in.SaldoInicial,
		})
		if err != nil {
			return classificarErroBanco(err, camposDeConta())
		}
		c := Conta{
			ID:           l.ID,
			Nome:         l.Name,
			Tipo:         l.Kind,
			Instituicao:  textoParaPtr(l.Institution),
			SaldoInicial: l.OpeningBalance,
			Arquivada:    l.Archived,
			CriadaEm:     l.CreatedAt,
			AtualizadaEm: l.UpdatedAt,
		}
		saida = &c
		return nil
	})
	return saida, err
}

// EditarConta aplica só os campos enviados.
func (s *ContasService) EditarConta(ctx context.Context, userID string, id uuid.UUID, in ContaEdicao) (*Conta, error) {
	if err := validarContaEdicao(in); err != nil {
		return nil, err
	}

	var saida *Conta
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		params := sqldb.UpdateAccountParams{ID: id}
		if in.Nome != nil {
			params.Name = pgtype.Text{String: *in.Nome, Valid: true}
		}
		if in.Tipo != nil {
			params.Kind = pgtype.Text{String: *in.Tipo, Valid: true}
		}
		if in.Instituicao != nil {
			params.Institution = pgtype.Text{String: *in.Instituicao, Valid: true}
		}
		if in.SaldoInicial != nil {
			params.OpeningBalance = pgtype.Int8{Int64: *in.SaldoInicial, Valid: true}
		}
		if in.Arquivada != nil {
			params.Archived = pgtype.Bool{Bool: *in.Arquivada, Valid: true}
		}

		l, err := sqldb.New(tx).UpdateAccount(ctx, params)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNaoEncontrado
			}
			return classificarErroBanco(err, camposDeConta())
		}
		c := Conta{
			ID:           l.ID,
			Nome:         l.Name,
			Tipo:         l.Kind,
			Instituicao:  textoParaPtr(l.Institution),
			SaldoInicial: l.OpeningBalance,
			Arquivada:    l.Archived,
			CriadaEm:     l.CreatedAt,
			AtualizadaEm: l.UpdatedAt,
		}
		saida = &c
		return nil
	})
	return saida, err
}

// ExcluirConta faz soft delete. O histórico continua vivo: transações que
// apontam para ela permanecem e o relatório do passado não muda.
func (s *ContasService) ExcluirConta(ctx context.Context, userID string, id uuid.UUID) error {
	return store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		n, err := sqldb.New(tx).SoftDeleteAccount(ctx, id)
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNaoEncontrado
		}
		return nil
	})
}

// SaldoDaConta devolve o saldo calculado, nunca gravado.
func (s *ContasService) SaldoDaConta(ctx context.Context, userID string, id uuid.UUID) (int64, error) {
	var saldo int64
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		l, err := sqldb.New(tx).GetAccount(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNaoEncontrado
			}
			return err
		}
		// O saldo parte do inicial e recebe o efeito das transações.
		v, err := sqldb.New(tx).AccountBalance(ctx, pgtype.UUID{Bytes: l.ID, Valid: true})
		if err != nil {
			return err
		}
		saldo = l.OpeningBalance + v
		return nil
	})
	return saldo, err
}

// validarContaEntrada aplica as regras que o banco também aplica, mas com
// mensagem melhor. O banco é a última defesa, não a primeira.
func validarContaEntrada(in ContaEntrada) error {
	if len(in.Nome) == 0 || len(in.Nome) > 120 {
		return fmt.Errorf("%w: nome deve ter de 1 a 120 caracteres", ErrCampoInvalido)
	}
	if !tipoDeContaValido(in.Tipo) {
		return fmt.Errorf("%w: tipo %q", ErrCampoInvalido, in.Tipo)
	}
	if in.Instituicao != nil && len(*in.Instituicao) > 120 {
		return fmt.Errorf("%w: instituição com mais de 120 caracteres", ErrCampoInvalido)
	}
	if in.SaldoInicial < -limiarJSSeguro || in.SaldoInicial > limiarJSSeguro {
		return fmt.Errorf("%w: saldo fora do inteiro seguro", ErrCampoInvalido)
	}
	return nil
}

func validarContaEdicao(in ContaEdicao) error {
	if in.Nome != nil && (*in.Nome == "" || len(*in.Nome) > 120) {
		return fmt.Errorf("%w: nome deve ter de 1 a 120 caracteres", ErrCampoInvalido)
	}
	if in.Tipo != nil && !tipoDeContaValido(*in.Tipo) {
		return fmt.Errorf("%w: tipo %q", ErrCampoInvalido, *in.Tipo)
	}
	if in.Instituicao != nil && len(*in.Instituicao) > 120 {
		return fmt.Errorf("%w: instituição com mais de 120 caracteres", ErrCampoInvalido)
	}
	if in.SaldoInicial != nil && (*in.SaldoInicial < -limiarJSSeguro || *in.SaldoInicial > limiarJSSeguro) {
		return fmt.Errorf("%w: saldo fora do inteiro seguro", ErrCampoInvalido)
	}
	return nil
}

func tipoDeContaValido(t string) bool {
	switch t {
	case "checking", "savings", "cash", "investment", "other":
		return true
	}
	return false
}

// --- Calendário de contas a pagar/receber (HX4) ---

// Origens e tipos do BillItem, como no contrato (HX4-00).
const (
	BillOrigemTransacao = "transaction"
	BillOrigemFatura    = "invoice"
	BillTipoPagar       = "pagar"
	BillTipoReceber     = "receber"
)

// BillMonth é o calendário de uma competência (contrato BillMonth).
type BillMonth struct {
	Competencia string
	APagar      int64
	AReceber    int64
	Atrasado    int64
	Itens       []BillItem
}

// BillItem é uma conta ou fatura do mês (contrato BillItem).
type BillItem struct {
	Origem       string
	ID           uuid.UUID
	Descricao    string
	Tipo         string
	Valor        int64
	Vencimento   time.Time
	Status       string
	AgendadoPara *time.Time
	PagoEm       *time.Time
	DiasAtraso   int
	Multa        int64
	Juros        int64
	TotalDevido  int64
	CategoryID   *uuid.UUID
	CardID       *uuid.UUID
	RecurrenceID *uuid.UUID
}

// fusoDasContas é o fuso de "hoje" (R4). Sem tzdata, o Brasil sem horário de
// verão desde 2019 fica em -03.
var fusoDasContas = func() *time.Location {
	if loc, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		return loc
	}
	return time.FixedZone("America/Sao_Paulo", -3*60*60)
}()

// Mes devolve o calendário da competência: contas e faturas com status,
// encargos e totais (R3–R5).
func (s *ContasService) Mes(ctx context.Context, userID, competencia string) (*BillMonth, error) {
	cal, err := parseCompetencia(competencia)
	if err != nil {
		return nil, err
	}
	hoje := s.agora().In(fusoDasContas)

	var saida *BillMonth
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		contas, err := q.ListBillsByMonth(ctx, cal.String())
		if err != nil {
			return err
		}
		faturas, err := q.ListInvoicesDueInMonth(ctx, cal.String())
		if err != nil {
			return err
		}

		itens := make([]BillItem, 0, len(contas)+len(faturas))
		for _, l := range contas {
			item, err := itemDeConta(l, hoje)
			if err != nil {
				return err
			}
			itens = append(itens, item)
		}
		for _, l := range faturas {
			itens = append(itens, itemDeFatura(l, hoje))
		}
		sort.SliceStable(itens, func(i, j int) bool {
			if !itens[i].Vencimento.Equal(itens[j].Vencimento) {
				return itens[i].Vencimento.Before(itens[j].Vencimento)
			}
			return itens[i].Descricao < itens[j].Descricao
		})

		m := &BillMonth{Competencia: cal.String(), Itens: itens}
		for _, it := range itens {
			if it.Status == domain.BillAtrasado {
				if m.Atrasado, err = somarSeguro(m.Atrasado, it.TotalDevido); err != nil {
					return err
				}
			}
			if it.Status == domain.BillPago {
				continue
			}
			if it.Tipo == BillTipoPagar {
				m.APagar, err = somarSeguro(m.APagar, it.TotalDevido)
			} else {
				m.AReceber, err = somarSeguro(m.AReceber, it.TotalDevido)
			}
			if err != nil {
				return err
			}
		}
		saida = m
		return nil
	})
	return saida, err
}

// itemDeConta monta uma conta (transação sem cartão) com status e encargos.
func itemDeConta(l sqldb.ListBillsByMonthRow, hoje time.Time) (BillItem, error) {
	// R6: quando paga, `amount` já é valor + encargos e `late_charges` guarda os
	// encargos; a base é a diferença.
	valor := l.Amount
	if l.PaidOn.Valid {
		valor -= l.LateCharges
	}
	referencia := hoje
	if l.PaidOn.Valid {
		referencia = l.PaidOn.Time
	}
	agendado := dataParaPtr(l.ScheduledFor)
	status := domain.BillStatus(l.Status == "posted", l.OccurredOn, agendado, hoje)
	dias := domain.DiasAtraso(l.OccurredOn, referencia)
	multa, juros, total, err := domain.Encargos(
		domain.Cents(valor), int(l.LateFeeBp), int(l.InterestMonthBp), dias)
	if err != nil {
		return BillItem{}, err
	}
	tipo := BillTipoPagar
	if l.Kind == string(domain.KindIncome) {
		tipo = BillTipoReceber
	}
	return BillItem{
		Origem:       BillOrigemTransacao,
		ID:           l.ID,
		Descricao:    descricaoDe(l.Description),
		Tipo:         tipo,
		Valor:        valor,
		Vencimento:   l.OccurredOn,
		Status:       status,
		AgendadoPara: agendado,
		PagoEm:       dataParaPtr(l.PaidOn),
		DiasAtraso:   dias,
		Multa:        int64(multa),
		Juros:        int64(juros),
		TotalDevido:  int64(total),
		CategoryID:   ptrUUID(l.CategoryID),
		RecurrenceID: ptrUUID(l.RecurrenceID),
	}, nil
}

// itemDeFatura monta uma fatura pelo saldo (R2). Fatura não tem multa/juros.
func itemDeFatura(l sqldb.ListInvoicesDueInMonthRow, hoje time.Time) BillItem {
	saldo := l.Total - l.Pago
	if saldo < 0 {
		saldo = 0
	}
	pago := l.Status == "paid" || saldo == 0
	dias := 0
	if !pago {
		dias = domain.DiasAtraso(l.DueDate, hoje)
	}
	cartaoID := l.CardID
	return BillItem{
		Origem:      BillOrigemFatura,
		ID:          l.ID,
		Descricao:   "Fatura " + l.Competencia,
		Tipo:        BillTipoPagar,
		Valor:       saldo,
		Vencimento:  l.DueDate,
		Status:      domain.BillStatus(pago, l.DueDate, nil, hoje),
		DiasAtraso:  dias,
		TotalDevido: saldo,
		CardID:      &cartaoID,
	}
}

// Pagar marca a conta como paga ou recebida (R6): só conta `planned` sem
// cartão. O `amount` passa a incluir os encargos e `late_charges` guarda a
// diferença, então o saldo cai exatamente o valor pago.
func (s *ContasService) Pagar(ctx context.Context, userID string, id uuid.UUID, paidOn time.Time, encargos *int64) (*Transacao, error) {
	if encargos != nil && *encargos < 0 {
		return nil, fmt.Errorf("%w: encargos não podem ser negativos", ErrCampoInvalido)
	}
	var saida *Transacao
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		conta, err := q.GetBill(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrado
		}
		if err != nil {
			return err
		}
		naoEhConta := conta.Kind != string(domain.KindIncome) && conta.Kind != string(domain.KindExpense)
		if conta.Status != "planned" || conta.CardID.Valid || naoEhConta {
			return fmt.Errorf("%w: só conta planejada e sem cartão pode ser paga", ErrConflito)
		}

		total := conta.Amount
		var cobrados int64
		if encargos == nil {
			multa, juros, devido, err := domain.Encargos(
				domain.Cents(conta.Amount), int(conta.LateFeeBp), int(conta.InterestMonthBp),
				domain.DiasAtraso(conta.OccurredOn, paidOn))
			if err != nil {
				return fmt.Errorf("%w: %v", ErrCampoInvalido, err)
			}
			total, cobrados = int64(devido), int64(multa+juros)
		} else {
			if total, err = somarSeguro(conta.Amount, *encargos); err != nil {
				return fmt.Errorf("%w: %v", ErrCampoInvalido, err)
			}
			cobrados = *encargos
		}

		n, err := q.PayBill(ctx, sqldb.PayBillParams{
			PaidOn:      pgtype.Date{Time: paidOn, Valid: true},
			Amount:      total,
			LateCharges: cobrados,
			ID:          id,
		})
		if err != nil {
			return classificarErroBanco(err, camposDeConta())
		}
		if n == 0 {
			return fmt.Errorf("%w: conta já paga", ErrConflito)
		}

		l, err := q.GetTransaction(ctx, id)
		if err != nil {
			return err
		}
		t := transacaoDeCampos(
			l.ID, l.Kind, l.Status, l.Amount, l.Description, l.OccurredOn, l.Competencia,
			l.AccountID, l.CardID, l.CategoryID, l.TransferAccountID,
			l.InvoiceID, l.RefundOfID, l.RecurrenceID, l.InstallmentPlanID,
			l.CreatedAt, l.UpdatedAt,
		)
		saida = &t
		return nil
	})
	if err != nil {
		return nil, err
	}
	return saida, nil
}

// Agendar marca a data de pagamento de uma conta futura (R7): só conta
// `planned` sem cartão, e a data não pode estar no passado.
func (s *ContasService) Agendar(ctx context.Context, userID string, id uuid.UUID, scheduledFor time.Time) error {
	alvo := diaCivil(scheduledFor)
	if alvo.Before(diaCivil(s.agora().In(fusoDasContas))) {
		return fmt.Errorf("%w: scheduledFor não pode estar no passado", ErrCampoInvalido)
	}
	return store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		conta, err := q.GetBill(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrado
		}
		if err != nil {
			return err
		}
		if err := exigirContaPlanejadaSemCartao(conta); err != nil {
			return err
		}
		n, err := q.ScheduleBill(ctx, sqldb.ScheduleBillParams{
			ScheduledFor: pgtype.Date{Time: alvo, Valid: true},
			ID:           id,
		})
		if err != nil {
			return classificarErroBanco(err, camposDeConta())
		}
		if n == 0 {
			return fmt.Errorf("%w: conta não é agendável", ErrConflito)
		}
		return nil
	})
}

// Desagendar zera a data agendada. Idempotente: conta sem agendamento
// continua 204.
func (s *ContasService) Desagendar(ctx context.Context, userID string, id uuid.UUID) error {
	return store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		if _, err := q.GetBill(ctx, id); errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrado
		} else if err != nil {
			return err
		}
		_, err := q.UnscheduleBill(ctx, id)
		return err
	})
}

// DefinirEncargos (conta) grava multa e juros (R8). Só conta `planned` muda:
// conta paga mantém os encargos que foram cobrados.
func (s *ContasService) DefinirEncargos(ctx context.Context, userID string, id uuid.UUID, lateFeeBp, interestMonthBp int) error {
	if err := validarEncargos(lateFeeBp, interestMonthBp); err != nil {
		return err
	}
	return store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		conta, err := q.GetBill(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrado
		}
		if err != nil {
			return err
		}
		if err := exigirContaPlanejadaSemCartao(conta); err != nil {
			return err
		}
		n, err := q.SetBillCharges(ctx, sqldb.SetBillChargesParams{
			LateFeeBp:       int32(lateFeeBp),
			InterestMonthBp: int32(interestMonthBp),
			ID:              id,
		})
		if err != nil {
			return classificarErroBanco(err, camposDeConta())
		}
		if n == 0 {
			return fmt.Errorf("%w: conta já paga não aceita encargos", ErrConflito)
		}
		return nil
	})
}

// validarEncargos aplica os limites de R8: 0..20% de multa e 0..10% de juros
// ao mês.
func validarEncargos(lateFeeBp, interestMonthBp int) error {
	if lateFeeBp < 0 || lateFeeBp > 2000 {
		return fmt.Errorf("%w: lateFeeBp deve estar entre 0 e 2000", ErrCampoInvalido)
	}
	if interestMonthBp < 0 || interestMonthBp > 1000 {
		return fmt.Errorf("%w: interestMonthBp deve estar entre 0 e 1000", ErrCampoInvalido)
	}
	return nil
}

// exigirContaPlanejadaSemCartao centraliza a regra de R6/R7: só transação
// `income`/`expense`, planejada e sem cartão.
func exigirContaPlanejadaSemCartao(conta sqldb.GetBillRow) error {
	naoEhConta := conta.Kind != string(domain.KindIncome) && conta.Kind != string(domain.KindExpense)
	if conta.Status != "planned" || conta.CardID.Valid || naoEhConta {
		return fmt.Errorf("%w: só conta planejada e sem cartão", ErrConflito)
	}
	return nil
}

// diaCivil devolve o dia (meia-noite UTC) com os componentes de data de t,
// sem converter fuso: entrada e "hoje" já vêm no fuso certo.
func diaCivil(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// somarSeguro soma valores de contas dentro do teto seguro de JS.
func somarSeguro(a, b int64) (int64, error) {
	if b > 0 && a > limiarJSSeguro-b {
		return 0, domain.ErrOverflow
	}
	if b < 0 && a < -limiarJSSeguro-b {
		return 0, domain.ErrOverflow
	}
	return a + b, nil
}

func dataParaPtr(d pgtype.Date) *time.Time {
	if !d.Valid {
		return nil
	}
	v := d.Time
	return &v
}

func descricaoDe(t pgtype.Text) string {
	if v := textoParaPtr(t); v != nil {
		return *v
	}
	return ""
}

func textoParaPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	v := t.String
	return &v
}

func ptrParaTexto(s *string) pgtype.Text {
	if s == nil || *s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}
