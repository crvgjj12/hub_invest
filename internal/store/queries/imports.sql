-- Extratos OFX/CSV: lotes de importacao e perfis de CSV (HX12).
--
-- Como nas outras consultas, o filtro por usuario NAO aparece aqui: quem filtra
-- e a politica de RLS, a partir de `app.user_id`.

-- name: CreateImportBatch :one
insert into app.import_batches
       (user_id, target_kind, account_id, card_id, format, file_name,
        period_start, period_end, imported_count, skipped_count)
values (sqlc.arg('user_id'),
        sqlc.arg('target_kind'),
        sqlc.narg('account_id')::uuid,
        sqlc.narg('card_id')::uuid,
        sqlc.arg('format'),
        sqlc.narg('file_name'),
        sqlc.narg('period_start')::date,
        sqlc.narg('period_end')::date,
        sqlc.arg('imported_count'),
        sqlc.arg('skipped_count'))
returning id, user_id, target_kind, account_id, card_id, format, file_name,
          period_start, period_end, imported_count, skipped_count, undone_at, created_at;

-- name: GetImportBatch :one
select id, user_id, target_kind, account_id, card_id, format, file_name,
       period_start, period_end, imported_count, skipped_count, undone_at, created_at
from app.import_batches
where id = $1;

-- name: ListImportBatches :many
-- Historico, mais novo primeiro. `incluir_desfeitos` falso esconde lotes
-- desfeitos (o historico normal mostra todos). O cursor carrega
-- (created_at, id): dois lotes podem ser criados no mesmo instante.
select id, user_id, target_kind, account_id, card_id, format, file_name,
       period_start, period_end, imported_count, skipped_count, undone_at, created_at
from app.import_batches
where (sqlc.arg('incluir_desfeitos')::boolean or undone_at is null)
  and (
    sqlc.narg('cursor_criada')::timestamptz is null
    or (created_at, id) < (sqlc.narg('cursor_criada')::timestamptz, sqlc.narg('cursor_id')::uuid)
  )
order by created_at desc, id desc
limit sqlc.arg('limite');

-- name: UndoImportBatch :execrows
-- Desfazer e idempotente: so marca o lote ainda nao desfeito.
update app.import_batches
set undone_at = now()
where id = $1 and undone_at is null;

-- name: DeleteImportedItemsOfBatch :execrows
-- Apaga o resultado do lote; a policy de delete do hub_app so aceita item com
-- batch_id do proprio usuario.
delete from app.imported_items
where batch_id = $1;

-- name: InsertImportedItem :one
-- ON CONFLICT: reimportar o mesmo item nao duplica, so devolve zero linhas.
insert into app.imported_items (user_id, origem, item_hash, transaction_id, batch_id)
values (sqlc.arg('user_id'),
        sqlc.arg('origem'),
        sqlc.arg('item_hash'),
        sqlc.narg('transaction_id')::uuid,
        sqlc.arg('batch_id'))
on conflict (user_id, origem, item_hash) do nothing
returning id, user_id, origem, item_hash, transaction_id, batch_id, created_at;

-- name: ListImportedItemsOfBatch :many
select id, user_id, origem, item_hash, transaction_id, batch_id, created_at
from app.imported_items
where batch_id = $1
order by created_at, id;

-- name: ListLegacyImportedItems :many
-- Prévia da planilha antiga (H33): uma consulta para a lista de chaves do
-- usuário, não uma por item. Quem filtra por usuário é a RLS.
select origem, legacy_key, item_hash
from app.imported_items
where legacy_key = any(sqlc.arg('legacy_keys')::text[]);

-- name: ExistemImportedItems :many
-- Dedupe da previa: uma consulta para o lote de hashes, nao uma por linha.
select item_hash
from app.imported_items
where origem = sqlc.arg('origem')
  and item_hash = any(sqlc.arg('hashes')::text[]);

-- name: ExisteManualParecido :one
-- Aviso nao bloqueante (R5): lancamento manual (sem item importado) no mesmo
-- alvo, mesmo valor e data a +-2 dias.
select exists (
  select 1
  from app.transactions t
  where t.deleted_at is null
    and t.amount = sqlc.arg('valor')
    and abs(t.occurred_on - sqlc.arg('data')::date) <= 2
    and (
      (sqlc.arg('account_id')::uuid is not null and t.account_id = sqlc.arg('account_id')::uuid)
      or (sqlc.arg('card_id')::uuid is not null and t.card_id = sqlc.arg('card_id')::uuid)
    )
    and not exists (
      select 1 from app.imported_items i where i.transaction_id = t.id
    )
);

