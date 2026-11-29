# P7 — Chaves estrangeiras compostas com `user_id`

**Status:** proposta · **Decide:** CTO + Cibersegurança · **Vale antes de:** B04

## Proposta

Toda FK carrega `user_id` junto da chave: `(id, user_id)` em vez de só `id`.

## Por quê

A checagem de FK **não passa pelo RLS**. Com FK simples, um usuário poderia referenciar a linha de outro em `transactions.account_id` e o banco aceitaria.

## Consequências

- Tabelas ganham `UNIQUE (id, user_id)` para servir de alvo.
- Fica impossível referenciar dado de outro usuário, mesmo com bug de filtro.
- Teste: usuário A não consegue gravar transação apontando conta de B.
