package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crvgjj12/hub_invest/internal/domain"
	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

// Erros do Cartões+ (HX5). Cada um vira um código fixo no contrato (R8).
// Envolvem ErrRegraDeNegocio para que, sem mapeamento específico no handler,
// a resposta continue sendo 4xx e não 500.
var (
	ErrProfundidadeAdicional  = fmt.Errorf("%w: profundidade de cartão adicional deve ser 1", ErrRegraDeNegocio)
	ErrSublimiteExcedido      = fmt.Errorf("%w: sublimite maior que o limite do titular", ErrRegraDeNegocio)
	ErrCartaoPossuiAdicionais = fmt.Errorf("%w: cartão titular possui adicionais ativos", ErrRegraDeNegocio)
)

// alertaFechamentoPadrao é o padrão de R3 quando o cliente não manda o campo.
const alertaFechamentoPadrao = 3

// colunasCartao é a leitura completa de app.cards, com os campos do HX5 que
// as queries geradas da B08 ainda não trazem.
const colunasCartao = `id, payment_account_id, parent_card_id, name, holder_name, brand,
       credit_limit, closing_day, due_day, closing_alert_days, created_at, updated_at`

// linhaCartao é a linha de app.cards já com os campos do Cartões+.
type linhaCartao struct {
	id             uuid.UUID
	contaPagamento pgtype.UUID
	parent         pgtype.UUID
	nome           string
	portador       pgtype.Text
	bandeira       pgtype.Text
	limite         int64
	fechamento     int32
	vencimento     int32
	alertaDias     int32
	criado         time.Time
	atualizado     time.Time
}

// CartoesService implementa os casos de uso de cartões (B08).
//
// Usa o tipo Cartao de privacidade.go, o mesmo da exportação LGPD: uma forma
// só para cartão, sem duplicar a conversão.
type CartoesService struct {
	pool *pgxpool.Pool
}

// NovoCartoesService cria o serviço com o pool do banco.
func NovoCartoesService(pool *pgxpool.Pool) *CartoesService {
	return &CartoesService{pool: pool}
}

// CartaoEntrada são os campos aceitos na criação.
type CartaoEntrada struct {
	Nome             string
	Bandeira         *string
	LimiteCredito    int64
	DiaFechamento    int
	DiaVencimento    int
	ContaPagamentoID *uuid.UUID
	// ParentCardID cria um cartão adicional (R4). nil cria titular.
	ParentCardID *uuid.UUID
	HolderName   *string
	// ClosingAlertDays nil usa o padrão 3 (R3).
	ClosingAlertDays *int
}

// CartaoEdicao são os campos aceitos na edição. Nil significa "não mexer".
//
// Desvincular a conta de pagamento é `LimparContaPagamento`: nil sozinho não
// dá para distinguir de "não enviado".
type CartaoEdicao struct {
	Nome                 *string
	Bandeira             *string
	LimiteCredito        *int64
	DiaFechamento        *int
	DiaVencimento        *int
	ContaPagamentoID     *uuid.UUID
	LimparContaPagamento bool
	// ParentCardID não muda na edição: informar outro titular é recusado.
	ParentCardID     *uuid.UUID
	HolderName       *string
	ClosingAlertDays *int
}

// MelhorDia é o dia de compra com maior prazo e a fatura que ele cai.
type MelhorDia struct {
	Dia         int
	Competencia domain.Calendar
}

