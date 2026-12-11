-- 00015_extratos_historico.sql
--
-- HX12-01: importacao de extratos OFX/CSV. Cria app.import_batches (um lote
-- por arquivo importado, com o alvo e a contagem do que entrou) e
-- app.import_profiles (mapeamento de colunas do CSV, salvo pelo usuario),
-- amplia app.imported_items.origem para 'ofx'/'csv' com batch_id e inclui as
-- tabelas novas na exclusao LGPD (padrao 00009/00012/00014).
--
-- O conteudo bruto do arquivo NUNCA e guardado: so o resultado (imported_items)
-- e o resumo do lote. Desfazer um lote e um UPDATE em undone_at, seguido do
-- DELETE dos itens do lote (a unica janela de delete fisico de imported_items).
-- imported_profiles apaga por soft delete (deleted_at), como o resto.

-- +goose Up
-- +goose StatementBegin

-- 1) imported_items.origem passa a aceitar ofx/csv (o CHECK da 00007 listava
--    so as origens do HTML antigo). Derruba qualquer CHECK que cite origem e
--    recria com a lista nova, sem depender do nome gerado pelo Postgres.
do $$
declare
  c text;
begin
  for c in
    select conname
    from pg_catalog.pg_constraint
    where conrelid = 'app.imported_items'::regclass
      and contype = 'c'
      and pg_get_constraintdef(oid) like '%origem%'
  loop
    execute format('alter table app.imported_items drop constraint %I', c);
  end loop;
end
$$;

alter table app.imported_items
  add constraint imported_items_origem_check check (origem in
    ('salary','fixos','geral','inter','mp','fuel','market','naofixos','ofx','csv'));

-- 2) Lote de importacao. O alvo (conta ou cartao) e do mesmo usuario por FK
--    composta, e o CHECK garante exatamente um dos dois.
create table if not exists app.import_batches (
  id             uuid        not null default gen_random_uuid(),
  user_id        uuid        not null,
  target_kind    text        not null check (target_kind in ('account', 'card')),
  account_id     uuid,
  card_id        uuid,
  format         text        not null check (format in ('ofx', 'csv')),
  file_name      text        check (file_name is null or length(file_name) <= 160),
  period_start   date,
  period_end     date,
  imported_count integer     not null default 0 check (imported_count >= 0),
  skipped_count  integer     not null default 0 check (skipped_count >= 0),
  undone_at      timestamptz,
  created_at     timestamptz not null default now(),
  primary key (id),
  unique (id, user_id),
  constraint import_batches_alvo_coerente check (
    (target_kind = 'account' and account_id is not null and card_id is null)
    or (target_kind = 'card' and card_id is not null and account_id is null)),
  constraint import_batches_periodo check (
    period_start is null or period_end is null or period_start <= period_end),
  constraint import_batches_account_same_user
    foreign key (account_id, user_id) references app.accounts (id, user_id),
  constraint import_batches_card_same_user
    foreign key (card_id, user_id) references app.cards (id, user_id)
);

create index if not exists import_batches_user_idx
  on app.import_batches (user_id, created_at desc);

-- 3) Perfil de CSV salvo pelo usuario (delimitador, codificacao, colunas).
create table if not exists app.import_profiles (
  id          uuid        not null default gen_random_uuid(),
  user_id     uuid        not null,
  name        text        not null check (length(btrim(name)) between 1 and 80),
  delimiter   text        not null check (delimiter in (',', ';', E'\t')),
  encoding    text        not null check (encoding in ('utf-8', 'iso-8859-1')),
  date_format text        check (date_format is null or length(date_format) <= 40),
  decimal_sep text        not null check (decimal_sep in ('.', ',')),
  -- D115: a coluna do CSV e identificada pelo NOME do cabecalho, nao pelo
  -- indice: planilhas BR e US reordenam colunas e o mesmo perfil precisa valer
  -- para as duas. Limite de 40 alinha com o contrato da API.
  date_nome   text        check (date_nome is null or length(date_nome) <= 40),
  desc_nome   text        check (desc_nome is null or length(desc_nome) <= 40),
  amount_nome text        check (amount_nome is null or length(amount_nome) <= 40),
  debit_nome  text        check (debit_nome is null or length(debit_nome) <= 40),
  credit_nome text        check (credit_nome is null or length(credit_nome) <= 40),
  skip_rows   integer     not null default 1 check (skip_rows between 0 and 63),
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  deleted_at  timestamptz,
  primary key (id),
  unique (id, user_id)
);

create index if not exists import_profiles_user_idx
  on app.import_profiles (user_id) where deleted_at is null;

-- 4) imported_items ganha o lote de origem. Itens do HTML antigo ficam com
--    batch_id nulo; so itens de extrato podem ser desfeitos.
alter table app.imported_items
  add column if not exists batch_id uuid;

