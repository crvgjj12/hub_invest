# Tarefas: B04b — Schema da Fase 1

## Migrations

- [x] 1.1 `00005`: `invoices`, `recurrences`, `installment_plans`.
- [x] 1.2 `00005`: FK composta para `invoice_id`, `recurrence_id`, `installment_plan_id` em `transactions`.
- [x] 1.3 `00007`: `imported_items` com hash único por usuário e origem.
- [x] 1.4 `00007`: `idempotency_keys` com unique por usuário, operação e chave.
- [x] 1.5 `00008`: RLS, grants e políticas por laço sobre todo o schema `app`.
- [x] 1.6 Migration repetível (teste confirma esquema idêntico).

## Constraints no banco

- [x] 2.1 Fatura única por cartão e competência.
- [x] 2.2 Vencimento não anterior ao fechamento.
- [x] 2.3 Recorrência: conta **ou** cartão, fim após início.
- [x] 2.4 Parcelamento: `start_number <= count`.
- [x] 2.5 Dinheiro dentro do inteiro seguro em todas as tabelas.

## sqlc

- [x] 3.1 `accounts.sql` (já existia no B01-local).
- [x] 3.2 `catalog.sql`: categorias, cartões, faturas, recorrências, planos.
- [x] 3.3 `transactions.sql`: lista com filtros, criação, soft delete.
- [x] 3.4 Agregados: `SumByCompetencia`, `SumByCategoryCompetencia`, `CardUsage`.
- [x] 3.5 `check-gen` cobre `internal/store/sqldb`.

## Testes (Postgres real em Docker)

- [x] 4.1 Todas as tabelas da Fase 1 existem.
- [x] 4.2 Toda tabela tem `user_id`.
- [x] 4.3 Toda tabela tem RLS, FORCE e as três políticas.
- [x] 4.4 A não lê fatura nem recorrência de B.
- [x] 4.5 Transação de A não referencia fatura de B.
- [x] 4.6 Importar duas vezes cria uma linha; hash diferente cria divergência.
- [x] 4.7 Chave de idempotência única por operação, reutilizável em outra.
- [x] 4.8 Dashboard usa 2 consultas, com 20 ou 2000 transações.
- [x] 4.9 Total do dashboard confere com soma calculada fora do SQL.
- [x] 4.10 `CardUsage` subtrai estorno.
- [x] 4.11 Fluxo parcelado completo em uma transação (plano + 3 parcelas + faturas).
- [x] 4.12 Filtros de transação: tipo, competência, competência vazia.
- [x] 4.13 Índices de competência e de usuário existem.

## Verificação

- [x] 5.1 `gofmt` e `go vet` limpos.
- [x] 5.2 45 testes no pacote `store`, todos passando com Docker.
- [x] 5.3 `task lint`, `task test`, `task build` passam.
- [x] 5.4 `task check-gen` limpo com sqlc incluído.
- [x] 5.5 `openspec validate --all` passa.