// ListarCartoes devolve uma página de cartões, ordenada por (nome, id).
func (s *CartoesService) ListarCartoes(ctx context.Context, userID string, pagina Pagina) ([]Cartao, *ProximoCursor, error) {
	if err := validarLimiteExplicito(pagina.Limite); err != nil {
		return nil, nil, err
	}
	limite := normalizarLimite(pagina.Limite)

	cursorNome, cursorID, err := decodificarCursor(pagina.Cursor)
	if err != nil {
		return nil, nil, err
	}

	params := sqldb.ListCardsParams{
		CursorName: cursorNome,
		CursorID:   cursorID,
		Limite:     int32(limite) + 1, // uma a mais revela se há próxima página
	}

	var saida []Cartao
	var proximo *ProximoCursor
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		linhas, err := q.ListCards(ctx, params)
		if err != nil {
			return err
		}
		saida = make([]Cartao, 0, len(linhas))
		for _, l := range linhas {
			saida = append(saida, *cartaoDe(l.ID, l.PaymentAccountID, l.Name, l.Brand,
				l.CreditLimit, l.ClosingDay, l.DueDay, l.CreatedAt, l.UpdatedAt, nil))
		}
		// Limite compartilhado depende de titular e adicionais, então lê a
		// carteira inteira e completa os itens da página.
		completos, err := listarCartoesDoUsuario(ctx, tx)
		if err != nil {
			return err
		}
		limites, err := limitesDosCartoes(ctx, q, completos)
		if err != nil {
			return err
		}
		porID := make(map[uuid.UUID]linhaCartao, len(completos))
		for _, l := range completos {
			porID[l.id] = l
		}
		for i := range saida {
			if l, ok := porID[saida[i].ID]; ok {
				saida[i] = *l.cartao()
			}
			if v, ok := limites[saida[i].ID]; ok {
				saida[i].LimiteDisponivel = &v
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

// ObterCartao devolve um cartão pelo id. Excluído ou de outro usuário: 404.
func (s *CartoesService) ObterCartao(ctx context.Context, userID string, id uuid.UUID) (*Cartao, error) {
	var saida *Cartao
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		if _, err := lerCartao(ctx, tx, id); err != nil {
			return err
		}
		q := sqldb.New(tx)
		completos, err := listarCartoesDoUsuario(ctx, tx)
		if err != nil {
			return err
		}
		limites, err := limitesDosCartoes(ctx, q, completos)
		if err != nil {
			return err
		}
		for _, l := range completos {
			if l.id != id {
				continue
			}
			saida = l.cartao()
			if v, ok := limites[id]; ok {
				saida.LimiteDisponivel = &v
			}
		}
		if saida == nil {
			return ErrNaoEncontrado
		}
		return nil
	})
	return saida, err
}

// CriarCartao valida e cria o cartão. Com ParentCardID, cria um adicional que
// herda fechamento, vencimento e conta de pagamento do titular (R4/R5).
func (s *CartoesService) CriarCartao(ctx context.Context, userID string, in CartaoEntrada) (*Cartao, error) {
	if err := validarCartaoEntrada(in); err != nil {
		return nil, err
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("%w: user_id", ErrCampoInvalido)
	}

	var saida *Cartao
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		fechamento, vencimento := in.DiaFechamento, in.DiaVencimento
		conta := in.ContaPagamentoID
		alerta := alertaFechamentoPadrao
		if in.ClosingAlertDays != nil {
			alerta = *in.ClosingAlertDays
		}
		if in.ParentCardID != nil {
			titular, err := lerCartao(ctx, tx, *in.ParentCardID)
			if err != nil {
				return err
			}
			if titular.parent.Valid {
				return ErrProfundidadeAdicional
			}
			if in.LimiteCredito > 0 && in.LimiteCredito > titular.limite {
				return ErrSublimiteExcedido
			}
			fechamento, vencimento = int(titular.fechamento), int(titular.vencimento)
			if titular.contaPagamento.Valid {
				v := uuid.UUID(titular.contaPagamento.Bytes)
				conta = &v
			} else {
				conta = nil
			}
		}

		l, err := scanCartao(tx.QueryRow(ctx, `
			insert into app.cards
			  (user_id, payment_account_id, name, brand, credit_limit, closing_day, due_day,
			   parent_card_id, holder_name, closing_alert_days)
			values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			returning `+colunasCartao,
			uid, uuidParaPgtype(conta), in.Nome, ptrParaTexto(in.Bandeira),
			in.LimiteCredito, fechamento, vencimento, uuidParaPgtype(in.ParentCardID),
			ptrParaTexto(in.HolderName), alerta))
		if err != nil {
			// FK composta (conta/cartão pai, user_id): mesma resposta para
			// "não existe" e "é de outro usuário" (ver erros_banco.go).
			return classificarErroBanco(err, map[string]string{
				"payment_account": "paymentAccountId",
				"parent_card":     "parentCardId",
			})
		}
		saida = l.cartao()
		completos, err := listarCartoesDoUsuario(ctx, tx)
		if err != nil {
			return err
		}
		limites, err := limitesDosCartoes(ctx, q, completos)
		if err != nil {
			return err
		}
		if v, ok := limites[l.id]; ok {
			saida.LimiteDisponivel = &v
		} else {
			// Cartão novo sem lançamento: todo o limite está disponível.
			v := l.limite
			saida.LimiteDisponivel = &v
		}
		return nil
	})
	return saida, err
}

