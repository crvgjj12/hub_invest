# Status das fases

Atualizado: 2026-11-29

## Onda 0 â€” setup

| Tarefa | Status | Branch | Commit |
|---|---|---|---|
| B00 â€” Git, OpenSpec, graphify | feito | `backend/b00-setup` | `969c4df` |
| B00A â€” Vault Obsidian e docs v3 | feito | `backend/b00a-vault-docs` | `2888425` |
| B00B â€” Go, estrutura, web, contrato | feito | `backend/b00b-go-base` | `78e0aa4` |

Todas aguardando revisÃ£o de CiberseguranÃ§a e Auditor/QA para merge na `main`.

## Verificado em B00B

- Clone limpo roda `task gen && task lint && task test && task build`.
- `task gen` repetido nÃ£o gera diff; `check-gen` falha se o contrato mudar sem regerar (testado com rota nova).
- Build nÃ£o depende de `web/dist` prÃ©-existente: o front vai para `internal/webui/dist` e Ã© embutido.
- Servidor recusa endereÃ§o fora de `127.0.0.1` e Host/Origin estranhos (teste).
- `/api/config/public` devolve sÃ³ URL e chave `anon`; sem configuraÃ§Ã£o, responde 503.

## Ambiente instalado

| Ferramenta | VersÃ£o |
|---|---|
| Go | 1.27.4 |
| Task | 3.54.0 |
| oapi-codegen | 2.8.2 |
| Node | 24.20.0 |
| pnpm | 12.16.1 |
| TypeScript (web) | 5.9.3 |

**Nota:** TypeScript 7 quebra o `openapi-typescript`; o web fica em 5.9.3 atÃ© o ecossistema acompanhar.

## Bloqueios atuais

| Bloqueio | Afeta | Quem libera |
|---|---|---|
| S0 v3 em revisÃ£o (P1â€“P8) | B01, B02 e dependentes | CiberseguranÃ§a / CTO |
| Projetos Supabase `dev`/`prod` nÃ£o criados | B01 | usuÃ¡rio |
| Aguardando merge do setup na `main` | F01 (Frontend) | CiberseguranÃ§a + Auditor/QA |

## Liberado agora

B03 (domÃ­nio puro) nÃ£o depende do S0 v3. F01 libera quando B00B entrar na `main`.

## Onda 1 — Frontend

| Tarefa | Status | Branch | Observação |
|---|---|---|---|
| F01 — Base do app (web/) | aguardando revisão (Cyber + QA) | `frontend/f01-design-shell` | Tokens, claro/escuro, modo discreto, AppShell 360px/desktop, rotas lazy, TanStack Query + `openapi-fetch`, `money.ts`; `testdata/money_vectors.json` fecha após B03 |

## Onda 2 — Frontend

| Tarefa | Status | Branch | Observação |
|---|---|---|---|
| F02 — Login, sessão, MFA e bloqueio | aguardando revisão (Cyber + QA) | `frontend/f02-auth-mfa` | `persistSession: false` (P1), auto-lock 15 min configurável 5–60 min (P2), sem cadastro (P3), MFA TOTP `aal2` + aviso códigos recuperação (P4), 401→login, token só para `/api/` |