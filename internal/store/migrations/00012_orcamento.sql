-- 00012_orcamento.sql
--
-- HX3-02: tabelas de orcamento (app.budgets) e despesas sazonais
-- (app.seasonal_expenses), com RLS por usuario (padrao 00008) e inclusao na
-- exclusao LGPD (padrao 00009).
--
-- Valores sempre em centavos (bigint), no mesmo teto seguro de JS usado em
-- transactions. FK composta (category_id, user_id): categoria de outro usuario
-- nao entra.
--
-- A funcao app.privacy_delete_my_account() pertence a hub_privacy_owner (00009).
-- Para substitui-la, a migration assume esse papel so durante o create or
-- replace (hub_migrator e membro dele, ver 00009) e devolve o CREATE no schema.

-- +goose Up
-- +goose StatementBegin
create table app.budgets (
  id                uuid        not null default gen_random_uuid(),
  user_id           uuid        not null,
  category_id       uuid        not null,
  competencia       text        not null check (competencia ~ '^[0-9]{4}-(0[1-9]|1[0-2])$'),
  amount            bigint      not null check (amount between 0 and 9007199254740991),
  rollover          boolean     not null default false,
  alerted_threshold integer     not null default 0 check (alerted_threshold in (0, 70, 90, 100)),
  created_at        timestamptz not null default now(),
  updated_at        timestamptz not null default now(),
  deleted_at        timestamptz,
  primary key (id),
  unique (id, user_id),
  constraint budgets_category_same_user
    foreign key (category_id, user_id) references app.categories (id, user_id)
);

create unique index budgets_user_cat_comp_uniq
  on app.budgets (user_id, category_id, competencia) where deleted_at is null;
create index budgets_user_comp_idx
  on app.budgets (user_id, competencia) where deleted_at is null;

create table app.seasonal_expenses (
  id          uuid        not null default gen_random_uuid(),
  user_id     uuid        not null,
  category_id uuid        not null,
  name        text        not null check (length(btrim(name)) between 1 and 80),
  amount      bigint      not null check (amount between 1 and 9007199254740991),
  inicio      text        not null check (inicio ~ '^[0-9]{4}-(0[1-9]|1[0-2])$'),
  vencimento  text        not null check (vencimento ~ '^[0-9]{4}-(0[1-9]|1[0-2])$'),
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  deleted_at  timestamptz,
  primary key (id),
  unique (id, user_id),
  constraint seasonal_expenses_inicio_antes_vencimento check (inicio <= vencimento),
  constraint seasonal_expenses_category_same_user
    foreign key (category_id, user_id) references app.categories (id, user_id)
);

create index seasonal_expenses_user_idx
  on app.seasonal_expenses (user_id) where deleted_at is null;

-- RLS e grants (copia do bloco da 00008, so para as duas tabelas novas).
do $$
declare
  t text;
begin
  foreach t in array array['budgets', 'seasonal_expenses'] loop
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

-- Funcao de exclusao com as duas tabelas no INICIO de v_tabelas.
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
    -- Orcamento (HX3-02): filhas de categories, apagam antes dela.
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

  -- transactions em duas passadas: primeiro os estornos (refund_of_id não nulo),
  -- depois os originais. Uma só passada pode tentar apagar um original ainda
  -- referenciado por um estorno do próprio usuário.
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

  -- Defesa extra (ADR): se sobrou qualquer linha do usuário, aborta em vez
  -- de devolver sucesso. Cobre tabela nova que alguém esqueça de incluir.
  --
  -- A contagem sozinha NÃO basta: count() também passa pelo RLS. Sem a
  -- política de SELECT de uma tabela, ela conta zero linhas invisíveis e a
  -- função devolveria sucesso com os dados ainda lá — o 204 falso. Por isso
  -- a política de SELECT do dono é conferida ANTES de confiar na contagem.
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
-- Devolve a funcao da 00009 (sem as tabelas novas) e derruba as tabelas.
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

  -- transactions em duas passadas: primeiro os estornos (refund_of_id não nulo),
  -- depois os originais. Uma só passada pode tentar apagar um original ainda
  -- referenciado por um estorno do próprio usuário.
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

  -- Defesa extra (ADR): se sobrou qualquer linha do usuário, aborta em vez
  -- de devolver sucesso. Cobre tabela nova que alguém esqueça de incluir.
  --
  -- A contagem sozinha NÃO basta: count() também passa pelo RLS. Sem a
  -- política de SELECT de uma tabela, ela conta zero linhas invisíveis e a
  -- função devolveria sucesso com os dados ainda lá — o 204 falso. Por isso
  -- a política de SELECT do dono é conferida ANTES de confiar na contagem.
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

drop table if exists app.seasonal_expenses;
drop table if exists app.budgets;
-- +goose StatementEnd