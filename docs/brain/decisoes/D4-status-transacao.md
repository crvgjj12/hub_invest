# D4 — Status da transação

**Status:** aceita · **Vale antes de:** B04

## Contexto

Recorrências e parcelas futuras existem antes de acontecer. Sem um estado explícito, o saldo projetado e o saldo real se misturam.

## Decisão

`transactions.status` tem dois valores: `planned` (prevista) e `posted` (efetivada). Saldo real considera só `posted`; projeção considera os dois.

## Consequências

- Recorrência gera a próxima ocorrência como `planned`.
- Ao efetivar, `planned` → `posted`; nada de recriar a linha.
- Relatórios declaram qual conjunto usam.