-- name: SetImportedItemTransacao :execrows
-- O item nasce sem transacao para o ON CONFLICT decidir antes de qualquer
-- insert; so quem ganhou a corrida cria a transacao e liga aqui.
update app.imported_items
set transaction_id = sqlc.arg('transaction_id')
where id = sqlc.arg('id') and batch_id = sqlc.arg('batch_id');

-- name: UpdateImportBatchCounts :execrows
update app.import_batches
set imported_count = sqlc.arg('imported_count'),
    skipped_count  = sqlc.arg('skipped_count'),
    period_start   = sqlc.narg('period_start')::date,
    period_end     = sqlc.narg('period_end')::date
where id = sqlc.arg('id') and undone_at is null;

-- name: SoftDeleteTransactionsOfBatch :execrows
-- Desfazer o lote apaga so as transacoes que o proprio lote criou.
update app.transactions
set deleted_at = now(), updated_at = now()
where deleted_at is null
  and id in (
    select i.transaction_id
    from app.imported_items i
    where i.batch_id = sqlc.arg('batch_id') and i.transaction_id is not null
  );

-- name: CreateImportProfile :one
insert into app.import_profiles
       (user_id, name, delimiter, encoding, date_format, decimal_sep,
        date_nome, desc_nome, amount_nome, debit_nome, credit_nome,
        kind_nome, fitid_nome, skip_rows)
values (sqlc.arg('user_id'),
        sqlc.arg('name'),
        sqlc.arg('delimiter'),
        sqlc.arg('encoding'),
        sqlc.narg('date_format'),
        sqlc.arg('decimal_sep'),
        sqlc.narg('date_nome'),
        sqlc.narg('desc_nome'),
        sqlc.narg('amount_nome'),
        sqlc.narg('debit_nome'),
        sqlc.narg('credit_nome'),
        sqlc.narg('kind_nome'),
        sqlc.narg('fitid_nome'),
        sqlc.arg('skip_rows'))
returning id, user_id, name, delimiter, encoding, date_format, decimal_sep,
          date_nome, desc_nome, amount_nome, debit_nome, credit_nome,
          kind_nome, fitid_nome, skip_rows,
          created_at, updated_at;

-- name: ListImportProfiles :many
select id, user_id, name, delimiter, encoding, date_format, decimal_sep,
       date_nome, desc_nome, amount_nome, debit_nome, credit_nome,
       kind_nome, fitid_nome, skip_rows,
       created_at, updated_at
from app.import_profiles
where deleted_at is null
order by name, id;

-- name: GetImportProfile :one
select id, user_id, name, delimiter, encoding, date_format, decimal_sep,
       date_nome, desc_nome, amount_nome, debit_nome, credit_nome,
       kind_nome, fitid_nome, skip_rows,
       created_at, updated_at
from app.import_profiles
where id = $1 and deleted_at is null;

-- name: UpdateImportProfile :one
-- PATCH: narg nulo preserva o campo.
update app.import_profiles
set name        = coalesce(sqlc.narg('name'), name),
    delimiter   = coalesce(sqlc.narg('delimiter'), delimiter),
    encoding    = coalesce(sqlc.narg('encoding'), encoding),
    date_format = coalesce(sqlc.narg('date_format'), date_format),
    decimal_sep = coalesce(sqlc.narg('decimal_sep'), decimal_sep),
    date_nome    = coalesce(sqlc.narg('date_nome'), date_nome),
    desc_nome    = coalesce(sqlc.narg('desc_nome'), desc_nome),
    amount_nome  = coalesce(sqlc.narg('amount_nome'), amount_nome),
    debit_nome   = coalesce(sqlc.narg('debit_nome'), debit_nome),
    credit_nome  = coalesce(sqlc.narg('credit_nome'), credit_nome),
    kind_nome    = coalesce(sqlc.narg('kind_nome'), kind_nome),
    fitid_nome   = coalesce(sqlc.narg('fitid_nome'), fitid_nome),
    skip_rows   = coalesce(sqlc.narg('skip_rows')::int, skip_rows),
    updated_at  = now()
where id = sqlc.arg('id') and deleted_at is null
returning id, user_id, name, delimiter, encoding, date_format, decimal_sep,
          date_nome, desc_nome, amount_nome, debit_nome, credit_nome,
          kind_nome, fitid_nome, skip_rows,
          created_at, updated_at;

-- name: SoftDeleteImportProfile :execrows
update app.import_profiles
set deleted_at = now(), updated_at = now()
where id = $1 and deleted_at is null;
