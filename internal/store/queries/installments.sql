-- Parcelamentos: leitura do plano e cancelamento das parcelas ainda não pagas.
--
-- O filtro por usuário é do RLS. O plano em si é criado em catalog.sql
-- (CreateInstallmentPlan); aqui ficam só as operações de B09.

-- name: GetInstallmentPlan :one
select id, user_id, card_id, category_id, total, count, start_number, description, created_at, updated_at
from app.installment_plans
where id = $1 and deleted_at is null;

-- name: SoftDeleteInstallmentPlan :execrows
update app.installment_plans
set deleted_at = now(), updated_at = now()
where id = $1 and deleted_at is null;

-- name: SoftDeleteUnpaidInstallmentTransactions :execrows
-- Cancela só o que ainda está previsto. Parcela já paga (`posted`) é histórico
-- e fica: apagá-la mudaria o saldo e a fatura.
update app.transactions
set deleted_at = now(), updated_at = now()
where installment_plan_id = $1
  and status = 'planned'
  and deleted_at is null;

-- name: ListInstallmentTransactions :many
select id, user_id, account_id, card_id, category_id, transfer_account_id,
       invoice_id, refund_of_id, recurrence_id, installment_plan_id,
       kind, status, amount, description, occurred_on, competencia,
       created_at, updated_at
from app.transactions
where installment_plan_id = $1 and deleted_at is null
order by competencia, created_at, id;
