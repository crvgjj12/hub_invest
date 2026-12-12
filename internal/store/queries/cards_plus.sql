-- Cartoes+ (HX5-02): adicionais, alerta de fechamento e leitura consolidada.
-- O filtro por usuario continua sendo do RLS, como em catalog.sql.

-- name: ListChildCards :many
select id, user_id, payment_account_id, parent_card_id, name, holder_name,
       brand, credit_limit, closing_day, due_day, closing_alert_days,
       created_at, updated_at
from app.cards
where parent_card_id = sqlc.arg('parent_card_id')
  and deleted_at is null
order by name, id;

-- name: CountActiveChildCards :one
select count(*)
from app.cards
where parent_card_id = $1
  and deleted_at is null;

-- name: UpdateChildCardsScheduleFromParent :execrows
-- Fechamento, vencimento e conta de pagamento sao do titular: quando ele muda,
-- os adicionais acompanham na mesma transacao.
update app.cards c
set closing_day = p.closing_day,
    due_day = p.due_day,
    payment_account_id = p.payment_account_id,
    updated_at = now()
from app.cards p
where c.parent_card_id = p.id
  and p.id = sqlc.arg('parent_card_id')
  and c.deleted_at is null;

-- name: ListParentCardsWithAlert :many
-- Titulares ativos com alerta ligado. O servico calcula a proxima data de
-- fechamento a partir do `asOf` e do `closing_day` (mesma regra da HX5-01).
select id, user_id, name, closing_day, due_day, closing_alert_days
from app.cards
where parent_card_id is null
  and deleted_at is null
  and closing_alert_days > 0
order by closing_day, id;

-- name: ListCardsTransactionsByParentOrSelf :many
-- Le a fatura consolidada: transacoes do titular e dos adicionais dele.
select t.id, t.user_id, t.account_id, t.card_id, t.category_id,
       t.transfer_account_id, t.invoice_id, t.refund_of_id, t.recurrence_id,
       t.installment_plan_id, t.kind, t.status, t.amount, t.description,
       t.occurred_on, t.competencia, t.created_at, t.updated_at
from app.transactions t
where t.deleted_at is null
  and t.card_id in (
    select c.id
    from app.cards c
    where c.id = sqlc.arg('card_id')
       or c.parent_card_id = sqlc.arg('card_id')
  )
order by t.occurred_on desc, t.created_at desc, t.id desc
limit sqlc.arg('limite');
