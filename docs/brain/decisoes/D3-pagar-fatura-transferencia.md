# D3 — Pagar fatura é transferência

**Status:** aceita · **Vale antes de:** B04

## Contexto

Pagar a fatura move dinheiro da conta para o cartão. Se fosse tratado como despesa, o valor seria contado duas vezes (na compra e no pagamento).

## Decisão

Pagar fatura é uma transação do tipo `transfer`. `transactions` ganha `transfer_account_id?` e `invoice_id?`.

## Consequências

- `transfer` não entra em total de receita nem de despesa.
- `invoice_id` liga o pagamento à fatura; `transfer_account_id` liga a conta de origem.
- Teste de domínio: transferência não é receita nem despesa.
