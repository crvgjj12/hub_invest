-- 00001_base.sql
--
-- Base do schema `app`: papéis, schema, revogações e a extensão que gera UUID.
--
-- Regras que valem aqui:
--   * Tabelas ficam em `app`, nunca em `public`.
--   * `anon` e `authenticated` (papéis do Supabase) não têm nada no schema.
--   * `hub_app` só faz DML; não é dono de tabela e não faz DDL.
--   * `hub_migrator` só existe para DDL e é criado fora desta migration, com
--     senha informada na hora (P8).

-- +goose Up
-- +goose StatementBegin

create schema if not exists app;

-- Extensão para gen_random_uuid(). Fica em `public`, que é onde o Postgres a
-- instala por padrão; o schema `app` só a usa.
create extension if not exists pgcrypto with schema public;

-- Papéis do Supabase: existem no serviço, mas não necessariamente no Postgres
-- local de teste. Criar se faltar deixa o mesmo script válido nos dois.
do $$
begin
  if not exists (select 1 from pg_roles where rolname = 'anon') then
    create role anon nologin noinherit;
  end if;
  if not exists (select 1 from pg_roles where rolname = 'authenticated') then
    create role authenticated nologin noinherit;
  end if;
  if not exists (select 1 from pg_roles where rolname = 'hub_app') then
    create role hub_app nologin noinherit;
  end if;
  if not exists (select 1 from pg_roles where rolname = 'hub_migrator') then
    create role hub_migrator login noinherit createdb;
  end if;
end
$$;

-- `hub_app` não é superusuário e não pode ignorar RLS.
--
-- O ALTER só roda quando há poder a mais. NOSUPERUSER e NOBYPASSRLS exigem
-- superusuário: num administrador comum (o caso do Supabase) o comando falha
-- mesmo para negar. Papel limpo dispensa o ALTER; papel com poder a mais é
-- corrigido ou a migration falha alto.
do $$
begin
  if exists (
    select 1 from pg_roles
    where rolname = 'hub_app'
      and (rolsuper or rolbypassrls or rolcreatedb or rolcreaterole)
  ) then
    alter role hub_app nosuperuser nobypassrls nocreatedb nocreaterole;
  end if;
end
$$;

-- Nada de acesso anônimo ao schema do app. Nem por PUBLIC, que é o caminho
-- mais fácil de esquecer.
revoke all on schema app from public;
revoke all on schema app from anon;
revoke all on schema app from authenticated;
grant usage on schema app to hub_app;

-- O migrator precisa do schema para criar tabelas.
grant usage, create on schema app to hub_migrator;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop schema if exists app cascade;
-- +goose StatementEnd
