# ADR-003 - Pagamento de fatura é transferência da conta para o cartão

Status: aceita (2026-12-02) · Autora: Madame Blueprint (arquiteta)

## Contexto
- O contrato (`api/openapi.yaml`, `payInvoice` e `InvoicePaymentCreate`) diz: pagar fatura "registra uma `transfer` da conta de pagamento para o cartão; não conta como despesa".
- O banco proíbe isso: `transactions_conta_ou_cartao` (`internal/store/migrations/00003_transactions.sql`) exige `card_id` nulo em `transfer` e `transfer_account_id` preenchido.
- `Invoice` publica `total` (derivado), `paidAmount` e `openAmount`; não há onde guardar o pago.

## Decisão
1. Migration nova (próximo número livre depois da B07) troca a constraint: `transfer` aceita OU conta→conta (como hoje) OU conta→cartão com `card_id` e `invoice_id` preenchidos e `transfer_account_id` nulo.
2. Um único livro: o pagamento é uma linha de `app.transactions` (`kind='transfer'`, `account_id`=conta que paga, `card_id`, `invoice_id`, `competencia` da fatura). Nada de tabela `invoice_payments`.
3. Domínio: `AccountBalance` debita a conta de origem; `InvoiceTotal` ignora `transfer`; função nova `InvoicePaid(cardID, competencia, txs)` soma as transferências para o cartão; `AvailableLimit` soma o pago de volta. `openAmount = max(total − paid, 0)`; `status='paid'` quando `openAmount = 0` e a fatura está fechada.
4. Contrato não muda.

## Consequências
- (+) Saldo da conta, limite e fatura saem do mesmo conjunto de lançamentos; export LGPD continua simples.
- (-) Constraint mais complexa; precisa de teste de banco (Docker) para as três formas válidas e as inválidas.

## Alternativas descartadas
- Tabela `invoice_payments`: o saldo da conta deixaria de sair só de `transactions`.
- Pagamento como `expense`: contaria a compra duas vezes (contrato proíbe).
