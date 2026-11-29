# Status das fases

Atualizado: 2026-11-29

## Onda 0 — setup

| Tarefa | Status | Branch | Commit |
|---|---|---|---|
| B00 — Git, OpenSpec, graphify | feito | `backend/b00-setup` | `969c4df` |
| B00A — Vault Obsidian e docs v3 | feito | `backend/b00a-vault-docs` | `2888425` |
| B00B — Go, estrutura, web, contrato | feito | `backend/b00b-go-base` | `78e0aa4` |

Todas aguardando revisão de Cibersegurança e Auditor/QA para merge na `main`.

## Verificado em B00B

- Clone limpo roda `task gen && task lint && task test && task build`.
- `task gen` repetido não gera diff; `check-gen` falha se o contrato mudar sem regerar (testado com rota nova).
- Build não depende de `web/dist` pré-existente: o front vai para `internal/webui/dist` e é embutido.
- Servidor recusa endereço fora de `127.0.0.1` e Host/Origin estranhos (teste).
- `/api/config/public` devolve só URL e chave `anon`; sem configuração, responde 503.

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
| Aguardando merge do setup na `main` | F01 (Frontend) | Cibersegurança + Auditor/QA |

## Liberado agora

B03 (domínio puro) não depende do S0 v3. F01 libera quando B00B entrar na `main`.

## B03 � dominio financeiro (worktree `hub_invest-b03`)

| Item | Estado |
|---|---|
| Pacote `internal/domain` | feito |
| Vetores `testdata/money_vectors.json` | publicado |
| `go test ./internal/domain -cover` | ok, 93,5% |
| `openspec validate --all` | 2 passed, 0 failed |

Branch `backend/b03-dominio` em worktree separado, para nao conflitar com o Frontend na pasta principal.