// EditarCartao aplica só os campos enviados. Não mexe em faturas: mudar o
// fechamento não move fatura já fechada ou paga (contrato).
//
// Adicional herda fechamento, vencimento e conta do titular: mudá-los direto
// é recusado. Titular que muda a agenda sincroniza os adicionais na mesma
// transação (R5).
func (s *CartoesService) EditarCartao(ctx context.Context, userID string, id uuid.UUID, in CartaoEdicao) (*Cartao, error) {
	if err := validarCartaoEdicao(in); err != nil {
		return nil, err
	}

	var saida *Cartao
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		atual, err := lerCartao(ctx, tx, id)
		if err != nil {
			return err
		}
		ehAdicional := atual.parent.Valid
		if in.ParentCardID != nil {
			if !ehAdicional || *in.ParentCardID != uuid.UUID(atual.parent.Bytes) {
				return fmt.Errorf("%w: parentCardId não pode ser alterado", ErrCampoInvalido)
			}
		}
		agenda := in.DiaFechamento != nil || in.DiaVencimento != nil ||
			in.ContaPagamentoID != nil || in.LimparContaPagamento
		if ehAdicional {
			if agenda {
				return fmt.Errorf("%w: adicional herda fechamento, vencimento e conta do titular", ErrCampoInvalido)
			}
			if in.LimiteCredito != nil && *in.LimiteCredito > 0 {
				titular, err := lerCartao(ctx, tx, uuid.UUID(atual.parent.Bytes))
				if err != nil {
					return err
				}
				if *in.LimiteCredito > titular.limite {
					return ErrSublimiteExcedido
				}
			}
		} else if in.LimiteCredito != nil {
			filhos, err := q.ListChildCards(ctx, pgtype.UUID{Bytes: id, Valid: true})
			if err != nil {
				return err
			}
			for _, f := range filhos {
				if f.CreditLimit > 0 && f.CreditLimit > *in.LimiteCredito {
					return fmt.Errorf("%w: limite do titular abaixo do sublimite de um adicional", ErrRegraDeNegocio)
				}
			}
		}

		params := sqldb.UpdateCardParams{ID: id, LimparConta: in.LimparContaPagamento}
		if in.Nome != nil {
			params.Name = pgtype.Text{String: *in.Nome, Valid: true}
		}
		if in.Bandeira != nil {
			params.Brand = pgtype.Text{String: *in.Bandeira, Valid: true}
		}
		if in.LimiteCredito != nil {
			params.CreditLimit = pgtype.Int8{Int64: *in.LimiteCredito, Valid: true}
		}
		if in.DiaFechamento != nil {
			params.ClosingDay = pgtype.Int4{Int32: int32(*in.DiaFechamento), Valid: true}
		}
		if in.DiaVencimento != nil {
			params.DueDay = pgtype.Int4{Int32: int32(*in.DiaVencimento), Valid: true}
		}
		params.PaymentAccountID = uuidParaPgtype(in.ContaPagamentoID)

		if _, err := q.UpdateCard(ctx, params); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNaoEncontrado
			}
			return classificarErroBanco(err, camposDeConta())
		}
		// A query gerada não conhece os campos do HX5: atualiza só o que veio.
		if in.HolderName != nil || in.ClosingAlertDays != nil {
			var dias pgtype.Int4
			if in.ClosingAlertDays != nil {
				dias = pgtype.Int4{Int32: int32(*in.ClosingAlertDays), Valid: true}
			}
			if _, err := tx.Exec(ctx, `
				update app.cards
				set holder_name = coalesce($2, holder_name),
				    closing_alert_days = coalesce($3::int, closing_alert_days),
				    updated_at = now()
				where id = $1 and deleted_at is null`,
				id, ptrParaTexto(in.HolderName), dias); err != nil {
				return err
			}
		}
		if !ehAdicional && agenda {
			if _, err := q.UpdateChildCardsScheduleFromParent(ctx, id); err != nil {
				return err
			}
		}

		l, err := lerCartao(ctx, tx, id)
		if err != nil {
			return err
		}
		saida = l.cartao()
		completos, err := listarCartoesDoUsuario(ctx, tx)
		if err != nil {
			return err
		}
		limites, err := limitesDosCartoes(ctx, q, completos)
		if err != nil {
			return err
		}
		if v, ok := limites[id]; ok {
			saida.LimiteDisponivel = &v
		}
		return nil
	})
	return saida, err
}

