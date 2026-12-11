-- 00017_lancamentos_mais.sql
--
-- HX1-02: lancamentos+ (tags, divisao, centros de custo e necessidade) com
-- RLS por usuario (padrao 00008/00012/00014) e inclusao na exclusao LGPD
-- (padrao 00009/00014).
--
-- Decisoes que o esquema fixa:
-- - `notes` ate 2000 e `necessity` em ('essencial','superfluo'), ambos nulos
--   quando o lancamento nao tem o campo (R1/R5).
-- - `cost_center_id` usa FK composta (cost_center_id, user_id): centro de
--   outro usuario nao passa (R4).
-- - `app.tags.name` e unico por usuario e e gravado normalizado (R3); a
--   normalizacao (minusculas, trim, espacos internos) e do dominio, o check
--   evita linha gravada fora do padrao por outro caminho.
-- - `transaction_tags` e `transaction_splits` nao tem soft delete: R2/R3
--   dizem que a edicao "substitui o conjunto inteiro". Por isso o hub_app
--   recebe DELETE somente nessas duas tabelas de juncao, sempre sob RLS.

-- +goose Up
-- +goose StatementBegin

create table app.cost_centers (
  id         uuid        not null default gen_random_uuid(),
  user_id    uuid        not null,
  name       text        not null check (length(btrim(name)) between 1 and 60),
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  deleted_at timestamptz,
  primary key (id),
  unique (id, user_id)
);

-- R4: nome unico por usuario entre os ativos (arquivado libera o nome).
create unique index cost_centers_user_name_uniq
  on app.cost_centers (user_id, lower(name)) where deleted_at is null;
create index cost_centers_user_idx
  on app.cost_centers (user_id) where deleted_at is null;

create table app.tags (
  id         uuid        not null default gen_random_uuid(),
  user_id    uuid        not null,
  name       text        not null check (
    length(name) between 1 and 30 and name = lower(btrim(name))
  ),
  created_at timestamptz not null default now(),
  primary key (id),
  unique (id, user_id),
  unique (user_id, name)
);

create table app.transaction_tags (
  transaction_id uuid        not null,
  tag_id         uuid        not null,
  user_id        uuid        not null,
  created_at     timestamptz not null default now(),
  primary key (transaction_id, tag_id),
  constraint transaction_tags_transaction_same_user
    foreign key (transaction_id, user_id) references app.transactions (id, user_id),
  constraint transaction_tags_tag_same_user
    foreign key (tag_id, user_id) references app.tags (id, user_id)
);

create index transaction_tags_tag_idx
  on app.transaction_tags (user_id, tag_id);

create table app.transaction_splits (
  id             uuid        not null default gen_random_uuid(),
  transaction_id uuid        not null,
  user_id        uuid        not null,
  category_id    uuid        not null,
  amount         bigint      not null check (amount between 1 and 9007199254740991),
  created_at     timestamptz not null default now(),
  primary key (id),
  unique (transaction_id, category_id),
  constraint transaction_splits_transaction_same_user
    foreign key (transaction_id, user_id) references app.transactions (id, user_id),
  constraint transaction_splits_category_same_user
    foreign key (category_id, user_id) references app.categories (id, user_id)
);

create index transaction_splits_transaction_idx
  on app.transaction_splits (user_id, transaction_id);

alter table app.transactions
  add column notes          text check (notes is null or length(notes) <= 2000),
  add column necessity      text check (necessity is null or necessity in ('essencial', 'superfluo')),
  add column cost_center_id uuid;

alter table app.transactions
  add constraint transactions_cost_center_same_user
  foreign key (cost_center_id, user_id) references app.cost_centers (id, user_id);

-- RLS, grants e politicas das quatro tabelas novas (mesmo bloco da 00014).
do $$
declare
  t text;
begin
  foreach t in array array['cost_centers', 'tags', 'transaction_tags', 'transaction_splits'] loop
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

  -- Excecao justificada (R2/R3): a edicao substitui o conjunto inteiro de
  -- tags e a divisao, entao o hub_app apaga essas duas tabelas de juncao.
  -- A politica de DELETE garante que so apaga linha do usuario da sessao.
  foreach t in array array['transaction_tags', 'transaction_splits'] loop
    execute format('grant delete on app.%I to hub_app', t);
    execute format('drop policy if exists %I on app.%I', t || '_owner_delete', t);
    execute format(
      'create policy %I on app.%I for delete to hub_app using (user_id = app.current_user_id())',
      t || '_owner_delete', t);
  end loop;
end
$$;

-- Exclusao LGPD: as duas filhas de transactions entram ANTES do pai e as
-- duas tabelas novas independentes entram em v_tabelas.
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
    'goal_contributions',
    -- Lancamentos+ (HX1-02): centros e tags nao referencia nada; as filhas
    -- transaction_tags/transaction_splits sao apagadas antes de transactions.
    'tags',
    'cost_centers',
    'goals',
    'budgets',
    'seasonal_expenses',
    -- Regras (HX2-02): antes de categories, senao a FK bloqueia (00016).
    'category_corrections',
    'category_rules',
    -- Extratos (HX12-01): itens antes do lote (00015).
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

  -- Lancamentos+ (HX1-02): transaction_tags e transaction_splits sao filhas de
  -- transactions e nao tem deleted_at. Apagar antes do pai; a FK bloquearia.
  delete from app.transaction_tags where user_id = v_user;
  get diagnostics v_count = row_count;
  v_result := v_result || jsonb_build_object('transaction_tags', v_count);

  delete from app.transaction_splits where user_id = v_user;
  get diagnostics v_count = row_count;
  v_result := v_result || jsonb_build_object('transaction_splits', v_count);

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
-- Devolve a funcao da 00014 (sem as tabelas desta migration) e derruba tudo.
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

alter table app.transactions drop constraint transactions_cost_center_same_user;
alter table app.transactions
  drop column cost_center_id,
  drop column necessity,
  drop column notes;

drop table app.transaction_splits;
drop table app.transaction_tags;
drop table app.tags;
drop table app.cost_centers;
-- +goose StatementEnd
