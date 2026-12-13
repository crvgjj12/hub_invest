-- 00021_importacao_legado.sql
--
-- H33 (HX12-07): a prévia da importação da planilha antiga precisa reconhecer
-- o item que já foi importado. O `item_hash` muda quando o valor muda, então
-- não serve de identidade; a identidade é `legacy_key` (impressão digital
-- técnica do item na planilha, sem dado legível).
--
-- Idempotente e reversível: coluna e índice com IF NOT EXISTS, down que não
-- apaga dado.

-- +goose Up
-- +goose StatementBegin
alter table app.imported_items add column if not exists legacy_key text;

-- ADD CONSTRAINT não tem IF NOT EXISTS: o bloco torna o reapply seguro.
alter table app.imported_items drop constraint if exists imported_items_legacy_key_len;
alter table app.imported_items
  add constraint imported_items_legacy_key_len
    check (legacy_key is null or length(legacy_key) = 64);

create unique index if not exists imported_items_legacy_uidx
  on app.imported_items (user_id, origem, legacy_key)
  where legacy_key is not null;

-- format passa a aceitar 'legacy'. Derruba qualquer CHECK que cite a coluna:
-- nome de constraint gerado pelo Postgres não é contrato.
do $$
declare c record;
begin
  for c in
    select conname
      from pg_constraint
     where conrelid = 'app.import_batches'::regclass
       and contype = 'c'
       and pg_get_constraintdef(oid) ilike '%format%'
  loop
    execute format('alter table app.import_batches drop constraint %I', c.conname);
  end loop;
end
$$;

alter table app.import_batches
  add constraint import_batches_format_check check (format in ('ofx', 'csv', 'legacy'));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Lote legacy no banco: apagar o suporte esconderia dado importado. Falha alto.
do $$
begin
  if exists (select 1 from app.import_batches where format = 'legacy') then
    raise exception 'existe lote de importacao legacy: desfaca a importacao antes de reverter a 00021';
  end if;
end
$$;

alter table app.import_batches drop constraint if exists import_batches_format_check;
alter table app.import_batches
  add constraint import_batches_format_check check (format in ('ofx', 'csv'));

drop index if exists app.imported_items_legacy_uidx;
alter table app.imported_items drop constraint if exists imported_items_legacy_key_len;
alter table app.imported_items drop column if exists legacy_key;
-- +goose StatementEnd
