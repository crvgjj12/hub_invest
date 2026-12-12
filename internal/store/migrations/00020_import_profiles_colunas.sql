-- 00020_import_profiles_colunas.sql
--
-- HX12-03: o contrato da HX12-00 expoe `kindColumn` e `fitidColumn`, que a
-- 00015 nao previa (ela tem debit_nome/credit_nome para o formato de duas
-- colunas). Sem essas duas colunas o perfil salvo pela API nao consegue guardar
-- o mapeamento que o usuario escolheu.
--
-- Idempotente e reversivel: add column if not exists + drop column if exists.

-- +goose Up
-- +goose StatementBegin
alter table app.import_profiles add column if not exists kind_nome  text;
alter table app.import_profiles add column if not exists fitid_nome text;

-- ADD CONSTRAINT nao tem IF NOT EXISTS: o bloco torna o reapply seguro.
alter table app.import_profiles drop constraint if exists import_profiles_kind_nome_len;
alter table app.import_profiles drop constraint if exists import_profiles_fitid_nome_len;
alter table app.import_profiles
  add constraint import_profiles_kind_nome_len
    check (kind_nome is null or length(kind_nome) <= 40),
  add constraint import_profiles_fitid_nome_len
    check (fitid_nome is null or length(fitid_nome) <= 40);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Se a 00015 ja foi desfeita (tabela ausente), o Down nao tem o que fazer:
-- isso mantem o rollback seguro em qualquer ordem de desmonte.
do $$
begin
  if exists (
    select 1 from pg_catalog.pg_tables
     where schemaname = 'app' and tablename = 'import_profiles'
  ) then
    alter table app.import_profiles drop constraint if exists import_profiles_kind_nome_len;
    alter table app.import_profiles drop constraint if exists import_profiles_fitid_nome_len;
    alter table app.import_profiles drop column if exists kind_nome;
    alter table app.import_profiles drop column if exists fitid_nome;
  end if;
end
$$;
-- +goose StatementEnd
