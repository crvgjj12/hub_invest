-- 00004_rls.sql
--
-- Isolamento por usuário. Três camadas, porque cada uma sozinha é furada:
--
--   1. GRANT mínimo para `hub_app`: só SELECT/INSERT/UPDATE. Sem DELETE (soft
--      delete é UPDATE) e sem DDL.
--   2. RLS ligado E FORÇADO em toda tabela. `FORCE` é o que faz a política
--      valer até para o dono da tabela — sem ele, o migrator leria tudo.
--   3. Política comparando `user_id` com `app.user_id` da transação.
--
-- Sem `app.user_id` definido, `current_setting` devolve NULL, a comparação é
-- NULL (não verdadeira) e nenhuma linha casa: nega por padrão.

-- +goose Up
-- +goose StatementBegin

-- `app.user_id` é sempre lido como NULLIF(...,'')::uuid para que valor vazio
-- também negue, em vez de estourar cast.
create or replace function app.current_user_id() returns uuid
language sql stable
as $$
  select nullif(current_setting('app.user_id', true), '')::uuid
$$;

do $$
declare
  t text;
begin
  foreach t in array array['accounts', 'categories', 'cards', 'transactions']
  loop
    execute format('alter table app.%I enable row level security', t);
    execute format('alter table app.%I force row level security', t);

    -- hub_app: só DML, sem DELETE e sem DDL.
    execute format('revoke all on app.%I from public', t);
    execute format('revoke all on app.%I from anon', t);
    execute format('revoke all on app.%I from authenticated', t);
    execute format('grant select, insert, update on app.%I to hub_app', t);

    -- Nada de DELETE: exclusão é soft delete por UPDATE.
    execute format('revoke delete on app.%I from hub_app', t);

    -- Política única: o dono é quem tem o user_id da transação.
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

-- Sequences geradas por default não precisam de grant: `gen_random_uuid()` não
-- usa sequence. Se alguma surgir, entra aqui com grant explícito.

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
do $$
declare
  t text;
begin
  foreach t in array array['accounts', 'categories', 'cards', 'transactions']
  loop
    execute format('drop policy if exists %I on app.%I', t || '_owner_select', t);
    execute format('drop policy if exists %I on app.%I', t || '_owner_insert', t);
    execute format('drop policy if exists %I on app.%I', t || '_owner_update', t);
    execute format('alter table app.%I no force row level security', t);
    execute format('alter table app.%I disable row level security', t);
  end loop;
end
$$;
drop function if exists app.current_user_id();
-- +goose StatementEnd
