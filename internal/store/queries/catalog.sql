-- Categorias, cartões, faturas, recorrências e parcelamentos.
--
-- Como em accounts.sql, o filtro por usuário NÃO aparece: quem filtra é a
-- política de RLS a partir de `app.user_id`.

-- name: ListCategories :many
-- Paginação por cursor: `cursor` é o (name, id) do último item da página
-- anterior. Ordena por nome e usa id como desempate, para a ordem ser estável
-- mesmo com nomes repetidos.
select id, user_id, parent_id, name, kind, nature, color, created_at, updated_at
from app.categories
where deleted_at is null
  and (
    sqlc.narg('cursor_name')::text is null
    or (name, id) > (sqlc.narg('cursor_name')::text, sqlc.narg('cursor_id')::uuid)
  )
  and (sqlc.narg('kind')::text is null or kind = sqlc.narg('kind')::text)
  and (sqlc.narg('parent_id')::uuid is null or parent_id = sqlc.narg('parent_id')::uuid)
order by name, id
limit sqlc.arg('limite');

-- name: GetCategory :one
select id, user_id, parent_id, name, kind, nature, color, created_at, updated_at
from app.categories
where id = $1 and deleted_at is null;

-- name: CreateCategory :one
insert into app.categories (user_id, parent_id, name, kind, nature, color)
values ($1, $2, $3, $4, $5, $6)
returning id, user_id, parent_id, name, kind, nature, color, created_at, updated_at;

-- name: UpdateCategory :one
update app.categories
set name = coalesce(sqlc.narg('name'), name),
    kind = coalesce(sqlc.narg('kind'), kind),
    nature = coalesce(sqlc.narg('nature'), nature),
    color = coalesce(sqlc.narg('color'), color),
    parent_id = case when sqlc.narg('limpar_pai')::boolean then null
                     else coalesce(sqlc.narg('parent_id'), parent_id) end,
    updated_at = now()
where id = sqlc.arg('id') and deleted_at is null
returning id, user_id, parent_id, name, kind, nature, color, created_at, updated_at;

-- name: SoftDeleteCategory :execrows
update app.categories
set deleted_at = now(), updated_at = now()
where id = $1 and deleted_at is null;

-- name: ContarFilhasDaCategoria :one
-- Uma categoria com filha ativa não pode ser excluída: a filha ficaria órfã
-- de pai visível, e o relatório por categoria quebraria.
select count(*)
from app.categories
where parent_id = $1 and deleted_at is null;

-- name: CategoryTemCiclo :one
-- Evita ciclo ao definir pai: sobe a cadeia a partir do NOVO pai e vê se
-- encontra a própria categoria. Se o novo pai for descendente dela, a cadeia
-- passa por ela e o ciclo está formado (A->B->A).
--
-- A direção importa: subir a partir da filha não detectaria nada, porque o
-- vínculo novo ainda não existe no banco neste momento.
with recursive ascendentes as (
  select c.id, c.parent_id from app.categories c where c.id = sqlc.arg('novo_pai')::uuid
  union all
  select p.id, p.parent_id
  from app.categories p
  join ascendentes on p.id = ascendentes.parent_id
)
select exists (select 1 from ascendentes where ascendentes.id = sqlc.arg('filha')::uuid);

-- name: ListCards :many
-- Paginação por cursor, com ordem estável: (name, id). `limite` nunca passa
-- de 200 (validado na aplicação).
select id, user_id, payment_account_id, name, brand, credit_limit, closing_day, due_day, created_at, updated_at
from app.cards
where deleted_at is null
  and (
    sqlc.narg('cursor_name')::text is null
    or (name, id) > (sqlc.narg('cursor_name')::text, sqlc.narg('cursor_id')::uuid)
  )
order by name, id
limit sqlc.arg('limite');

-- name: CreateCard :one
insert into app.cards (user_id, payment_account_id, name, brand, credit_limit, closing_day, due_day)
values ($1, $2, $3, $4, $5, $6, $7)
returning id, user_id, payment_account_id, name, brand, credit_limit, closing_day, due_day, created_at, updated_at;

-- name: GetCard :one
select id, user_id, payment_account_id, name, brand, credit_limit, closing_day, due_day, created_at, updated_at
from app.cards
where id = $1 and deleted_at is null;