-- ADD CONSTRAINT nao tem IF NOT EXISTS; o bloco torna o reapply da migration
-- seguro nos testes que reaplicam um intervalo de versoes.
do $$
begin
  if not exists (
    select 1 from pg_catalog.pg_constraint
    where conname = 'imported_items_batch_same_user'
      and conrelid = 'app.imported_items'::regclass
  ) then
    alter table app.imported_items
      add constraint imported_items_batch_same_user
      foreign key (batch_id, user_id) references app.import_batches (id, user_id);
  end if;
end
$$;

create index if not exists imported_items_batch_idx
  on app.imported_items (batch_id) where batch_id is not null;

-- 5) RLS das tabelas novas (mesmo bloco da 00012/00014).
do $$
declare
  t text;
begin
  foreach t in array array['import_batches', 'import_profiles'] loop
    execute format('alter table app.%I enable row level security', t);
    execute format('alter table app.%I force row level security', t);

    execute format('revoke all on app.%I from public', t);
    execute format('revoke all on app.%I from anon', t);
    execute format('revoke all on app.%I from authenticated', t);
    execute format('grant select, insert, update on app.%I to hub_app', t);
    execute format('revoke delete on app.%I from hub_app', t);

    execute format('drop policy if exists %I on app.%I', t || '_owner_select', t);
    execute format(
      'create policy %I on app.%I for select to hub_app using (user_id = app.current_user_id())',
      t || '_owner_select', t);
    execute format('drop policy if exists %I on app.%I', t || '_owner_insert', t);
    execute format(
      'create policy %I on app.%I for insert to hub_app with check (user_id = app.current_user_id())',
      t || '_owner_insert', t);
    execute format('drop policy if exists %I on app.%I', t || '_owner_update', t);
    execute format(
      'create policy %I on app.%I for update to hub_app using (user_id = app.current_user_id()) with check (user_id = app.current_user_id())',
      t || '_owner_update', t);

    execute format('grant select, delete on app.%I to hub_privacy_owner', t);
    execute format('revoke insert, update on app.%I from hub_privacy_owner', t);
    execute format('drop policy if exists privacy_owner_select on app.%I', t);
    execute format(
      'create policy privacy_owner_select on app.%I for select to hub_privacy_owner using (user_id = app.current_user_id())',
      t);
    execute format('drop policy if exists privacy_owner_delete on app.%I', t);
    execute format(
      'create policy privacy_owner_delete on app.%I for delete to hub_privacy_owner using (user_id = app.current_user_id())',
      t);
  end loop;
end
$$;

-- 6) Desfazer lote: importado pelo hub_app so pode apagar item de lote do
--    proprio usuario; item antigo (batch_id nulo) continua sem delete fisico
--    e so sai pela exclusao LGPD.
grant delete on app.imported_items to hub_app;
drop policy if exists imported_items_owner_delete on app.imported_items;
create policy imported_items_owner_delete on app.imported_items
  for delete to hub_app
  using (user_id = app.current_user_id() and batch_id is not null);

-- 7) Exclusao LGPD com as tabelas novas: itens e lotes antes de accounts/cards.
grant create on schema app to hub_privacy_owner;
set local role hub_privacy_owner;
create or replace function app.privacy_delete_my_account()
returns jsonb
language plpgsql
security definer
set search_path = pg_catalog, app, pg_temp
as $$
declare
  v_user uuid;
  v_count bigint;
  v_restou bigint;
  v_result jsonb := '{}'::jsonb;
  v_tabelas text[] := array[
    -- Filhas → pais. refund_of_id é auto-FK (transactions -> transactions):
    -- estornos antes dos originais, senão a FK bloqueia o DELETE.
    -- Metas (HX6-02): aportes antes das metas; metas antes de accounts.
    -- Extratos (HX12-01): itens antes do lote; lote antes de accounts/cards.
    'goal_contributions',
    'goals',
    'budgets',
    'seasonal_expenses',
    'imported_items',
    'import_profiles',
    'import_batches',
    'idempotency_keys',
    'installment_plans',
    'invoices',
    'recurrences',
    'cards',
    'accounts',
    'categories'
  ];
  t text;
