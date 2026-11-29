# Status das fases

Atualizado: 2026-11-29

## Onda 0 — setup

| Tarefa | Status | Branch | Commit |
|---|---|---|---|
| B00 — Git, OpenSpec, graphify | feito e na `main` | `backend/b00-setup` | `969c4df` |
| B00A — Vault Obsidian e docs v3 | feito e na `main` | `backend/b00a-vault-docs` | `2888425` |
| B00B — Go, estrutura, web, contrato | feito e na `main` | `backend/b00b-go-base` | `78e0aa4` |

## Onda 1 — domínio e front

| Tarefa | Status | Branch | Observação |
|---|---|---|---|
| B03 — Domínio puro (`internal/domain`) | aprovado (Cyber + QA) | `backend/b03-dominio` | `Cents` int64, parcelas, fatura D1/D2, saldos D3/D4, pureza provada |
| F01 — Base do app (`web/`) | aprovado e na `main` | `frontend/f01-design-shell` | Tokens, claro/escuro, modo discreto, AppShell, rotas lazy, TanStack Query + `openapi-fetch`, `money.ts` |

`testdata/money_vectors.json` (B03) é o contrato de BRL que o `web/src/lib/money.ts` verifica.

## Verificado em B00B

- Clone limpo roda `task gen && task lint && task test && task build`.
- `task gen` repetido não gera diff; `check-gen` falha se o contrato mudar sem regerar (testado com rota nova).
- Build não depende de `web/dist` pré-existente: o front vai para `internal/webui/dist` e é embutido.
- Servidor recusa endereço fora de `127.0.0.1` e Host/Origin estranhos (teste).
- `/api/config/public` devolve só URL e chave `anon`; sem configuração, responde 503.

## Verificado em B03

- `go test ./internal/domain` ok, cobertura 93,5%.
- Véspera, dia e dia seguinte ao fechamento; fevereiro 28/29; dia 31; 2028, 2000 e 2100.
- Soma das parcelas igual ao total em varredura de 1 a 500 centavos.
- Estouro de `int64` vira erro em toda soma.
- Teste de pureza quebra o build se o domínio importar `net`, `sql`, `os`, `log` ou usar `time.Now`.

## Ambiente instalado

| Ferramenta | Versão |
|---|---|
| Go | 1.27.4 |
| Task | 3.54.0 |
| oapi-codegen | 2.8.2 |
| Node | 24.20.0 |
| pnpm | 12.16.1 |
| TypeScript (web) | 5.9.3 |

**Nota:** TypeScript 7 quebra o `openapi-typescript`; o web fica em 5.9.3 até o ecossistema acompanhar.

## Bloqueios atuais

| Bloqueio | Afeta | Quem libera |
|---|---|---|
| S0 v3 em revisão (P1–P8) | B01, B02 e dependentes | Cibersegurança / CTO |
| Projetos Supabase `dev`/`prod` não criados | B01 | usuário |

## Liberado agora

B04a (contrato OpenAPI) não depende do S0 v3.

## B04a — contrato OpenAPI (worktree `hub_invest-b04a`)

| Item | Estado |
|---|---|
| `api/openapi.yaml` 3.1, 37 rotas em `/api/v1` | feito |
| Codegen Go e TS | `check-gen` limpo |
| `501` nas rotas sem implementacao, `401` em toda `/api/v1` | provado em teste |
| `go test ./...` e `task lint/test/build` | ok |
| `openspec validate --all` | 4 passed, 0 failed |

Branch `backend/b04a-openapi` em worktree separado.
