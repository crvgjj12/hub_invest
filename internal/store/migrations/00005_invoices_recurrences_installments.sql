-- 00005_invoices_recurrences_installments.sql
--
-- Tabelas que faltavam e fecham o esquema da Fase 1:
--   * `invoices`      — fatura por cartão e competência (D2), com total derivado.
--   * `recurrences`   — regra mensal que gera lançamentos `planned` (D4).
--   * `installment_plans` — plano de compra parcelada (B09).
--
-- Todas com `id` + `user_id`, chave única composta para FK (P7) e dinheiro
-- dentro do inteiro seguro do JavaScript.
--
-- O total da fatura NÃO é coluna: é calculado das transações. Gravar o total
-- criaria duas verdades que podem divergir.

-- +goose Up
-- +goose StatementBegin

create table app.invoices (
  id           uuid        not null default gen_random_uuid(),
  user_id      uuid        not null,
  card_id      uuid        not null,
  competencia  text        not null check (competencia ~ '^[0-9]{4}-(0[1-9]|1[0-2])$'),
  status       text        not null default 'open' check (status in ('open','closed','paid')),
  closing_date date        not null,
  due_date     date        not null,
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now(),
  primary key (id),
  unique (id, user_id),
  -- Uma fatura por cartão em cada competência.
  unique (card_id, competencia, user_id),
  constraint invoices_card_same_user
    foreign key (card_id, user_id) references app.cards (id, user_id),
  -- Vencimento não pode ser antes do fechamento.
  constraint invoices_due_apos_fechamento check (due_date >= closing_date)
);

create index invoices_user_comp_idx on app.invoices (user_id, competencia);

create table app.recurrences (
  id           uuid        not null default gen_random_uuid(),
  user_id      uuid        not null,
  account_id   uuid,
  card_id      uuid,
  category_id  uuid,
  kind         text        not null check (kind in ('income','expense','refund','transfer')),
  amount       bigint      not null check (amount between 1 and 9007199254740991),
  description  text        check (description is null or length(description) <= 500),
  -- Dia do mês da ocorrência; dia 31 ajusta para o último dia do mês.
  day_of_month int         not null check (day_of_month between 1 and 31),
  start_comp   text        not null check (start_comp ~ '^[0-9]{4}-(0[1-9]|1[0-2])$'),
  end_comp     text        check (end_comp is null or end_comp ~ '^[0-9]{4}-(0[1-9]|1[0-2])$'),
  active       boolean     not null default true,
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now(),
  deleted_at   timestamptz,
  primary key (id),
  unique (id, user_id),

  -- Conta ou cartão, mesma regra das transações.
  constraint recurrences_conta_ou_cartao check (num_nonnulls(account_id, card_id) = 1),
  -- Fim não pode ser antes do início.
  constraint recurrences_fim_apos_inicio check (end_comp is null or end_comp >= start_comp),

  constraint recurrences_account_same_user
    foreign key (account_id, user_id) references app.accounts (id, user_id),
  constraint recurrences_card_same_user
    foreign key (card_id, user_id) references app.cards (id, user_id),
  constraint recurrences_category_same_user
    foreign key (category_id, user_id) references app.categories (id, user_id)
);

create index recurrences_user_idx on app.recurrences (user_id) where deleted_at is null;

create table app.installment_plans (
  id          uuid        not null default gen_random_uuid(),
  user_id     uuid        not null,
  card_id     uuid        not null,
  category_id uuid,
  total       bigint      not null check (total between 1 and 9007199254740991),
  count       int         not null check (count between 1 and 48),
  -- Permite registrar de k/N em diante (compra que já vinha parcelada).
  start_number int        not null default 1 check (start_number between 1 and 48),
  description text        check (description is null or length(description) <= 500),
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  deleted_at  timestamptz,
  primary key (id),
  unique (id, user_id),
  constraint plans_start_dentro_do_total check (start_number <= count),
  constraint plans_card_same_user
    foreign key (card_id, user_id) references app.cards (id, user_id),
  constraint plans_category_same_user
    foreign key (category_id, user_id) references app.categories (id, user_id)
);

create index plans_user_idx on app.installment_plans (user_id) where deleted_at is null;

-- Fecha as três referências que existiam em `transactions` sem FK.
-- Sem isto, `invoice_id` poderia apontar fatura de outro usuário ou inexistente:
-- a checagem de FK não passa pelo RLS, então a FK composta é obrigatória (P7).
alter table app.transactions
  add constraint transactions_invoice_same_user
    foreign key (invoice_id, user_id) references app.invoices (id, user_id);

alter table app.transactions
  add constraint transactions_recurrence_same_user
    foreign key (recurrence_id, user_id) references app.recurrences (id, user_id);

alter table app.transactions
  add constraint transactions_plan_same_user
    foreign key (installment_plan_id, user_id) references app.installment_plans (id, user_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table app.transactions drop constraint if exists transactions_plan_same_user;
alter table app.transactions drop constraint if exists transactions_recurrence_same_user;
alter table app.transactions drop constraint if exists transactions_invoice_same_user;
drop table if exists app.installment_plans;
drop table if exists app.recurrences;
drop table if exists app.invoices;
-- +goose StatementEnd
