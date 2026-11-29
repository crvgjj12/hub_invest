# D5 — Banco: Supabase Postgres + Auth

**Status:** aceita · **Vale antes de:** B01

## Contexto

A v2 usava SQLite cifrado no PC. O CTO substituiu por Postgres gerenciado para permitir o app Android na Fase 2 sem reescrever regra de negócio.

## Decisão

- Supabase Postgres na região `sa-east-1` + Supabase Auth.
- TLS `sslmode=verify-full` com CA do Supabase embutida.
- Papéis: `hub_app` (DML no schema `app`) e `hub_migrator` (DDL, só em migração).
- Tabelas no schema `app` (não `public`); `REVOKE ALL` de `anon` e `authenticated`.
- RLS ligado e **forçado**; política por `user_id`.

## Consequências

- Nenhum cliente recebe credencial do banco.
- Sem internet, o app não abre dados — aviso ao usuário já registrado no plano.
- Plano grátis: pausa após ~7 dias sem uso e **sem backup automático**.
- Ver [[seguranca]] para as condições de prova exigidas pelo S0 v3.
