-- 00011_pagamento_fatura.sql
--
-- H02 / B08 (ADR-003): pagamento de fatura é uma transferência conta -> cartão.
--
-- Até a 00010, a constraint transactions_conta_ou_cartao proibia transfer com
-- card_id. Aqui ela passa a aceitar três formas válidas:
--   (a) kind='transfer' conta -> conta: account_id e transfer_account_id
--       preenchidos, card_id nulo.
--   (b) kind='transfer' conta -> cartão (pagamento de fatura): account_id,
--       card_id e invoice_id preenchidos, transfer_account_id nulo.
--   (c) kind<>'transfer': exatamente um entre account_id e card_id,
--       transfer_account_id nulo.
--
-- O nome da constraint é mantido de propósito (testes antigos a procuram).
-- A FK composta (invoice_id, user_id) -> app.invoices já existe na 00005.

-- +goose Up
-- +goose StatementBegin
alter table app.transactions drop constraint if exists transactions_conta_ou_cartao;

alter table app.transactions add constraint transactions_conta_ou_cartao check (
    (kind = 'transfer' and account_id is not null and transfer_account_id is not null and card_id is null)
    or
    (kind = 'transfer' and account_id is not null and card_id is not null
       and invoice_id is not null and transfer_account_id is null)
    or
    (kind <> 'transfer' and num_nonnulls(account_id, card_id) = 1 and transfer_account_id is null)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Atenção: o Down falha se já existirem pagamentos de fatura (forma b).
-- Remova-os antes, ou aceite a falha; não há perda silenciosa de dados.
alter table app.transactions drop constraint if exists transactions_conta_ou_cartao;

alter table app.transactions add constraint transactions_conta_ou_cartao check (
    (kind = 'transfer' and account_id is not null and transfer_account_id is not null and card_id is null)
    or
    (kind <> 'transfer' and num_nonnulls(account_id, card_id) = 1 and transfer_account_id is null)
);
-- +goose StatementEnd