begin
  v_user := app.current_user_id();
  if v_user is null then
    raise exception 'user_id ausente' using errcode = '42501';
  end if;

  delete from app.transactions
   where user_id = v_user and refund_of_id is not null;
  get diagnostics v_count = row_count;
  v_result := v_result || jsonb_build_object('transactions_refunds', v_count);

  delete from app.transactions where user_id = v_user;
  get diagnostics v_count = row_count;
  v_result := v_result || jsonb_build_object('transactions', v_count);

  foreach t in array v_tabelas loop
    execute format('delete from app.%I where user_id = $1', t) using v_user;
    get diagnostics v_count = row_count;
    v_result := v_result || jsonb_build_object(t, v_count);
  end loop;

  for t in
    select c.relname
    from pg_catalog.pg_class c
    join pg_catalog.pg_namespace n on n.oid = c.relnamespace
    where n.nspname = 'app' and c.relkind = 'r'
    order by c.relname
  loop
    if not exists (
      select 1
      from pg_catalog.pg_policy p
      join pg_catalog.pg_class c on c.oid = p.polrelid
      join pg_catalog.pg_namespace n on n.oid = c.relnamespace
      where n.nspname = 'app' and c.relname = t
        and p.polname = 'privacy_owner_select'
        and p.polcmd in ('r', '*')
    ) then
      raise exception 'exclusão insegura: falta a política privacy_owner_select em app.% '
                      '(sem ela a verificação de restos é cega e a exclusão passaria '
                      'apagando zero linhas)', t
        using errcode = '23514';
    end if;

    execute format('select count(*) from app.%I where user_id = $1', t)
       into v_restou using v_user;
    if v_restou > 0 then
      raise exception 'exclusão incompleta: % linha(s) restante(s) em app.%', v_restou, t
        using errcode = '23514';
    end if;
  end loop;

  return v_result;
end
$$;
reset role;
revoke create on schema app from hub_privacy_owner;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Devolve a funcao da 00014 (sem as tabelas de extrato) e desfaz a coluna e as
-- tabelas novas, nesta ordem por causa das FKs.
grant create on schema app to hub_privacy_owner;
set local role hub_privacy_owner;
create or replace function app.privacy_delete_my_account()
returns jsonb
language plpgsql
security definer
set search_path = pg_catalog, app, pg_temp
as $$
declare
  v_user uuid;
  v_count bigint;
  v_restou bigint;
  v_result jsonb := '{}'::jsonb;
  v_tabelas text[] := array[
    'goal_contributions',
    'goals',
    'budgets',
    'seasonal_expenses',
    'imported_items',
    'idempotency_keys',
    'installment_plans',
    'invoices',
    'recurrences',
    'cards',
    'accounts',
    'categories'
  ];
  t text;
begin
  v_user := app.current_user_id();
  if v_user is null then
    raise exception 'user_id ausente' using errcode = '42501';
  end if;

  delete from app.transactions
   where user_id = v_user and refund_of_id is not null;
  get diagnostics v_count = row_count;
  v_result := v_result || jsonb_build_object('transactions_refunds', v_count);

  delete from app.transactions where user_id = v_user;
  get diagnostics v_count = row_count;
  v_result := v_result || jsonb_build_object('transactions', v_count);

  foreach t in array v_tabelas loop
    execute format('delete from app.%I where user_id = $1', t) using v_user;
    get diagnostics v_count = row_count;
    v_result := v_result || jsonb_build_object(t, v_count);
  end loop;

  for t in
    select c.relname
    from pg_catalog.pg_class c
    join pg_catalog.pg_namespace n on n.oid = c.relnamespace
    where n.nspname = 'app' and c.relkind = 'r'
    order by c.relname
  loop
    if not exists (
      select 1
      from pg_catalog.pg_policy p
      join pg_catalog.pg_class c on c.oid = p.polrelid
      join pg_catalog.pg_namespace n on n.oid = c.relnamespace
      where n.nspname = 'app' and c.relname = t
        and p.polname = 'privacy_owner_select'
        and p.polcmd in ('r', '*')
    ) then
      raise exception 'exclusão insegura: falta a política privacy_owner_select em app.% '
                      '(sem ela a verificação de restos é cega e a exclusão passaria '
                      'apagando zero linhas)', t
        using errcode = '23514';
    end if;

    execute format('select count(*) from app.%I where user_id = $1', t)
       into v_restou using v_user;
    if v_restou > 0 then
      raise exception 'exclusão incompleta: % linha(s) restante(s) em app.%', v_restou, t
        using errcode = '23514';
    end if;
  end loop;

  return v_result;
end
$$;
reset role;
revoke create on schema app from hub_privacy_owner;

drop policy if exists imported_items_owner_delete on app.imported_items;
revoke delete on app.imported_items from hub_app;
alter table app.imported_items
  drop constraint if exists imported_items_batch_same_user;
drop index if exists app.imported_items_batch_idx;
alter table app.imported_items drop column if exists batch_id;

alter table app.imported_items drop constraint if exists imported_items_origem_check;
alter table app.imported_items
  add constraint imported_items_origem_check check (origem in
    ('salary','fixos','geral','inter','mp','fuel','market','naofixos'));

drop table if exists app.import_profiles;
drop table if exists app.import_batches;
-- +goose StatementEnd