// ExcluirCartao faz soft delete. Faturas e transações antigas continuam.
// Titular com adicional ativo não sai: o adicional ficaria órfão de pai (R6).
func (s *CartoesService) ExcluirCartao(ctx context.Context, userID string, id uuid.UUID) error {
	return store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		filhos, err := q.CountActiveChildCards(ctx, pgtype.UUID{Bytes: id, Valid: true})
		if err != nil {
			return err
		}
		if filhos > 0 {
			return ErrCartaoPossuiAdicionais
		}
		n, err := q.SoftDeleteCard(ctx, id)
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNaoEncontrado
		}
		return nil
	})
}

// MelhorDiaDeCompra devolve o melhor dia de compra do cartão, para o mês
// `hoje` informado pelo chamador (o serviço não lê o relógio).
func (s *CartoesService) MelhorDiaDeCompra(ctx context.Context, userID string, id uuid.UUID, hoje domain.Calendar) (MelhorDia, error) {
	cartao, err := s.ObterCartao(ctx, userID, id)
	if err != nil {
		return MelhorDia{}, err
	}
	dia, competencia, err := domain.BestPurchaseDay(domain.Card{
		ClosingDay: cartao.DiaFechamento,
		DueDay:     cartao.DiaVencimento,
	}, hoje)
	if err != nil {
		// Dado já validado pelo banco: chegar aqui é inconsistência, não
		// erro do cliente.
		return MelhorDia{}, fmt.Errorf("melhor dia do cartão: %w", err)
	}
	return MelhorDia{Dia: dia, Competencia: competencia}, nil
}

// cartaoDe monta o Cartao a partir das colunas do banco. As linhas de cada
// consulta têm tipos iguais, então o helper evita repetir a conversão.
func cartaoDe(id uuid.UUID, conta pgtype.UUID, nome string, bandeira pgtype.Text,
	limite int64, fechamento, vencimento int32, criado, atualizado time.Time, excluido *time.Time) *Cartao {
	c := &Cartao{
		ID:            id,
		Nome:          nome,
		Bandeira:      textoParaPtr(bandeira),
		LimiteCredito: limite,
		DiaFechamento: int(fechamento),
		DiaVencimento: int(vencimento),
		CriadoEm:      criado,
		AtualizadoEm:  atualizado,
		ExcluidoEm:    excluido,
	}
	if conta.Valid {
		v := uuid.UUID(conta.Bytes)
		c.ContaPagamentoID = &v
	}
	return c
}

// scanCartao lê a linha completa de app.cards.
func scanCartao(row pgx.Row) (linhaCartao, error) {
	var l linhaCartao
	err := row.Scan(&l.id, &l.contaPagamento, &l.parent, &l.nome, &l.portador,
		&l.bandeira, &l.limite, &l.fechamento, &l.vencimento, &l.alertaDias,
		&l.criado, &l.atualizado)
	return l, err
}

// cartao converte a linha no tipo de saída, já com os campos do Cartões+.
func (l linhaCartao) cartao() *Cartao {
	c := cartaoDe(l.id, l.contaPagamento, l.nome, l.bandeira, l.limite,
		l.fechamento, l.vencimento, l.criado, l.atualizado, nil)
	if l.parent.Valid {
		v := uuid.UUID(l.parent.Bytes)
		c.ParentCardID = &v
	}
	c.HolderName = textoParaPtr(l.portador)
	alerta := int(l.alertaDias)
	c.ClosingAlertDays = &alerta
	return c
}

