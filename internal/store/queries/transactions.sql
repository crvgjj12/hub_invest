-- Transações.
--
-- O filtro por usuário é do RLS. Os filtros abaixo são de negócio (competência,
-- conta, cartão, categoria, status) e todos opcionais.

-- name: ListTransactions :many
-- Paginação por cursor, com ordem estável: (occurred_on desc, created_at desc,
-- id desc). O id desempata transações do mesmo instante, que é comum quando
-- várias são criadas na mesma requisição de importação.
select id, user_id, account_id, card_id, category_id, transfer_account_id,
       invoice_id, refund_of_id, recurrence_id, installment_plan_id,
       kind, status, amount, description, occurred_on, competencia,
       created_at, updated_at
from app.transactions
where deleted_at is null
  and (
    sqlc.narg('cursor_data')::date is null
    or (occurred_on, created_at, id) <
       (sqlc.narg('cursor_data')::date, sqlc.narg('cursor_criada')::timestamptz, sqlc.narg('cursor_id')::uuid)
  )
  and (sqlc.narg('competencia')::text is null or competencia = sqlc.narg('competencia')::text)
  and (sqlc.narg('account_id')::uuid is null or account_id = sqlc.narg('account_id')::uuid)
  and (sqlc.narg('card_id')::uuid is null or card_id = sqlc.narg('card_id')::uuid)
  and (sqlc.narg('category_id')::uuid is null or category_id = sqlc.narg('category_id')::uuid)
  and (sqlc.narg('status')::text is null or status = sqlc.narg('status')::text)
  and (sqlc.narg('kind')::text is null or kind = sqlc.narg('kind')::text)
order by occurred_on desc, created_at desc, id desc
limit sqlc.arg('limite');

-- name: GetTransaction :one
select id, user_id, account_id, card_id, category_id, transfer_account_id,
       invoice_id, refund_of_id, recurrence_id, installment_plan_id,
       kind, status, amount, description, occurred_on, competencia,
       created_at, updated_at
from app.transactions
where id = $1 and deleted_at is null;

-- name: CreateTransaction :one
insert into app.transactions
  (user_id, account_id, card_id, category_id, transfer_account_id,
   invoice_id, refund_of_id, recurrence_id, installment_plan_id,
   kind, status, amount, description, occurred_on, competencia)
values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
returning id, user_id, account_id, card_id, category_id, transfer_account_id,
          invoice_id, refund_of_id, recurrence_id, installment_plan_id,
          kind, status, amount, description, occurred_on, competencia,
          created_at, updated_at;

-- name: SoftDeleteTransaction :execrows
update app.transactions
set deleted_at = now(), updated_at = now()
where id = $1 and deleted_at is null;

-- name: SumByCompetencia :many
-- Total por tipo numa competência. Uma consulta só: o dashboard não faz uma
-- consulta por categoria.
select kind, coalesce(sum(amount), 0)::bigint as total
from app.transactions
where deleted_at is null
  and competencia = $1
  and status = $2
group by kind;

-- name: SumByCategoryCompetencia :many
select u.category_id, coalesce(sum(u.amount), 0)::bigint as total
from (
  select t.category_id, t.amount
  from app.transactions t
  where t.deleted_at is null
    and t.competencia = $1
    and t.status = $2
    and t.kind = 'expense'
    and t.category_id is not null
  union all
  select s.category_id, s.amount
  from app.transactions t
  join app.transaction_splits s
    on s.transaction_id = t.id and s.user_id = t.user_id
  where t.deleted_at is null
    and t.competencia = $1
    and t.status = $2
    and t.kind = 'expense'
) u
group by u.category_id;

-- name: CardUsage :many
-- Limite usado por cartão: compras menos estornos, tudo que não foi pago,
-- inclusive parcelas futuras. O estorno libera limite, então subtrai.
select card_id,
       coalesce(sum(case when kind = 'refund' then -amount else amount end), 0)::bigint as usado
from app.transactions
where deleted_at is null
  and card_id is not null
  and kind in ('expense', 'refund')
group by card_id;

-- name: AccountBalance :one
-- Saldo da conta calculado das transacoes efetivadas. Receita soma, despesa
-- subtrai, estorno soma; transferencia sai da origem e entra no destino.
-- Nunca gravado em coluna: saldo em coluna vira duas verdades.
select coalesce(sum(
  case
    when kind = 'income'  then amount
    when kind = 'refund'  then amount
    when kind = 'expense' then -amount
    when kind = 'transfer' and account_id = $1 then -amount
    when kind = 'transfer' and transfer_account_id = $1 then amount
    else 0
  end
), 0)::bigint as saldo
from app.transactions
where deleted_at is null
  and status = 'posted'
  and (account_id = $1 or transfer_account_id = $1);

-- name: SomaEstornos :one
-- Quanto ja foi estornado de uma transacao. Usado para impedir que a soma dos
-- estornos passe do valor original.
select coalesce(sum(amount), 0)::bigint as total
from app.transactions
where deleted_at is null
  and kind = 'refund'
  and refund_of_id = $1;

-- name: UpdateTransaction :one
update app.transactions
set amount = coalesce(sqlc.narg('amount'), amount),
    occurred_on = coalesce(sqlc.narg('occurred_on'), occurred_on),
    competencia = coalesce(sqlc.narg('competencia'), competencia),
    status = coalesce(sqlc.narg('status'), status),
    description = coalesce(sqlc.narg('description'), description),
    category_id = coalesce(sqlc.narg('category_id'), category_id),
    updated_at = now()
where id = sqlc.arg('id') and deleted_at is null
returning id, user_id, account_id, card_id, category_id, transfer_account_id,
          invoice_id, refund_of_id, recurrence_id, installment_plan_id,
          kind, status, amount, description, occurred_on, competencia,
          created_at, updated_at;

-- name: GetTransactionForUpdate :one
-- Le a transacao e trava a linha ate o fim da transacao.
--
-- Usado so na criacao de estorno: sem a trava, dois estornos simultaneos leem
-- o mesmo "ja estornado" e a soma passa do original. A trava serializa quem
-- estorna a mesma transacao, e o segundo espera e le o valor atualizado.
select id, user_id, account_id, card_id, category_id, transfer_account_id,
       invoice_id, refund_of_id, recurrence_id, installment_plan_id,
       kind, status, amount, description, occurred_on, competencia,
       created_at, updated_at
from app.transactions
where id = $1 and deleted_at is null
for update;

-- name: ListDuplicateCandidates :many
-- R6: candidatas a duplicata: mesmo tipo, mesmo valor e mesma conta/cartao,
-- com data a ate 1 dia. A descricao decide o resto no dominio.
select id, user_id, account_id, card_id, category_id, transfer_account_id,
       invoice_id, refund_of_id, recurrence_id, installment_plan_id,
       kind, status, amount, description, occurred_on, competencia,
       created_at, updated_at
from app.transactions
where deleted_at is null
  and kind = sqlc.arg('kind')
  and amount = sqlc.arg('amount')
  and occurred_on between sqlc.arg('de')::date and sqlc.arg('ate')::date
  and (
    (sqlc.narg('account_id')::uuid is not null and account_id = sqlc.narg('account_id')::uuid)
    or (sqlc.narg('card_id')::uuid is not null and card_id = sqlc.narg('card_id')::uuid)
  )
order by occurred_on desc, id
limit 50;
