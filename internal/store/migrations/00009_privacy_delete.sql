-- 00009_privacy_delete.sql
--
-- SEG-1: exclusão LGPD por função SECURITY DEFINER isolada.
-- ADR: docs/brain/decisoes/SEG1-exclusao-lgpd.md
--
-- Por que uma função e não DELETE pela API: a API roda como hub_app, que não
-- tem DELETE em nenhuma tabela (00008 revoga). Dar DELETE ao hub_app abriria
-- exclusão parcial com 204 falso em qualquer bug de política. A função roda
-- como hub_privacy_owner — papel dedicado, NOLOGIN, sem DDL — e o hub_app só
-- recebe EXECUTE nela.
--
-- A armadilha que o teste pega: com FORCE ROW LEVEL SECURITY e políticas
-- TO hub_app, um DELETE feito por outro papel apaga ZERO linhas sem erro.
-- Por isso cada tabela de `app` ganha políticas privacy_owner_select e
-- privacy_owner_delete.

-- +goose Up
-- +goose StatementBegin

-- Pré-requisito administrativo (P8): o papel abaixo é criado fora da
-- migration, por quem tem CREATEROLE, e concedido ao hub_migrator:
--
--   create role hub_privacy_owner nologin noinherit;
--   grant hub_privacy_owner to hub_migrator;
--
-- Motivo: `hub_migrator` é `login noinherit createdb`, sem CREATEROLE e sem
-- superuser. Uma migration que tenta criar ou conceder esse papel por conta
-- própria falha em produção com "permission denied to create role" (ao criar)
-- ou "must be able to SET ROLE" (ao usar). O mesmo padrão do hub_migrator na
-- 00001: papel de serviço nasce fora, com senha/credencial vinda de fora.
--
-- A migration falha ALTO e com mensagem acionável se o pré-requisito faltar.
do $$
begin
  if not exists (select 1 from pg_roles where rolname = 'hub_privacy_owner') then
    raise exception
      'SEG-1: papel hub_privacy_owner ausente. Rode, como administrador: '
      'CREATE ROLE hub_privacy_owner NOLOGIN NOINHERIT; '
      'GRANT hub_privacy_owner TO hub_migrator;'
      using errcode = '42501';
  end if;
  if not pg_has_role(current_user, 'hub_privacy_owner', 'MEMBER') then
    raise exception
      'SEG-1: o papel executor (%) não é membro de hub_privacy_owner. '
      'Rode, como administrador: GRANT hub_privacy_owner TO %;',
      current_user, current_user
      using errcode = '42501';
  end if;
end
$$;

-- O papel precisa criar objetos no schema para ser dono da função.
grant usage, create on schema app to hub_privacy_owner;

-- USAGE no schema e EXECUTE em current_user_id(): a política RLS das tabelas
-- chama app.current_user_id(). Se PUBLIC perder esse EXECUTE no futuro, o
-- dono continua funcionando (condição do Agente 2FA).
grant execute on function app.current_user_id() to hub_privacy_owner;

-- Grants de tabela: SELECT e DELETE só nas 9 tabelas do schema app.
do $$
declare
  t text;
begin
  for t in
    select c.relname
    from pg_class c
    join pg_namespace n on n.oid = c.relnamespace
    where n.nspname = 'app' and c.relkind = 'r'
    order by c.relname
  loop
    execute format('grant select, delete on app.%I to hub_privacy_owner', t);
    -- Nada de INSERT/UPDATE: a exclusão não cria nem altera registro.
    execute format('revoke insert, update on app.%I from hub_privacy_owner', t);

    -- Políticas explícitas para o dono. Sem elas, FORCE RLS faz o DELETE
    -- apagar zero linhas sem erro (204 falso) — falha silenciosa de LGPD.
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

-- A função. Sem parâmetros de propósito: o alvo é app.current_user_id(), que
-- o Go define com SET LOCAL na MESMA transação. Nenhum user_id vem de fora.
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

-- A função pertence ao hub_privacy_owner: sem isso, quem a criou (o papel de
-- migração) a executa com os próprios privilégios, e o desenho do ADR — papel
-- dedicado, sem DDL, com DELETE só via política — não vale. Este ALTER precisa
-- vir DEPOIS do create, e o owner precisa estar qualificado para o corpo.
alter function app.privacy_delete_my_account() owner to hub_privacy_owner;

-- O CREATE no schema existiu so para o ALTER OWNER acima. Em repouso o dono
-- nao pode ter DDL (ADR-002): sem CREATE ele nao cria tabela nem funcao.
revoke create on schema app from hub_privacy_owner;

-- Só o hub_app executa; PUBLIC (e portanto anon/authenticated) não.
revoke all on function app.privacy_delete_my_account() from public;
revoke all on function app.privacy_delete_my_account() from anon;
revoke all on function app.privacy_delete_my_account() from authenticated;
grant execute on function app.privacy_delete_my_account() to hub_app;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- A função pertence a hub_privacy_owner: só o dono (ou alguém que possa SET
-- ROLE nele) a dropa. Faz o SET ROLE explícito para o Down funcionar rodando
-- como hub_migrator.
do $$
begin
  if exists (select 1 from pg_roles where rolname = 'hub_privacy_owner') then
    set local role hub_privacy_owner;
  end if;
  if exists (select 1 from pg_proc p join pg_namespace n on n.oid = p.pronamespace
             where n.nspname = 'app' and p.proname = 'privacy_delete_my_account') then
    execute 'drop function app.privacy_delete_my_account()';
  end if;
  reset role;
end
$$;

do $$
declare
  t text;
begin
  for t in
    select c.relname
    from pg_class c
    join pg_namespace n on n.oid = c.relnamespace
    where n.nspname = 'app' and c.relkind = 'r'
    order by c.relname
  loop
    execute format('drop policy if exists privacy_owner_select on app.%I', t);
    execute format('drop policy if exists privacy_owner_delete on app.%I', t);
    execute format('revoke all on app.%I from hub_privacy_owner', t);
  end loop;
end
$$;

-- Ordem obrigatória: revogar o EXECUTE em current_user_id() ANTES de dropar o
-- papel. Sem isso o Postgres recusa com "role cannot be dropped because some
-- objects depend on it" — foi o que quebrou o Down na sonda da Minúcia.
do $$
begin
  if exists (select 1 from pg_roles where rolname = 'hub_privacy_owner') then
    if exists (select 1 from pg_proc p join pg_namespace n on n.oid = p.pronamespace
               where n.nspname = 'app' and p.proname = 'current_user_id') then
      execute 'revoke all on function app.current_user_id() from hub_privacy_owner';
    end if;
    execute 'revoke all on schema app from hub_privacy_owner';
  end if;
end
$$;

-- O papel pertence ao passo administrativo (criado fora da migration), então
-- o Down NÃO o dropa: quem concedeu é quem revoga. Deixar o DROP aqui faria o
-- Down falhar de novo por dependência, e apagar um papel de serviço sem o
-- controle do administrador é pior que deixá-lo sem uso (sem EXECUTE e sem
-- privilégio em schema).
-- +goose StatementEnd
