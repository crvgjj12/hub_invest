# D2 — Competência de compra no cartão

**Status:** aceita · **Vale antes de:** B08

## Contexto

Compras no cartão precisam cair num mês de referência para os relatórios, e o mês da compra não é o mês em que o dinheiro sai.

## Decisão

A competência de uma compra no cartão é o **mês de vencimento da fatura**, não o mês da compra.

## Consequências

- O dashboard mensal agrupa por competência, então uma compra de 28/jan numa fatura com vencimento em fev aparece em fevereiro.
- Transferência entre contas e pagamento de fatura não entram como receita/despesa (ver [[D3-pagar-fatura-transferencia]]).
