# Tarefas: Fase 1 (MVP) do hub_invest — v3

Critérios de aceite completos: plano do Tech Lead v3. Fonte de requisitos: `specs/`.

## Onda 0 — setup

- [x] 1.1 B00 — `git init`, `.gitignore`, `.graphifyignore`, commit vazio na `main`, branch, `openspec init`, primeiro grafo.
- [x] 1.2 B00 — remote `origin` e push de `main` e `backend/b00-setup`.
- [x] 1.3 B00A — Vault `docs/brain/` (índice, visão, arquitetura, decisões, tarefas, segurança, status, sincronização).
- [x] 1.4 B00A — `AGENTS.md` v3 apontando o Vault.
- [x] 1.5 B00A — mudança OpenSpec v3 (proposal, spec e design atualizados; D7 removida).
- [x] 1.6 B00B — Go instalado, `go mod init`, estrutura de pastas do plano v3.
- [x] 1.7 B00B — `web/` Vite + TS strict.
- [x] 1.8 B00B — Taskfile com `gen`, `lint`, `test`, `build`, `check-gen`.
- [x] 1.9 B00B — `api/openapi.yaml` inicial (health, config pública, erro único) + codegen Go e TS.

## Onda 1 — domínio e base de dados

- [ ] 2.1 B01 — Supabase: pgxpool com `verify-full`, migrate (goose), papéis, schema `app`, RLS forçado. **Bloqueado:** S0 v3 + projetos Supabase.
- [ ] 2.2 B02 — Auth JWT por JWKS, `app.user_id` por transação, `hubctl config` com DPAPI, `Host`/`Origin`, rate limit. **Bloqueado:** B01, S0 v3.
- [x] 2.3 B03 — `internal/domain`: money, parcelas, fatura, saldo, limite + goldens. Fechado em `b03-dominio-financeiro` (23/23 tarefas concluídas; consolidado na `main` em `1dc1a5c`).
- [ ] 2.4 B04 — Schema, sqlc, OpenAPI das rotas B05–B14. **Nota:** `b04a`, `b04b`, `b05`, `b06`, `f01`, `f02` locais estão fechados; pendente integração final com S0 v3/Supabase (`fr-d27`).

## Ondas 2–5

B05–B14 e F01–F10 conforme o plano v3, seção 4. Detalhe em `docs/brain/tarefas.md`.

## Condições herdadas do S0 v3 (para B01/B02)

> Reconciliação (2026-12-01): `b01`–`b06` e `f01`–`f02` fechados localmente; os itens `3.1`–`3.4` permanecem abertos apenas para validação contra o projeto Supabase real após desbloqueio de S0 v3 (`fr-d27`).

- [ ] 3.1 `ALTER TABLE ... FORCE ROW LEVEL SECURITY` + teste com outro `user_id` retornando 0 linhas.
- [ ] 3.2 Supabase Auth com confirmação de e-mail + rate limit.
- [ ] 3.3 Teste provando que o PostgREST não expõe o schema `app`.
- [ ] 3.4 Teste provando que a connection string via DPAPI nunca vaza em log, erro ou config.
