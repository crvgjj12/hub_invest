-- Lancamentos+ (HX1-02): centros de custo, tags e a divisao da transacao.
--
-- Como nas outras consultas, o filtro por usuario NAO aparece aqui: quem
-- filtra e a politica de RLS, a partir de `app.user_id`.

-- name: ListCostCenters :many
-- R4: ativos, em ordem de nome (sem caixa).
select id, user_id, name, created_at, updated_at
from app.cost_centers
where deleted_at is null
order by lower(name), id;

-- name: CreateCostCenter :one
insert into app.cost_centers (user_id, name)
values (sqlc.arg('user_id'), sqlc.arg('name'))
returning id, user_id, name, created_at, updated_at;

-- name: UpdateCostCenter :one
update app.cost_centers
set name = sqlc.arg('name'), updated_at = now()
where id = sqlc.arg('id') and deleted_at is null
returning id, user_id, name, created_at, updated_at;

-- name: ArchiveCostCenter :execrows
-- DELETE do contrato e arquivamento, nao apagar: as transacoes antigas
-- continuam apontando para o centro.
update app.cost_centers
set deleted_at = now(), updated_at = now()
where id = $1 and deleted_at is null;

-- name: ListTags :many
-- R3: nomes ja normalizados; uma linha por tag normalizada do usuario.
select id, user_id, name, created_at
from app.tags
order by name;

-- name: EnsureTag :one
-- Cria a tag se ainda nao existir e devolve a linha (a mesma tag normalizada
-- e sempre a mesma linha). O upsert existe para o RETURNING; nao altera nada.
insert into app.tags (user_id, name)
values (sqlc.arg('user_id'), sqlc.arg('name'))
on conflict (user_id, name) do update set name = excluded.name
returning id, user_id, name, created_at;

-- name: DeleteTransactionTags :execrows
-- R3: a edicao substitui o conjunto inteiro. RLS limita ao usuario da sessao.
delete from app.transaction_tags
where transaction_id = $1;

-- name: InsertTransactionTag :exec
insert into app.transaction_tags (transaction_id, tag_id, user_id)
values (sqlc.arg('transaction_id'), sqlc.arg('tag_id'), sqlc.arg('user_id'))
on conflict (transaction_id, tag_id) do nothing;

-- name: ListTransactionTags :many
select t.id, t.user_id, t.name, t.created_at
from app.tags t
join app.transaction_tags tt on tt.tag_id = t.id
join app.transactions x on x.id = tt.transaction_id
where tt.transaction_id = $1
order by t.name;

-- name: DeleteTransactionSplits :execrows
-- R2: `splits` presente substitui a divisao; a soma com o total e regra do
-- servico (HX1-04), na mesma transacao de banco.
delete from app.transaction_splits
where transaction_id = $1;

-- name: InsertTransactionSplit :exec
insert into app.transaction_splits (transaction_id, user_id, category_id, amount)
values (sqlc.arg('transaction_id'), sqlc.arg('user_id'),
        sqlc.arg('category_id'), sqlc.arg('amount'));

-- name: ListTransactionSplits :many
select id, transaction_id, user_id, category_id, amount, created_at
from app.transaction_splits
where transaction_id = $1
order by amount desc, category_id;

-- name: SetTransactionLancamentos :execrows
-- Campos do lancamentos+ (R1/R4/R5) em uma consulta so. Substitui os tres
-- sempre; o servico passa os valores atuais dos que nao mudaram. `notes` vazio
-- e nulo; `necessity` e `cost_center_id` aceitam nulo (limpar).
update app.transactions
set notes          = sqlc.narg('notes'),
    necessity      = sqlc.narg('necessity'),
    cost_center_id = sqlc.narg('cost_center_id'),
    updated_at     = now()
where id = sqlc.arg('id') and deleted_at is null;

-- name: GetActiveCostCenter :one
select id from app.cost_centers where id = $1 and deleted_at is null;

-- name: ClearTransactionCategory :execrows
update app.transactions set category_id = null, updated_at = now()
where id = $1 and deleted_at is null;

-- name: ListLancamentoCampos :many
select id, notes, necessity, cost_center_id from app.transactions
where id = any(sqlc.arg('ids')::uuid[]);

-- name: ListTagsDeLancamentos :many
select tt.transaction_id, t.id, t.name
from app.transaction_tags tt join app.tags t on t.id = tt.tag_id
where tt.transaction_id = any(sqlc.arg('ids')::uuid[])
order by tt.transaction_id, t.name;

-- name: ListSplitsDeLancamentos :many
select transaction_id, category_id, amount from app.transaction_splits
where transaction_id = any(sqlc.arg('ids')::uuid[])
order by transaction_id, amount desc, category_id;
