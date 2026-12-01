# Status das fases

Atualizado: 2026-11-29

## Onda 0 — setup

| Tarefa | Status | Branch |
|---|---|---|
| B00 — Git, OpenSpec, graphify | feito e na `main` | `backend/b00-setup` |
| B00A — Vault Obsidian e docs v3 | feito e na `main` | `backend/b00a-vault-docs` |
| B00B — Go, estrutura, web, contrato | feito e na `main` | `backend/b00b-go-base` |

## Onda 1 — domínio, contrato e front

| Tarefa | Status | Branch | Observação |
|---|---|---|---|
| B03 — Domínio puro (`internal/domain`) | aprovado e na `main` | `backend/b03-dominio` | `Cents` int64, parcelas, fatura D1/D2, saldos D3/D4, pureza provada |
| B04a — Contrato OpenAPI | aprovado e na `main` | `backend/b04a-openapi` | 37 rotas em `/api/v1`, DTOs sem campo de controle, 501 nos stubs |
| F01 — Base do app (`web/`) | aprovado e na `main` | `frontend/f01-design-shell` | Tokens, claro/escuro, modo discreto, AppShell, rotas lazy |
| F02 — Login, sessão e bloqueio | aprovado e na `main` | `frontend/f02-auth-mfa` | Paridade de `money.ts` com `testdata/money_vectors.json` |
| F03 — Contas e categorias | pronto para revisão (Cyber + QA) | `frontend/f03-contas-categorias` | Ligado à API real de B05 (cursor, `includeArchived`, 404, `cursor_invalido`); validação ao vivo com o Auditor/QA |

## Verificado em F03

- `openspec validate f03-contas-categorias` válido.
- `pnpm lint` sem avisos; `pnpm test` 22/22; `pnpm build` ok (TypeScript 5.9.3).
- Telas usam só o contrato gerado (`schema.gen.ts`); nenhum dado de conta ou categoria em `localStorage`/`sessionStorage`.
- Erros: nenhuma tela mostra `error.message` cru; teste cobre erro 5xx com mensagem interna.
- Pendente: validação ao vivo contra o backend real (Auditor/QA).

## Verificado em B03

- `go test ./internal/domain` ok, cobertura 93,5%.
- Véspera, dia e dia seguinte ao fechamento; fevereiro 28/29; dia 31; 2028, 2000 e 2100.
- Soma das parcelas igual ao total em varredura de 1 a 500 centavos.
- Estouro de `int64` vira erro em toda soma.
- Teste de pureza quebra o build se o domínio importar `net`, `sql`, `os`, `log` ou usar `time.Now`.

## Verificado em B04a

- 37 rotas `/api/v1` respondem 401 sem token, no formato único de erro.
- Rota sem implementação responde 501 (`nao_implementado`).
- Nenhum DTO de escrita declara `id`, `userId`, `createdAt`, `updatedAt` ou `deletedAt`.
- `Cents` do contrato bate com `domain.MaxSafeCents` (`±9007199254740991`).
- `task gen` repetido sem diff; `task check-gen` falha com contrato alterado sem regerar.

## Versionamento do grafo (mudança de 2026-11-29)

`graphify-out/` saiu do Git e entrou no `.gitignore`. É artefato gerado: era a
causa de todo conflito de merge. Para ter o grafo, rode `graphify update .` na
máquina. O `.graphifyignore` continua decidindo o que entra no grafo.

## Ambiente instalado

| Ferramenta | Versão |
|---|---|
| Go | 1.27.4 |
| Task | 3.54.0 |
| oapi-codegen | 2.8.2 |
| Node | 24.20.0 |
| pnpm | 12.16.1 |
| TypeScript (web) | 5.9.3 |
| Docker | 29.9.2 |

**Nota:** TypeScript 7 quebra o `openapi-typescript`; o web fica em 5.9.3 até o ecossistema acompanhar.

## Bloqueios atuais

| Bloqueio | Afeta | Quem libera |
|---|---|---|
| S0 v3 em revisão (P1–P8) | B02 e dependentes | Cibersegurança / CTO |
| Projetos Supabase `dev`/`prod` não criados | B-REAL | usuário |

## Liberado agora

B01-local (Postgres de teste via Docker) não depende do Supabase nem do S0 v3.

## B01-local — banco local (worktree `hub_invest-b01local`)

| Item | Estado |
|---|---|
| `pgxpool` com TLS `verify-full` obrigatório | feito |
| Migrations goose embutidas, repetíveis | feito |
| Schema `app`, papéis `hub_app`/`hub_migrator` sem senha no repo | feito |
| RLS ligado e forçado em toda tabela | provado em teste |
| FK composta `(id, user_id)` | provado em teste |
| `sqlc` gerado e funcionando sob RLS | feito |
| `hubctl migrate`/`status`/`check` | feito |
| 32 testes, 29 contra Postgres real em Docker | ok |

Branch `backend/b01-local-db` em worktree separado.

## B04b — schema da Fase 1 (worktree `hub_invest-b04b`)

| Item | Estado |
|---|---|
| `invoices`, `recurrences`, `installment_plans` | feito |
| FK composta em `invoice_id`/`recurrence_id`/`installment_plan_id` | feito |
| `imported_items` (hash unico) e `idempotency_keys` | feito |
| RLS por laco sobre todo o schema `app` | provado em teste |
| Agregados do dashboard em 2 consultas | provado em teste |
| 45 testes no pacote `store` | ok com Docker |
| `openspec validate --all` | 7 passed, 0 failed |

Bug corrigido: `CardUsage` somava estorno como positivo (17000 em vez de 13000); agora subtrai.

## B02-local — autenticação e segredos (worktree `hub_invest-b02`)

| Item | Estado |
|---|---|
| JWT por JWKS com `iss`, `aud`, `exp` e `aal2` | feito |
| `none` e `HS256` recusados | provado em teste |
| `user_id` só do token (corpo/URL ignorados) | provado em teste |
| Troca de chave sem reiniciar, com cooldown | provado em teste |
| Cofre DPAPI + DACL de 1 ACE efetiva, herança desligada | provado em teste |
| Rate limit, CSP, `Idempotency-Key` 400, reauth | provado em teste |
| Anti-bypass do `withAuth` | provado em teste |
| hubctl migrate/status com TLS verify-full | provado em teste |
| 147 testes, 6 pacotes | ok com Docker |

Branch `backend/b02-auth`, com `main` (c7f3a75) já integrada.
