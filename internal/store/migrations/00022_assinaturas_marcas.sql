-- 00022_assinaturas_marcas.sql
--
-- HX10-02: marcas de assinatura por usuario (app.subscription_marks).
-- Guarda "sem uso" e "nao e assinatura"; nao e assinatura por usuario.
-- RLS por usuario (padrao 00008), exclusao LGPD (padrao 00009) e sem DELETE
-- para hub_app: desfazer e voltar o status para 'normal'.
--
-- A funcao app.privacy_delete_my_account() pertence a hub_privacy_owner (00009).
-- Para substitui-la, a migration assume esse papel so durante o create or
-- replace (hub_migrator e membro dele) e devolve o CREATE no schema.

-- +goose Up
-- +goose StatementBegin
create table if not exists app.subscription_marks (
  user_id      uuid        not null,
  pattern_norm text        not null check (length(pattern_norm) between 1 and 500),
  status       text        not null check (status in ('normal', 'unused', 'ignored')),
  updated_at   timestamptz not null default now(),
  primary key (user_id, pattern_norm)
);

alter table app.subscription_marks enable row level security;
alter table app.subscription_marks force row level security;

revoke all on app.subscription_marks from public;
revoke all on app.subscription_marks from anon;
revoke all on app.subscription_marks from authenticated;
grant select, insert, update on app.subscription_marks to hub_app;
revoke delete on app.subscription_marks from hub_app;

drop policy if exists subscription_marks_owner_select on app.subscription_marks;
create policy subscription_marks_owner_select on app.subscription_marks
  for select to hub_app
  using (user_id = app.current_user_id());

drop policy if exists subscription_marks_owner_insert on app.subscription_marks;
create policy subscription_marks_owner_insert on app.subscription_marks
  for insert to hub_app
  with check (user_id = app.current_user_id());

drop policy if exists subscription_marks_owner_update on app.subscription_marks;
create policy subscription_marks_owner_update on app.subscription_marks
  for update to hub_app
  using (user_id = app.current_user_id())
  with check (user_id = app.current_user_id());

grant select, delete on app.subscription_marks to hub_privacy_owner;
revoke insert, update on app.subscription_marks from hub_privacy_owner;
drop policy if exists privacy_owner_select on app.subscription_marks;
create policy privacy_owner_select on app.subscription_marks
  for select to hub_privacy_owner
  using (user_id = app.current_user_id());
drop policy if exists privacy_owner_delete on app.subscription_marks;
create policy privacy_owner_delete on app.subscription_marks
  for delete to hub_privacy_owner
  using (user_id = app.current_user_id());

-- Funcao de exclusao com as marcas antes de accounts/categories.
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
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Devolve a funcao da 00019 (sem as marcas) antes de derrubar a tabela.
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

drop table if exists app.subscription_marks;
-- +goose StatementEnd
