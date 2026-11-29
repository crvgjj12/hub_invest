# Tarefas — mapa e dependências

Critérios completos: plano do Tech Lead (v3). Fonte de requisitos: openspec/changes/.

## Setup

| ID | Tarefa | Depende | Status |
|---|---|---|---|
| B00 | Git, OpenSpec, graphify | — | feito |
| B00A | Vault Obsidian e docs v3 | B00 | feito |
| B00B | Go, estrutura, web, contrato | B00A | feito |
| B01-local | Banco local: pgx, goose, RLS, papéis, TLS | B00B | aprovado |
| B01 | Supabase: conexão real, pooler, PostgREST | B01-local, S0 v3, projeto Supabase | bloqueado (B-REAL) |
| B02 | Auth, isolamento e segredos locais | B04b, S0 v3 | bloqueado |

## Domínio e dados

| ID | Tarefa | Depende | Status |
|---|---|---|---|
| B03 | Domínio puro (`internal/domain`) | B00B | aprovado |
| B04a | Contrato OpenAPI completo + 501 | B03 | aprovado |
| B04b | Schema definitivo, FKs, RLS, sqlc | B04a, B01-local | em andamento |

## API

| ID | Tarefa | Depende |
|---|---|---|
| B05 | Contas e categorias | B04 |
| B06 | Transações | B05 |
| B07 | Recorrências | B06 |
| B08 | Cartões e faturas | B06 |
| B09 | Compras parceladas | B08 |
| B10 | Dashboard mensal | B06 |
| B11 | Exportador do HTML antigo | — |
| B12 | Importação: pré-visualização | B04, B11 |
| B13 | Importação: gravação sem duplicar | B12 |
| B14 | Binário único e fechamento | B13 |

Detalhe de cada uma: plano v3, seção 2.

## Ordem de execução

Onda 0 (setup) → Onda 1 (B03; B01→B02→B04 | F01) → Onda 2 (B05, B06 | F02–F04) → Onda 3 (B07, B08→B09 | F05–F07) → Onda 4 (B10, B11 | F08) → Onda 5 (B12→B13→B14 | F09, F10).
