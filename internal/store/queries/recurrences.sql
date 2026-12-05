-- Recorrências e suas ocorrências em app.transactions.
--
-- O filtro por usuário é do RLS; as FKs compostas garantem que conta, cartão e
-- categoria pertençam ao mesmo usuário.

-- name: CreateRecurrence :one
insert into app.recurrences
  (user_id, account_id, card_id, category_id, kind, amount, description, day_of_month, start_comp, end_comp)
values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
returning id, user_id, account_id, card_id, category_id, kind, amount, description,
          day_of_month, start_comp, end_comp, active, created_at, updated_at;

-- name: ListRecurrences :many
-- Paginação por cursor com ordem estável: (created_at desc, id desc).
select id, user_id, account_id, card_id, category_id, kind, amount, description,
       day_of_month, start_comp, end_comp, active, created_at, updated_at
from app.recurrences
where deleted_at is null
  and (
    sqlc.narg('cursor_criada')::timestamptz is null
    or (created_at, id) < (sqlc.narg('cursor_criada')::timestamptz, sqlc.narg('cursor_id')::uuid)
  )
order by created_at desc, id desc
limit sqlc.arg('limite');

-- name: GetRecurrence :one
select id, user_id, account_id, card_id, category_id, kind, amount, description,
       day_of_month, start_comp, end_comp, active, created_at, updated_at
from app.recurrences
where id = $1 and deleted_at is null;

-- name: GetRecurrenceForUpdate :one
-- Trava a linha da recorrência durante a geração de ocorrências.
select id, user_id, account_id, card_id, category_id, kind, amount, description,
       day_of_month, start_comp, end_comp, active, created_at, updated_at
from app.recurrences
where id = $1 and deleted_at is null
for update;

-- name: UpdateRecurrence :one
update app.recurrences
set amount       = coalesce(sqlc.narg('amount'), amount),
    category_id  = coalesce(sqlc.narg('category_id'), category_id),
    description  = coalesce(sqlc.narg('description'), description),
    day_of_month = coalesce(sqlc.narg('day_of_month'), day_of_month),
    end_comp     = coalesce(sqlc.narg('end_comp'), end_comp),
    active       = coalesce(sqlc.narg('active'), active),
    updated_at   = now()
where id = sqlc.arg('id') and deleted_at is null
returning id, user_id, account_id, card_id, category_id, kind, amount, description,
          day_of_month, start_comp, end_comp, active, created_at, updated_at;

-- name: SoftDeleteRecurrence :execrows
update app.recurrences
set deleted_at = now(), updated_at = now()
where id = $1 and deleted_at is null;

-- name: MaxCompetenciaRecorrencia :one
-- Última competência já gerada para esta recorrência.
-- Não filtra deleted_at: se uma ocorrência foi excluída logicamente, a retomada
-- continua depois dela sem regredir.
select coalesce(max(competencia), '')::text as ultima
from app.transactions
where recurrence_id = $1;

-- name: InsertRecurrenceOccurrence :execrows
-- Insere ocorrência planned; conflito no índice único vira 0 linhas afetadas.
insert into app.transactions
  (user_id, account_id, card_id, category_id, recurrence_id,
   kind, status, amount, description, occurred_on, competencia)
values ($1, $2, $3, $4, $5, $6, 'planned', $7, $8, $9, $10)
on conflict (user_id, recurrence_id, competencia) where recurrence_id is not null do nothing;

-- name: UpdateFuturePlannedOccurrences :execrows
-- Editar a regra atualiza apenas ocorrências planned; posted permanece intacto.
update app.transactions
set amount      = coalesce(sqlc.narg('amount'), amount),
    category_id = coalesce(sqlc.narg('category_id'), category_id),
    description = coalesce(sqlc.narg('description'), description),
    updated_at  = now()
where recurrence_id = sqlc.arg('recurrence_id')
  and status = 'planned'
  and deleted_at is null;

-- name: SoftDeleteFuturePlannedOccurrences :execrows
update app.transactions
set deleted_at = now(), updated_at = now()
where recurrence_id = $1
  and status = 'planned'
  and deleted_at is null;

-- name: GetRecurrenceOccurrenceForUpdate :one
select id, user_id, account_id, card_id, category_id, transfer_account_id,
       invoice_id, refund_of_id, recurrence_id, installment_plan_id,
       kind, status, amount, description, occurred_on, competencia,
       created_at, updated_at
from app.transactions
where recurrence_id = $1
  and competencia = $2
  and deleted_at is null
for update;

-- name: ConfirmRecurrenceOccurrence :one
update app.transactions
set status     = 'posted',
    updated_at = now()
where recurrence_id = $1
  and competencia = $2
  and deleted_at is null
returning id, user_id, account_id, card_id, category_id, transfer_account_id,
          invoice_id, refund_of_id, recurrence_id, installment_plan_id,
          kind, status, amount, description, occurred_on, competencia,
          created_at, updated_at;

-- name: CountOccurrencesByRecurrence :one
-- Ocorrências já geradas da série (teto TOTAL de 60, spec B07).
-- Conta também as excluídas logicamente: a exclusão não libera vaga do teto.
select count(*)::int as total
from app.transactions
where recurrence_id = $1;
