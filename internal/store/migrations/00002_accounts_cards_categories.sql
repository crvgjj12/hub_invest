-- 00002_accounts_cards_categories.sql
--
-- Primeiras tabelas reais, com a base de isolamento por usuário:
--   * `user_id` em toda tabela.
--   * Chave única composta `(id, user_id)` para servir de alvo de FK (P7).
--   * RLS ligado e FORÇADO.
--   * Política por `current_setting('app.user_id')`.
--
-- A FK composta é o que impede referenciar linha de outro usuário: a checagem
-- de FK NÃO passa pelo RLS, então `(account_id)` sozinha aceitaria a conta de
-- outra pessoa.

-- +goose Up
-- +goose StatementBegin

create table app.accounts (
  id              uuid        not null default gen_random_uuid(),
  user_id         uuid        not null,
  name            text        not null check (length(btrim(name)) between 1 and 120),
  kind            text        not null check (kind in ('checking','savings','cash','investment','other')),
  institution     text        check (institution is null or length(institution) <= 120),
  opening_balance bigint      not null default 0,
  archived        boolean     not null default false,
  created_at      timestamptz not null default now(),
  updated_at      timestamptz not null default now(),
  deleted_at      timestamptz,
  primary key (id),
  -- Alvo das FKs compostas de outras tabelas (P7).
  unique (id, user_id),
  -- Dinheiro dentro do inteiro seguro do JavaScript.
  constraint accounts_opening_balance_range check (opening_balance between -9007199254740991 and 9007199254740991)
);

create index accounts_user_idx on app.accounts (user_id) where deleted_at is null;

create table app.categories (
  id         uuid        not null default gen_random_uuid(),
  user_id    uuid        not null,
  parent_id  uuid,
  name       text        not null check (length(btrim(name)) between 1 and 80),
  kind       text        not null check (kind in ('income','expense')),
  nature     text        not null check (nature in ('fixed','variable')),
  color      text        check (color is null or color ~ '^#[0-9A-Fa-f]{6}$'),
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  deleted_at timestamptz,
  primary key (id),
  unique (id, user_id),
  -- FK composta: o pai tem que ser do mesmo usuário.
  constraint categories_parent_same_user
    foreign key (parent_id, user_id) references app.categories (id, user_id),
  -- Um pai não pode ser ele mesmo.
  constraint categories_parent_nao_e_self check (parent_id is null or parent_id <> id)
);

create index categories_user_idx on app.categories (user_id) where deleted_at is null;

create table app.cards (
  id                 uuid        not null default gen_random_uuid(),
  user_id            uuid        not null,
  payment_account_id uuid,
  name               text        not null check (length(btrim(name)) between 1 and 80),
  brand              text        check (brand is null or length(brand) <= 40),
  credit_limit       bigint      not null default 0
                     check (credit_limit between 0 and 9007199254740991),
  closing_day        int         not null check (closing_day between 1 and 31),
  due_day            int         not null check (due_day between 1 and 31),
  created_at         timestamptz not null default now(),
  updated_at         timestamptz not null default now(),
  deleted_at         timestamptz,
  primary key (id),
  unique (id, user_id),
  constraint cards_payment_account_same_user
    foreign key (payment_account_id, user_id) references app.accounts (id, user_id)
);

create index cards_user_idx on app.cards (user_id) where deleted_at is null;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table if exists app.cards;
drop table if exists app.categories;
drop table if exists app.accounts;
-- +goose StatementEnd
