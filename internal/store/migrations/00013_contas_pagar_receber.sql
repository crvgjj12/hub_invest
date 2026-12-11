-- 00013_contas_pagar_receber.sql
--
-- HX4: contas a pagar e receber.
--
-- Não há tabela nova: uma conta é uma transação `income`/`expense` sem cartão
-- (R1 da HX4-00). Os cartões entram pela fatura. As colunas abaixo guardam o
-- que o R6-R8 exige: data de pagamento, data agendada e encargos (multa/juros).
--
-- "agendado" é derivado de `scheduled_for`, não um status novo: o check de
-- `status` continua o mesmo (`planned`/`posted`).

-- +goose Up
-- +goose StatementBegin

alter table app.transactions
  add column paid_on           date,
  add column scheduled_for     date,
  add column late_fee_bp       int    not null default 0 check (late_fee_bp between 0 and 2000),
  add column interest_month_bp int    not null default 0 check (interest_month_bp between 0 and 1000),
  add column late_charges      bigint not null default 0 check (late_charges >= 0);

-- Só uma conta já efetivada pode ter data de pagamento e encargos.
alter table app.transactions
  add constraint transactions_paid_on_somente_posted
    check (paid_on is null or status = 'posted');

alter table app.transactions
  add constraint transactions_late_charges_somente_posted
    check (late_charges = 0 or status = 'posted');

-- Item de cartão nunca é conta: não se paga nem se agenda solto.
alter table app.transactions
  add constraint transactions_cartao_sem_agendamento
    check (card_id is null or (paid_on is null and scheduled_for is null));

-- R2/R3: a mesma configuração de encargos vale para as ocorrências geradas
-- depois da mudança (R7). A cópia para a transação é feita no serviço.
alter table app.recurrences
  add column late_fee_bp       int not null default 0 check (late_fee_bp between 0 and 2000),
  add column interest_month_bp int not null default 0 check (interest_month_bp between 0 and 1000);

-- R3: calendário do mês filtra por vencimento (`occurred_on`) e só contas
-- (sem cartão). O índice existente é (user_id, competencia), que não serve
-- para o intervalo; este é parcial para o mesmo predicado da ListBillsByMonth.
create index if not exists transactions_bills_user_occurred_idx
  on app.transactions (user_id, occurred_on)
  where deleted_at is null and card_id is null;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop index if exists app.transactions_bills_user_occurred_idx;

alter table app.recurrences
  drop column if exists interest_month_bp,
  drop column if exists late_fee_bp;

alter table app.transactions
  drop constraint if exists transactions_cartao_sem_agendamento,
  drop constraint if exists transactions_late_charges_somente_posted,
  drop constraint if exists transactions_paid_on_somente_posted,
  drop column if exists late_charges,
  drop column if exists interest_month_bp,
  drop column if exists late_fee_bp,
  drop column if exists scheduled_for,
  drop column if exists paid_on;
-- +goose StatementEnd