-- name: UpdateCard :one
-- Campos nulos não mudam. `limpar_conta` é o único jeito de desvincular a
-- conta de pagamento: null no corpo significa "não mexer" (contrato PATCH).
update app.cards
set name = coalesce(sqlc.narg('name'), name),
    brand = coalesce(sqlc.narg('brand'), brand),
    credit_limit = coalesce(sqlc.narg('credit_limit'), credit_limit),
    closing_day = coalesce(sqlc.narg('closing_day'), closing_day),
    due_day = coalesce(sqlc.narg('due_day'), due_day),
    payment_account_id = case
      when sqlc.arg('limpar_conta')::boolean then null
      else coalesce(sqlc.narg('payment_account_id'), payment_account_id)
    end,
    updated_at = now()
where id = sqlc.arg('id') and deleted_at is null
returning id, user_id, payment_account_id, name, brand, credit_limit, closing_day, due_day, created_at, updated_at;

-- name: SoftDeleteCard :execrows
update app.cards
set deleted_at = now(), updated_at = now()
where id = $1 and deleted_at is null;

-- name: GetInvoice :one
select id, user_id, card_id, competencia, status, closing_date, due_date, created_at, updated_at
from app.invoices
where card_id = $1 and competencia = $2;

-- name: UpsertInvoice :one
insert into app.invoices (user_id, card_id, competencia, closing_date, due_date)
values ($1, $2, $3, $4, $5)
on conflict (card_id, competencia, user_id) do update
set closing_date = excluded.closing_date,
    due_date = excluded.due_date,
    updated_at = now()
returning id, user_id, card_id, competencia, status, closing_date, due_date, created_at, updated_at;

-- name: ListInvoicesByCard :many
-- Cursor (competencia, id) descendente; limite e filtro opcional de status.
select id, user_id, card_id, competencia, status, closing_date, due_date, created_at, updated_at
from app.invoices
where card_id = sqlc.arg('card_id')
  and (
    sqlc.narg('cursor_competencia')::text is null
    or (competencia, id) < (sqlc.narg('cursor_competencia')::text, sqlc.narg('cursor_id')::uuid)
  )
  and (sqlc.narg('status')::text is null or status = sqlc.narg('status')::text)
order by competencia desc, id desc
limit sqlc.arg('limite');

-- name: GetInvoiceForUpdate :one
-- Igual a GetInvoice, mas trava a linha até o fim da transação: serializa
-- pagamentos simultâneos da mesma fatura (ADR-003).
select id, user_id, card_id, competencia, status, closing_date, due_date, created_at, updated_at
from app.invoices
where card_id = $1 and competencia = $2
for update;

-- name: UpdateInvoiceStatus :exec
update app.invoices
set status = $2, updated_at = now()
where id = $1 and status <> $2;

-- name: ListCardTransactions :many
-- Lançamentos não excluídos dos cartões informados, inclusive os pagamentos de
-- fatura (transfer com card_id). Base do total, do pago e do limite.
select id, account_id, card_id, invoice_id, kind, status, amount, competencia
from app.transactions
where deleted_at is null
  and card_id = any(sqlc.arg('card_ids')::uuid[]);

-- name: CreateInvoicePayment :one
-- Pagamento de fatura: transfer conta -> cartão, forma (b) do ADR-003.
insert into app.transactions
  (user_id, account_id, card_id, invoice_id, kind, status, amount, description, occurred_on, competencia)
values ($1, $2, $3, $4, 'transfer', 'posted', $5, $6, $7, $8)
returning id, account_id, card_id, invoice_id, kind, status, amount, competencia;

-- Recorrências: ver recorrencias.sql.

-- name: ListInstallmentPlans :many
select id, user_id, card_id, category_id, total, count, start_number, description, created_at, updated_at
from app.installment_plans
where deleted_at is null
order by created_at desc;

-- name: CreateInstallmentPlan :one
insert into app.installment_plans (user_id, card_id, category_id, total, count, start_number, description)
values ($1, $2, $3, $4, $5, $6, $7)
returning id, user_id, card_id, category_id, total, count, start_number, description, created_at, updated_at;