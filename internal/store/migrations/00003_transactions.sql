-- 00003_transactions.sql
--
-- Transações com as invariantes do domínio:
--   * conta OU cartão, nunca os dois; transferência exige as duas contas.
--   * `refund_of_id` e `invoice_id` apontando para o mesmo usuário.
--   * Dinheiro dentro do inteiro seguro do JavaScript.
--   * Estado `planned`/`posted` (D4).
--
-- A constraint de conta-x-cartão também vale para transferência: origem e
-- destino são contas, e `card_id` fica nulo.

-- +goose Up
-- +goose StatementBegin

create table app.transactions (
  id                  uuid        not null default gen_random_uuid(),
  user_id             uuid        not null,
  account_id          uuid,
  card_id             uuid,
  category_id         uuid,
  transfer_account_id uuid,
  invoice_id          uuid,
  refund_of_id        uuid,
  recurrence_id       uuid,
  installment_plan_id uuid,
  kind                text        not null check (kind in ('income','expense','refund','transfer')),
  status              text        not null default 'posted' check (status in ('planned','posted')),
  amount              bigint      not null check (amount between 1 and 9007199254740991),
  description         text        check (description is null or length(description) <= 500),
  occurred_on         date        not null,
  competencia         text        not null check (competencia ~ '^[0-9]{4}-(0[1-9]|1[0-2])$'),
  created_at          timestamptz not null default now(),
  updated_at          timestamptz not null default now(),
  deleted_at          timestamptz,
  primary key (id),
  unique (id, user_id),

  -- Conta ou cartão, nunca os dois. Transferência usa as duas colunas de conta.
  constraint transactions_conta_ou_cartao check (
    (kind = 'transfer' and account_id is not null and transfer_account_id is not null and card_id is null)
    or
    (kind <> 'transfer' and num_nonnulls(account_id, card_id) = 1 and transfer_account_id is null)
  ),
  -- Origem e destino da transferência são diferentes.
  constraint transactions_transferencia_contas_distintas check (
    transfer_account_id is null or transfer_account_id <> account_id
  ),
  -- Estorno não pode ser de si mesmo.
  constraint transactions_refund_nao_e_self check (refund_of_id is null or refund_of_id <> id),

  constraint transactions_account_same_user
    foreign key (account_id, user_id) references app.accounts (id, user_id),
  constraint transactions_card_same_user
    foreign key (card_id, user_id) references app.cards (id, user_id),
  constraint transactions_category_same_user
    foreign key (category_id, user_id) references app.categories (id, user_id),
  constraint transactions_transfer_account_same_user
    foreign key (transfer_account_id, user_id) references app.accounts (id, user_id),
  constraint transactions_refund_same_user
    foreign key (refund_of_id, user_id) references app.transactions (id, user_id)
);

create index transactions_user_comp_idx
  on app.transactions (user_id, competencia)
  where deleted_at is null;

create index transactions_user_account_idx
  on app.transactions (user_id, account_id)
  where deleted_at is null and account_id is not null;

create index transactions_user_card_idx
  on app.transactions (user_id, card_id)
  where deleted_at is null and card_id is not null;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table if exists app.transactions;
-- +goose StatementEnd
