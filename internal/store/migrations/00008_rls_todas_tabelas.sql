-- 00006_rls_novas_tabelas.sql
--
-- A migration de RLS original listava as quatro tabelas da época. Tabela nova
-- sem RLS é o erro mais fácil de cometer, então aqui a política é aplicada a
-- TODA tabela do schema `app` que ainda não tiver RLS forçado.
--
-- Assim, uma tabela criada no futuro entra na regra sem precisar lembrar de
-- editar esta migration — e o teste de esquema falha se alguma escapar.

-- +goose Up
-- +goose StatementBegin

do $$
declare
  t text;
begin
  for t in
    select c.relname
    from pg_class c
    join pg_namespace n on n.oid = c.relnamespace
    where n.nspname = 'app'
      and c.relkind = 'r'
      and (not c.relrowsecurity or not c.relforcerowsecurity)
    order by c.relname
  loop
    execute format('alter table app.%I enable row level security', t);
    execute format('alter table app.%I force row level security', t);
  end loop;

  -- Grants e políticas para toda tabela do schema, idempotente.
  for t in
    select c.relname
    from pg_class c
    join pg_namespace n on n.oid = c.relnamespace
    where n.nspname = 'app' and c.relkind = 'r'
    order by c.relname
  loop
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
  end loop;
end
$$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- As políticas e grants são removidos junto com as tabelas; não há o que
-- desfazer aqui sem afetar as tabelas originais.
select 1;
-- +goose StatementEnd
