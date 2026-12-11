-- Contas a pagar e receber (HX4).
--
-- Conta é uma transação `income`/`expense` sem cartão (R1 da HX4-00). O filtro
-- por usuário é do RLS: nenhuma consulta abaixo recebe `user_id`.

-- name: ListBillsByMonth :many
-- R1 + R3: contas com vencimento (`occurred_on`) entre o dia 1 e o último dia
-- da competência. Compra avulsa já `posted`, transferência e estorno nunca
-- entram; fatura de cartão entra pela ListInvoicesDueInMonth.
select id, kind, description, amount, occurred_on, status,
       scheduled_for, paid_on, category_id, recurrence_id,
       late_fee_bp, interest_month_bp, late_charges
from app.transactions
where deleted_at is null
  and card_id is null
  and kind in ('income', 'expense')
  and (status = 'planned' or recurrence_id is not null or paid_on is not null)
  and occurred_on >= (sqlc.arg('competencia')::text || '-01')::date
  and occurred_on < ((sqlc.arg('competencia')::text || '-01')::date + interval '1 month')
order by occurred_on, description, id;

-- name: ListInvoicesDueInMonth :many
-- R2/R3: faturas com `due_date` na competência e saldo (total - pago) > 0 ou
-- já pagas. `total`/`pago` replicam domain.InvoiceTotal/InvoicePaid: compras
-- menos estornos e transferências, só posted, por cartão e competência.
with totais as (
  select card_id, competencia,
         coalesce(sum(case when kind = 'expense' then amount
                           when kind = 'refund'  then -amount end), 0)::bigint as total,
         coalesce(sum(case when kind = 'transfer' then amount end), 0)::bigint as pago
  from app.transactions
  where deleted_at is null
    and status = 'posted'
    and card_id is not null
    and kind in ('expense', 'refund', 'transfer')
  group by card_id, competencia
)
select i.id, i.user_id, i.card_id, i.competencia, i.status, i.closing_date, i.due_date,
       coalesce(t.total, 0)::bigint as total,
       coalesce(t.pago, 0)::bigint as pago
from app.invoices i
left join totais t on t.card_id = i.card_id and t.competencia = i.competencia
where i.due_date >= (sqlc.arg('competencia')::text || '-01')::date
  and i.due_date < ((sqlc.arg('competencia')::text || '-01')::date + interval '1 month')
  and (i.status = 'paid' or coalesce(t.total, 0) - coalesce(t.pago, 0) > 0)
order by i.due_date, i.id;

-- name: GetBill :one
-- R6: estado e encargos configurados da conta que vai ser paga.
select id, kind, status, amount, occurred_on, paid_on, scheduled_for, card_id,
       late_fee_bp, interest_month_bp, late_charges
from app.transactions
where id = $1 and deleted_at is null;

-- name: PayBill :execrows
-- R6: só conta `planned` sem cartão vira `posted`. 0 linhas = corrida ou
-- tentativa inválida (o serviço traduz em 409).
update app.transactions
set status       = 'posted',
    paid_on      = sqlc.arg('paid_on'),
    amount       = sqlc.arg('amount'),
    late_charges = sqlc.arg('late_charges'),
    updated_at   = now()
where id = sqlc.arg('id')
  and status = 'planned'
  and card_id is null
  and deleted_at is null;

-- name: ScheduleBill :execrows
-- R7: só conta `planned` sem cartão. 0 linhas = não é agendável.
update app.transactions
set scheduled_for = sqlc.arg('scheduled_for'),
    updated_at    = now()
where id = sqlc.arg('id')
  and status = 'planned'
  and card_id is null
  and deleted_at is null;

-- name: UnscheduleBill :execrows
-- Idempotente: zera mesmo que já esteja nulo (0 ou 1 linha não é erro).
update app.transactions
set scheduled_for = null,
    updated_at    = now()
where id = sqlc.arg('id')
  and deleted_at is null
  and card_id is null;

-- name: SetBillCharges :execrows
-- R8: configurar encargos só tem efeito em conta ainda `planned`.
update app.transactions
set late_fee_bp       = sqlc.arg('late_fee_bp'),
    interest_month_bp = sqlc.arg('interest_month_bp'),
    updated_at        = now()
where id = sqlc.arg('id')
  and status = 'planned'
  and card_id is null
  and deleted_at is null;

-- name: SetRecurrenceCharges :execrows
update app.recurrences
set late_fee_bp       = sqlc.arg('late_fee_bp'),
    interest_month_bp = sqlc.arg('interest_month_bp'),
    updated_at        = now()
where id = sqlc.arg('id')
  and deleted_at is null;