// lerCartao lê um cartão vivo; fora do RLS ou excluído vira ErrNaoEncontrado.
func lerCartao(ctx context.Context, tx pgx.Tx, id uuid.UUID) (linhaCartao, error) {
	l, err := scanCartao(tx.QueryRow(ctx,
		`select `+colunasCartao+` from app.cards where id = $1 and deleted_at is null`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return linhaCartao{}, ErrNaoEncontrado
	}
	return l, err
}

// listarCartoesDoUsuario lê a carteira inteira: o limite compartilhado precisa
// de titular e adicionais juntos, mesmo quando a página traz só um deles.
func listarCartoesDoUsuario(ctx context.Context, tx pgx.Tx) ([]linhaCartao, error) {
	rows, err := tx.Query(ctx,
		`select `+colunasCartao+` from app.cards where deleted_at is null order by name, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]linhaCartao, 0)
	for rows.Next() {
		l, err := scanCartao(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// limitesDosCartoes reparte o limite entre titular e adicionais (R5) usando a
// função pura do domínio. Devolve o disponível de cada cartão por id.
func limitesDosCartoes(ctx context.Context, q *sqldb.Queries, linhas []linhaCartao) (map[uuid.UUID]int64, error) {
	out := make(map[uuid.UUID]int64, len(linhas))
	if len(linhas) == 0 {
		return out, nil
	}
	ids := make([]uuid.UUID, 0, len(linhas))
	for _, l := range linhas {
		ids = append(ids, l.id)
	}
	txs, err := lancamentosDoCartao(ctx, q, ids...)
	if err != nil {
		return nil, err
	}
	txsDominio := transacoesDeDominio(txs)

	// Gasto de cada cartão = limite menos o disponível próprio.
	gasto := make(map[uuid.UUID]domain.Cents, len(linhas))
	for _, l := range linhas {
		disp, err := domain.AvailableLimit(domain.Cents(l.limite), l.id.String(), txsDominio)
		if err != nil {
			return nil, fmt.Errorf("limite do cartão: %w", err)
		}
		gasto[l.id] = domain.Cents(l.limite) - disp
	}
	filhos := make(map[uuid.UUID][]domain.ChildUsage)
	for _, l := range linhas {
		if !l.parent.Valid {
			continue
		}
		pid := uuid.UUID(l.parent.Bytes)
		filhos[pid] = append(filhos[pid], domain.ChildUsage{
			ID:       l.id.String(),
			Spent:    gasto[l.id],
			Sublimit: domain.Cents(l.limite),
		})
	}
	for _, l := range linhas {
		if l.parent.Valid {
			continue // o adicional é preenchido junto com o titular
		}
		disp, dispFilhos, err := domain.SharedAvailableLimit(
			domain.Cents(l.limite), gasto[l.id], filhos[l.id])
		if err != nil {
			return nil, fmt.Errorf("limite compartilhado: %w", err)
		}
		out[l.id] = int64(disp)
		for idStr, v := range dispFilhos {
			if id, err := uuid.Parse(idStr); err == nil {
				out[id] = int64(v)
			}
		}
	}
	// Adicional cujo titular não apareceu (não deveria sob RLS): próprio.
	for _, l := range linhas {
		if _, ok := out[l.id]; !ok {
			out[l.id] = int64(domain.Cents(l.limite) - gasto[l.id])
		}
	}
	return out, nil
}

// AlertaFechamento é o aviso de fechamento próximo de um titular (R3).
type AlertaFechamento struct {
	CartaoID         uuid.UUID
	Nome             string
	Fechamento       time.Time
	Vencimento       time.Time
	DiasAteFechar    int
	TotalFaturaAtual int64
}

// ListarAlertasFechamento devolve os titulares cujo fechamento cai dentro da
// antecedência configurada, com o total consolidado da fatura (titular +
// adicionais). `hoje` vem do chamador: o serviço não lê o relógio.
func (s *CartoesService) ListarAlertasFechamento(ctx context.Context, userID string, hoje time.Time) ([]AlertaFechamento, error) {
	var saida []AlertaFechamento
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		titulares, err := q.ListParentCardsWithAlert(ctx)
		if err != nil {
			return err
		}
		saida = make([]AlertaFechamento, 0, len(titulares))
		for _, t := range titulares {
			janela, ok := domain.ClosingAlert(domain.Card{
				ClosingDay: int(t.ClosingDay),
				DueDay:     int(t.DueDay),
			}, hoje, int(t.ClosingAlertDays))
			if !ok {
				continue
			}
			// Competência = mês do vencimento da fatura que fecha (D2).
			comp := domain.Calendar{Year: janela.DueDate.Year(), Month: janela.DueDate.Month()}
			ids := []uuid.UUID{t.ID}
			filhos, err := q.ListChildCards(ctx, pgtype.UUID{Bytes: t.ID, Valid: true})
			if err != nil {
				return err
			}
			for _, f := range filhos {
				ids = append(ids, f.ID)
			}
			txs, err := lancamentosDoCartao(ctx, q, ids...)
			if err != nil {
				return err
			}
			txsDominio := transacoesDeDominio(txs)
			var total int64
			for _, id := range ids {
				v, err := domain.InvoiceTotal(id.String(), comp, txsDominio)
				if err != nil {
					return err
				}
				total += int64(v)
			}
			saida = append(saida, AlertaFechamento{
				CartaoID:         t.ID,
				Nome:             t.Name,
				Fechamento:       janela.ClosingDate,
				Vencimento:       janela.DueDate,
				DiasAteFechar:    janela.DaysUntil,
				TotalFaturaAtual: total,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return saida, nil
}

func uuidParaPgtype(u *uuid.UUID) pgtype.UUID {
	if u == nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *u, Valid: true}
}

func validarCartaoEntrada(in CartaoEntrada) error {
	if err := validarNomeCartao(in.Nome); err != nil {
		return err
	}
	if in.Bandeira != nil && utf8.RuneCountInString(*in.Bandeira) > 40 {
		return fmt.Errorf("%w: bandeira com mais de 40 caracteres", ErrCampoInvalido)
	}
	if err := validarLimiteCartao(in.LimiteCredito); err != nil {
		return err
	}
	if err := validarDiaCartao("fechamento", in.DiaFechamento); err != nil {
		return err
	}
	if err := validarDiaCartao("vencimento", in.DiaVencimento); err != nil {
		return err
	}
	return validarExtrasCartao(in.HolderName, in.ClosingAlertDays)
}

func validarCartaoEdicao(in CartaoEdicao) error {
	if in.Nome != nil {
		if err := validarNomeCartao(*in.Nome); err != nil {
			return err
		}
	}
	if in.Bandeira != nil && utf8.RuneCountInString(*in.Bandeira) > 40 {
		return fmt.Errorf("%w: bandeira com mais de 40 caracteres", ErrCampoInvalido)
	}
	if in.LimiteCredito != nil {
		if err := validarLimiteCartao(*in.LimiteCredito); err != nil {
			return err
		}
	}
	if in.DiaFechamento != nil {
		if err := validarDiaCartao("fechamento", *in.DiaFechamento); err != nil {
			return err
		}
	}
	if in.DiaVencimento != nil {
		if err := validarDiaCartao("vencimento", *in.DiaVencimento); err != nil {
			return err
		}
	}
	return validarExtrasCartao(in.HolderName, in.ClosingAlertDays)
}

// validarExtrasCartao valida portador e antecedência do alerta (R3/R4).
func validarExtrasCartao(portador *string, alerta *int) error {
	if portador != nil {
		n := utf8.RuneCountInString(strings.TrimSpace(*portador))
		if n < 1 || n > 80 {
			return fmt.Errorf("%w: portador deve ter de 1 a 80 caracteres", ErrCampoInvalido)
		}
	}
	if alerta != nil && (*alerta < 0 || *alerta > 15) {
		return fmt.Errorf("%w: antecedência do alerta deve estar entre 0 e 15 dias", ErrCampoInvalido)
	}
	return nil
}

func validarNomeCartao(nome string) error {
	n := utf8.RuneCountInString(nome)
	if n < 1 || n > 80 {
		return fmt.Errorf("%w: nome deve ter de 1 a 80 caracteres", ErrCampoInvalido)
	}
	return nil
}

func validarLimiteCartao(limite int64) error {
	if limite < 0 || limite > limiarJSSeguro {
		return fmt.Errorf("%w: limite fora de 0 a 2^53-1", ErrCampoInvalido)
	}
	return nil
}

func validarDiaCartao(qual string, dia int) error {
	if dia < 1 || dia > 31 {
		return fmt.Errorf("%w: dia de %s deve estar entre 1 e 31", ErrCampoInvalido, qual)
	}
	return nil
}
