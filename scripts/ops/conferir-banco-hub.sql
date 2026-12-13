-- conferir-banco-hub.sql
--
-- Somente leitura: nao cria, altera nem apaga nada.
-- Responde, no banco onde for rodado:
--   * o schema `app` existe?
--   * os papeis hub_* existem (hub_app, hub_migrator, hub_privacy_owner)?
--   * a tabela de versoes do goose existe e qual a versao aplicada?
--   * quantas tabelas o schema `app` tem?
--
-- Uso:
--   psql "$HUB_MIGRATOR_DSN" -f scripts/ops/conferir-banco-hub.sql
--
-- Veredito:
--   * "vazia": sem schema app e sem goose: nao e o banco do hub (ou e um banco novo).
--   * "incompleta": tem schema app mas nao tem as 20 migrations ou faltam papeis.
--   * "reconhecida": schema app, papeis hub_* e migrations ate a 20.
--
-- A versao 20 e a ultima migration conhecida em 13/12/2026. Quando entrar a 21,
-- ajuste a constante abaixo.

\pset pager off
\pset footer off

do $$
declare
  tem_app     boolean;
  tem_goose   boolean;
  papeis      text;
  qt_papeis   int;
  versao      bigint;
  qt_tabelas  int;
  veredito    text;
  ultima      constant bigint := 20;
begin
  select exists (select 1 from pg_catalog.pg_namespace where nspname = 'app') into tem_app;
  select to_regclass('public.goose_db_version') is not null into tem_goose;
  select string_agg(rolname, ', ' order by rolname), count(*)
    into papeis, qt_papeis
    from pg_catalog.pg_roles
   where rolname in ('hub_app', 'hub_migrator', 'hub_privacy_owner');

  if tem_app then
    select count(*) into qt_tabelas
      from pg_catalog.pg_tables
     where schemaname = 'app';
  else
    qt_tabelas := 0;
  end if;

  if tem_goose then
    execute 'select coalesce(max(version_id), 0) from public.goose_db_version where is_applied'
      into versao;
  else
    versao := 0;
  end if;

  if not tem_app and not tem_goose then
    veredito := 'vazia: nao e o banco do hub (ou e um banco novo, pronto para as migrations)';
  elsif not tem_app then
    veredito := 'incompleta: tem goose mas nao tem o schema app';
  elsif qt_papeis < 3 then
    veredito := 'incompleta: faltam papeis hub_* (a 00009 exige hub_privacy_owner)';
  elsif versao < ultima then
    veredito := 'incompleta: migrations pendentes (versao ' || versao || ' de ' || ultima || ')';
  else
    veredito := 'reconhecida: schema app, papeis hub_* e migrations ate a ' || ultima;
  end if;

  raise notice 'schema_app=% papeis_hub=% (%) goose=% versao=% tabelas_app=%',
    case when tem_app then 'SIM' else 'NAO' end,
    qt_papeis, coalesce(papeis, '-'),
    case when tem_goose then 'SIM' else 'NAO' end,
    versao, qt_tabelas;
  raise notice 'veredito: %', veredito;
end
$$;
