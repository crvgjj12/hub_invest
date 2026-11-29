-- Categorias, cartões, faturas, recorrências e parcelamentos.
--
-- Como em accounts.sql, o filtro por usuário NÃO aparece: quem filtra é a
-- política de RLS a partir de `app.user_id`.

-- name: ListCategories :many
select id, user_id, parent_id, name, kind, nature, color, created_at, updated_at
from app.categories
where deleted_at is null
order by name;

-- name: CreateCategory :one
insert into app.categories (user_id, parent_id, name, kind, nature, color)
values ($1, $2, $3, $4, $5, $6)
returning id, user_id, parent_id, name, kind, nature, color, created_at, updated_at;

-- name: ListCards :many
select id, user_id, payment_account_id, name, brand, credit_limit, closing_day, due_day, created_at, updated_at
from app.cards
where deleted_at is null
order by name;

-- name: CreateCard :one
insert into app.cards (user_id, payment_account_id, name, brand, credit_limit, closing_day, due_day)
values ($1, $2, $3, $4, $5, $6, $7)
returning id, user_id, payment_account_id, name, brand, credit_limit, closing_day, due_day, created_at, updated_at;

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
select id, user_id, card_id, competencia, status, closing_date, due_date, created_at, updated_at
from app.invoices
where card_id = $1
order by competencia desc;

-- name: ListRecurrences :many
select id, user_id, account_id, card_id, category_id, kind, amount, description,
       day_of_month, start_comp, end_comp, active, created_at, updated_at
from app.recurrences
where deleted_at is null
order by description;

-- name: CreateRecurrence :one
insert into app.recurrences
  (user_id, account_id, card_id, category_id, kind, amount, description, day_of_month, start_comp, end_comp)
values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
returning id, user_id, account_id, card_id, category_id, kind, amount, description,
          day_of_month, start_comp, end_comp, active, created_at, updated_at;

-- name: ListInstallmentPlans :many
select id, user_id, card_id, category_id, total, count, start_number, description, created_at, updated_at
from app.installment_plans
where deleted_at is null
order by created_at desc;

-- name: CreateInstallmentPlan :one
insert into app.installment_plans (user_id, card_id, category_id, total, count, start_number, description)
values ($1, $2, $3, $4, $5, $6, $7)
returning id, user_id, card_id, category_id, total, count, start_number, description, created_at, updated_at;
