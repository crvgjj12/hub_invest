-- 00023_marcas_ir.sql
--
-- HX11-01: marcas de Imposto de Renda por usuario.
-- - `tax_category_marks`: categoria de despesa marcada como saude, educacao,
--   outra ou nenhuma (a heranca vem da mae na consulta, nao aqui).
-- - `tax_documents`: lancamento marcado como documento de IR de um ano.
-- RLS por usuario (padrao 00008/00018) e exclusao LGPD (padrao 00009/00022).
--
-- A funcao app.privacy_delete_my_account() pertence a hub_privacy_owner (00009).
-- Para substitui-la, a migration assume esse papel so durante o create or
-- replace (hub_migrator e membro dele) e devolve o CREATE no schema.

-- +goose Up
-- +goose StatementBegin
create table if not exists app.tax_category_marks (
  user_id     uuid        not null,
  category_id uuid        not null,
  tax_group   text        not null check (tax_group in ('health', 'education', 'other', 'none')),
  updated_at  timestamptz not null default now(),
  primary key (user_id, category_id),
  -- FK composta: marca de categoria de outro usuario nao passa.
  -- on delete cascade: apagar a categoria nao pode travar.
  constraint tax_category_marks_category_same_user
    foreign key (category_id, user_id) references app.categories (id, user_id)
    on delete cascade
);

create table if not exists app.tax_documents (
  user_id        uuid        not null,
  transaction_id uuid        not null,
  tax_year       integer     not null check (tax_year between 2000 and 2100),
  updated_at     timestamptz not null default now(),
  primary key (user_id, transaction_id),
  -- FK composta: documento de lancamento de outro usuario nao passa.
  -- on delete cascade: apagar o lancamento nao pode travar.
  constraint tax_documents_transaction_same_user
    foreign key (transaction_id, user_id) references app.transactions (id, user_id)
    on delete cascade
);

create index tax_documents_user_year_idx
  on app.tax_documents (user_id, tax_year);

-- RLS, grants e politicas das tabelas novas (mesmo bloco da 00018/00022).
do $$
declare
  t text;
begin
  foreach t in array array['tax_category_marks', 'tax_documents'] loop
    execute format('alter table app.%I enable row level security', t);
    execute format('alter table app.%I force row level security', t);

    execute format('revoke all on app.%I from public', t);
    execute format('revoke all on app.%I from anon', t);
    execute format('revoke all on app.%I from authenticated', t);
    execute format('grant select, insert, update on app.%I to hub_app', t);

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

    -- Sem soft delete: desmarcar e fisico, sempre limitado ao dono pela politica.
    execute format('grant delete on app.%I to hub_app', t);
    execute format('drop policy if exists %I on app.%I', t || '_owner_delete', t);
    execute format(
      'create policy %I on app.%I for delete to hub_app using (user_id = app.current_user_id())',
      t || '_owner_delete', t);

    -- Papel da exclusao LGPD (copia do bloco da 00009).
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

-- Funcao de exclusao (versao da 00022) com as marcas de IR antes de
-- categories/transactions, que sao os pais das duas FKs.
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
    'tags',
    'cost_centers',
    'goals',
    'budgets',
    'seasonal_expenses',
    'category_corrections',
    'category_rules',
    'subscription_marks',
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

  delete from app.transaction_attachments where user_id = v_user;
  get diagnostics v_count = row_count;
  v_result := v_result || jsonb_build_object('transaction_attachments', v_count);

  delete from app.transaction_tags where user_id = v_user;
  get diagnostics v_count = row_count;
  v_result := v_result || jsonb_build_object('transaction_tags', v_count);

  delete from app.transaction_splits where user_id = v_user;
  get diagnostics v_count = row_count;
  v_result := v_result || jsonb_build_object('transaction_splits', v_count);

  -- Marcas de IR (HX11-01): filhas de transactions e de categories.
  delete from app.tax_documents where user_id = v_user;
  get diagnostics v_count = row_count;
  v_result := v_result || jsonb_build_object('tax_documents', v_count);

  delete from app.tax_category_marks where user_id = v_user;
  get diagnostics v_count = row_count;
  v_result := v_result || jsonb_build_object('tax_category_marks', v_count);

  delete from app.transactions
   where user_id = v_user and refund_of_id is not null;
  get diagnostics v_count = row_count;
  v_result := v_result || jsonb_build_object('transactions_refunds', v_count);

  delete from app.transactions where user_id = v_user;
  get diagnostics v_count = row_count;
  v_result := v_result || jsonb_build_object('transactions', v_count);

  -- Cartoes+ (HX5-02): adicionais antes do titular (auto-FK).
  delete from app.cards
   where user_id = v_user and parent_card_id is not null;
  get diagnostics v_count = row_count;
  v_result := v_result || jsonb_build_object('cards_additional', v_count);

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
      raise exception 'exclusão insegura: falta a política privacy_owner_select em app.% ',
        t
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
-- Devolve a funcao da 00022 (sem as marcas de IR) antes de derrubar as tabelas.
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
    'tags',
    'cost_centers',
    'goals',
    'budgets',
    'seasonal_expenses',
    'category_corrections',
    'category_rules',
    'subscription_marks',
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

  delete from app.transaction_attachments where user_id = v_user;
  get diagnostics v_count = row_count;
  v_result := v_result || jsonb_build_object('transaction_attachments', v_count);

  delete from app.transaction_tags where user_id = v_user;
  get diagnostics v_count = row_count;
  v_result := v_result || jsonb_build_object('transaction_tags', v_count);

  delete from app.transaction_splits where user_id = v_user;
  get diagnostics v_count = row_count;
  v_result := v_result || jsonb_build_object('transaction_splits', v_count);

  delete from app.transactions
   where user_id = v_user and refund_of_id is not null;
  get diagnostics v_count = row_count;
  v_result := v_result || jsonb_build_object('transactions_refunds', v_count);

  delete from app.transactions where user_id = v_user;
  get diagnostics v_count = row_count;
  v_result := v_result || jsonb_build_object('transactions', v_count);

  -- Cartoes+ (HX5-02): adicionais antes do titular (auto-FK).
  delete from app.cards
   where user_id = v_user and parent_card_id is not null;
  get diagnostics v_count = row_count;
  v_result := v_result || jsonb_build_object('cards_additional', v_count);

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
      raise exception 'exclusão insegura: falta a política privacy_owner_select em app.% ',
        t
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

drop table if exists app.tax_documents;
drop table if exists app.tax_category_marks;
-- +goose StatementEnd
