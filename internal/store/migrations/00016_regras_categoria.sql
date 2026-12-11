-- 00016_regras_categoria.sql
--
-- HX2-02: regras de categorizacao (app.category_rules) e correcoes sugeridas
-- pela IA (app.category_corrections), com RLS por usuario (padrao 00008) e
-- inclusao na exclusao LGPD (padrao 00009).
--
-- Leitura (R2/R5/R7): pattern_norm e o padrao ja normalizado (minusculo, sem
-- acento/pontuacao) e guarda entre 3 e 80 caracteres. FK composta
-- (category_id, user_id): categoria de outro usuario nao entra.
--
-- A funcao app.privacy_delete_my_account() pertence a hub_privacy_owner (00009).
-- Para substitui-la, a migration assume esse papel so durante o create or
-- replace (hub_migrator e membro dele, ver 00009) e devolve o CREATE no schema.

-- +goose Up
-- +goose StatementBegin
create table if not exists app.category_rules (
  id           uuid        not null default gen_random_uuid(),
  user_id      uuid        not null,
  pattern_norm text        not null check (length(pattern_norm) between 3 and 80),
  category_id  uuid        not null,
  created_at   timestamptz not null default now(),
  primary key (id),
  unique (user_id, pattern_norm),
  constraint category_rules_category_same_user
    foreign key (category_id, user_id) references app.categories (id, user_id)
);

create table if not exists app.category_corrections (
  user_id        uuid        not null,
  pattern_norm   text        not null check (length(pattern_norm) between 3 and 80),
  to_category_id uuid        not null,
  count          integer     not null default 1 check (count >= 1),
  dismissed      boolean     not null default false,
  updated_at     timestamptz not null default now(),
  primary key (user_id, pattern_norm, to_category_id),
  constraint category_corrections_category_same_user
    foreign key (to_category_id, user_id) references app.categories (id, user_id)
);

create index if not exists category_rules_user_idx on app.category_rules (user_id);
create index if not exists category_corrections_pendentes_idx
  on app.category_corrections (user_id) where not dismissed;

-- RLS e grants (copia do bloco da 00012, so para as duas tabelas novas).
do $$
declare
  t text;
begin
  foreach t in array array['category_rules', 'category_corrections'] loop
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

-- Regra apagada de verdade: a tabela nao tem deleted_at (aula HX2-02), entao
-- o dono precisa de DELETE. Mesmo padrao da 00015 para imported_items: grant
-- estreito + policy de delete so do dono. Correcoes nao apagam (so dispensam).
grant delete on app.category_rules to hub_app;
drop policy if exists category_rules_owner_delete on app.category_rules;
create policy category_rules_owner_delete on app.category_rules
  for delete to hub_app
  using (user_id = app.current_user_id());

-- Funcao de exclusao com as duas tabelas antes de categories.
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
    -- Regras (HX2-02): regras e correcoes antes de categories.
    'goal_contributions',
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
-- Devolve a funcao da 00015 (sem as duas tabelas) e derruba as tabelas.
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
      raise exception 'exclusão insegura: falta a política privacy_owner_select em app.%', t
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

drop table if exists app.category_corrections;
drop table if exists app.category_rules;
-- +goose StatementEnd
