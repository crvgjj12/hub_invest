-- 00019_cartoes_mais.sql
--
-- HX5-02: Cartoes+ no banco. Cartao adicional (auto-FK composta com o mesmo
-- usuario), nome do portador e antecedencia do alerta de fechamento (R1-R8
-- da HX5-00). A tabela ja tem RLS e grants (00008); coluna nova herda a
-- politica, nao precisa de bloco novo.
--
-- Decisoes que o esquema fixa:
-- - profundidade maxima 1: filho de filho e barrado no trigger. Sem isso a
--   consolidacao da fatura teria de decidir ate onde descer.
-- - FK composta (parent_card_id, user_id): adicional de outro usuario nao
--   passa, mesmo que o id exista (R5/R8).
-- - `closing_alert_days` 0 desliga o alerta; 3 e o padrao.
-- - exclusao LGPD: adicionais saem antes do titular, senao a auto-FK barra o
--   DELETE do titular (mesma estrategia das transactions_refunds na 00009).

-- +goose Up
-- +goose StatementBegin

alter table app.cards
  add column parent_card_id uuid,
  add column holder_name text check (
    holder_name is null or length(btrim(holder_name)) between 1 and 80
  ),
  add column closing_alert_days int not null default 3
    check (closing_alert_days between 0 and 15);

alter table app.cards
  add constraint cards_parent_same_user
    foreign key (parent_card_id, user_id) references app.cards (id, user_id),
  add constraint cards_parent_nao_e_self
    check (parent_card_id is null or parent_card_id <> id);

-- Profundidade 1: o pai apontado precisa ser titular vivo, e o cartao que
-- ganha pai nao pode ter filhos (senao o filho dele cairia na profundidade 2).
create or replace function app.cards_parent_depth_check()
returns trigger
language plpgsql
set search_path = pg_catalog, app, pg_temp
as $$
begin
  if new.parent_card_id is null then
    return new;
  end if;

  if not exists (
    select 1
    from app.cards p
    where p.id = new.parent_card_id
      and p.parent_card_id is null
      and p.deleted_at is null
  ) then
    raise exception 'cartao pai invalido: inexistente, excluido ou nao e titular'
      using errcode = '23514';
  end if;

  if exists (
    select 1
    from app.cards f
    where f.parent_card_id = new.id
      and f.deleted_at is null
  ) then
    raise exception 'profundidade maxima de cartao adicional e 1'
      using errcode = '23514';
  end if;

  return new;
end
$$;

create trigger cards_parent_depth
  before insert or update on app.cards
  for each row execute function app.cards_parent_depth_check();

create index cards_parent_idx
  on app.cards (user_id, parent_card_id)
  where deleted_at is null;

-- Exclusao LGPD: adicionais antes do titular (auto-FK). O resto da funcao e
-- igual a da 00018.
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
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Devolve a funcao da 00018 (sem os adicionais) antes de derrubar colunas.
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

drop trigger if exists cards_parent_depth on app.cards;
drop function if exists app.cards_parent_depth_check();
drop index if exists app.cards_parent_idx;
alter table app.cards drop constraint if exists cards_parent_nao_e_self;
alter table app.cards drop constraint if exists cards_parent_same_user;
alter table app.cards
  drop column if exists closing_alert_days,
  drop column if exists holder_name,
  drop column if exists parent_card_id;
-- +goose StatementEnd
