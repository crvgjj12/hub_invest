-- Contas e categorias.
--
-- Consultas parametrizadas; nada de interpolação de texto. O filtro por
-- usuário NÃO aparece aqui: quem filtra é a política de RLS, a partir de
-- `app.user_id`. Isso é intencional — se o filtro ficasse só no SQL, um bug
-- aqui vazaria dado; com RLS, o banco barra.

-- name: ListAccounts :many
-- Paginação por cursor, com ordem estável: (name, id). O cursor é o último
-- item da página anterior; `limite` nunca passa de 200 (validado na aplicação
-- e refletido no contrato).
select id, user_id, name, kind, institution, opening_balance, archived, created_at, updated_at
from app.accounts
where deleted_at is null
  and (
    sqlc.narg('cursor_name')::text is null
    or (name, id) > (sqlc.narg('cursor_name')::text, sqlc.narg('cursor_id')::uuid)
  )
  and (sqlc.narg('archived')::boolean is null or archived = sqlc.narg('archived')::boolean)
order by name, id
limit sqlc.arg('limite');

-- name: GetAccount :one
select id, user_id, name, kind, institution, opening_balance, archived, created_at, updated_at
from app.accounts
where id = $1 and deleted_at is null;

-- name: CreateAccount :one
insert into app.accounts (user_id, name, kind, institution, opening_balance)
values ($1, $2, $3, $4, $5)
returning id, user_id, name, kind, institution, opening_balance, archived, created_at, updated_at;

-- name: UpdateAccount :one
update app.accounts
set name = coalesce(sqlc.narg('name'), name),
    kind = coalesce(sqlc.narg('kind'), kind),
    institution = coalesce(sqlc.narg('institution'), institution),
    opening_balance = coalesce(sqlc.narg('opening_balance'), opening_balance),
    archived = coalesce(sqlc.narg('archived'), archived),
    updated_at = now()
where id = sqlc.arg('id') and deleted_at is null
returning id, user_id, name, kind, institution, opening_balance, archived, created_at, updated_at;

-- name: SoftDeleteAccount :execrows
update app.accounts
set deleted_at = now(), updated_at = now()
where id = $1 and deleted_at is null;
