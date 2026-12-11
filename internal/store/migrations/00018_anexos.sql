-- 00018_anexos.sql
--
-- HX1-03: anexos de comprovante no Postgres (decisao D116: bytea, nao
-- Storage), com RLS por usuario (padrao 00008/00014/00017) e inclusao na
-- exclusao LGPD (padrao 00009/00014/00017).
--
-- Decisoes que o esquema fixa (R7 da HX1-00):
-- - ate 5 MB por anexo (5242880 bytes) e so PDF/JPEG/PNG; o tipo e conferido
--   pela assinatura no servico, o check aqui barra linha gravada fora disso.
-- - `octet_length(content) = size_bytes`: tamanho declarado diferente do
--   conteudo real nunca entra.
-- - sem `deleted_at`: apagar anexo e fisico; por isso o hub_app recebe DELETE
--   nesta tabela, sempre sob RLS.
-- - FK composta (transaction_id, user_id): anexo de outro usuario nao passa.

-- +goose Up
-- +goose StatementBegin

create table app.transaction_attachments (
  id             uuid        not null default gen_random_uuid(),
  user_id        uuid        not null,
  transaction_id uuid        not null,
  mime           text        not null check (
    mime in ('application/pdf', 'image/jpeg', 'image/png')
  ),
  size_bytes     integer     not null check (size_bytes between 1 and 5242880),
  sha256         text        not null,
  content        bytea       not null,
  created_at     timestamptz not null default now(),
  primary key (id),
  unique (id, user_id),
  constraint transaction_attachments_content_size
    check (octet_length(content) = size_bytes),
  constraint transaction_attachments_transaction_same_user
    foreign key (transaction_id, user_id) references app.transactions (id, user_id)
);

create index transaction_attachments_transaction_idx
  on app.transaction_attachments (user_id, transaction_id);

-- RLS, grants e politicas da tabela nova (mesmo bloco da 00014/00017).
do $$
declare
  t text;
begin
  foreach t in array array['transaction_attachments'] loop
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

    -- Sem soft delete (R7): apagar e fisico, sempre limitado ao dono pela
    -- politica.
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

-- Exclusao LGPD: anexo e filho de transactions (FK composta) e nao tem
-- deleted_at, entao e apagado explicitamente ANTES do pai.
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

  -- Anexos (HX1-03): filhos de transactions, sem deleted_at; saem antes do pai.
  delete from app.transaction_attachments where user_id = v_user;
  get diagnostics v_count = row_count;
  v_result := v_result || jsonb_build_object('transaction_attachments', v_count);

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
-- Devolve a funcao da 00017 (sem os anexos) e derruba a tabela.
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

drop table app.transaction_attachments;
-- +goose StatementEnd
