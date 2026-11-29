# Proposta: B04b — Schema da Fase 1

## Por que

O B01-local entregou quatro tabelas e a base de isolamento. O contrato de B04a publica rotas de fatura, recorrência e parcelamento que ainda não têm onde gravar. Sem este item, B05 em diante não sai do lugar e a importação do HTML antigo não tem como ser idempotente.

## O que muda

- Novas tabelas em `app`: `invoices`, `recurrences`, `installment_plans`.
- Referências que existiam soltas em `transactions` agora têm FK composta: `invoice_id`, `recurrence_id`, `installment_plan_id`.
- Duas tabelas de controle: `imported_items` (hash por item, único por usuário) e `idempotency_keys` (chave por operação).
- RLS aplicado a **toda** tabela do schema, por laço sobre `pg_class` — tabela nova não escapa.
- Consultas do `sqlc` para todas as tabelas, incluindo os agregados do dashboard e o uso de limite por cartão.
- Índices para os filtros que o contrato promete: competência, conta, cartão, usuário.

## Fora de escopo

- Handlers HTTP: B05 em diante.
- Regra de cálculo de fatura e parcelamento: já está no `domain` (B03) e é usada, não reimplementada.
- Conexão real com Supabase: B-REAL.

## Capabilities

- `esquema-fase1`: tabelas, constraints e referências completas.
- `idempotencia-de-importacao`: hash por item e chave de operação.

## Riscos

- Total de fatura gravado em coluna criaria duas verdades: o total é derivado das transações, e o teste confere a soma.
- Migração de RLS que lista tabelas à mão esquece a próxima: aqui o laço cobre o schema inteiro, e o teste falha se alguma tabela escapar.
- Agregado errado no dashboard passa despercebido: o teste compara com soma calculada fora do SQL.
