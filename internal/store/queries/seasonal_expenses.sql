-- Despesas sazonais (IPTU, IPVA, matricula): HX3-05.
--
-- Como nas outras consultas, o filtro por usuario NAO aparece aqui: quem filtra
-- e a politica de RLS, a partir de `app.user_id`. Valores em centavos.

-- name: ListSeasonalExpenses :many
-- Paginacao por cursor (name, id), o mesmo par da ordem. Teto na aplicacao.
select id, name, category_id, amount, inicio, vencimento
from app.seasonal_expenses
where deleted_at is null
  and (
    sqlc.narg('cursor_name')::text is null
    or (name, id) > (sqlc.narg('cursor_name')::text, sqlc.narg('cursor_id')::uuid)
  )
order by name, id
limit sqlc.arg('limite');

-- name: GetSeasonalExpense :one
select id, name, category_id, amount, inicio, vencimento
from app.seasonal_expenses
where id = $1 and deleted_at is null;

-- name: CreateSeasonalExpense :one
insert into app.seasonal_expenses (user_id, name, category_id, amount, inicio, vencimento)
values ($1, $2, $3, $4, $5, $6)
returning id, name, category_id, amount, inicio, vencimento;

-- name: UpdateSeasonalExpense :one
update app.seasonal_expenses
set name        = coalesce(sqlc.narg('name'), name),
    category_id = coalesce(sqlc.narg('category_id'), category_id),
    amount      = coalesce(sqlc.narg('amount'), amount),
    inicio      = coalesce(sqlc.narg('inicio'), inicio),
    vencimento  = coalesce(sqlc.narg('vencimento'), vencimento),
    updated_at  = now()
where id = sqlc.arg('id') and deleted_at is null
returning id, name, category_id, amount, inicio, vencimento;

-- name: SoftDeleteSeasonalExpense :execrows
update app.seasonal_expenses
set deleted_at = now(), updated_at = now()
where id = $1 and deleted_at is null;
