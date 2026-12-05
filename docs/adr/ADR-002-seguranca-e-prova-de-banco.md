# ADR-002 - Segurança em toda resposta e prova de banco nos gates

Status: aceita (2026-12-02) · Autora: Madame Blueprint (arquiteta)

## Contexto
- `withSecurityHeaders` cobre só `/api/` (`cmd/hub_invest/main.go:91-96`); a SPA em `/` sai sem CSP nem anti-clickjacking (#135).
- `SUPABASE_EXIGIR_MFA=false` desliga `aal2` por env; `hubctl migrate/status` não impõe `verify-full` (#139).
- 77 testes de `internal/store` (RLS, FKs, queries sqlc) são pulados sem Docker: RLS nunca é provada no dia a dia.

## Decisão
1. Todo handler HTTP (API e SPA) passa por `withSecurityHeaders`; teste cobre `/`, `/assets/*` e `/api/*`.
2. MFA (`aal2`) só pode ser desligado com `HUB_AMBIENTE=dev`; fora disso o boot falha. Conexão ao banco exige `sslmode=verify-full` + CA.
3. Gate de fase exige `go test ./internal/store/...` com Docker ligado e 0 SKIP. Sem Docker, o gate bloqueia (não aprova).
4. LGPD: `export` e `delete` deixam de ser 501 antes de qualquer dado real de usuário entrar (Fase 3), incluindo remoção em `auth.users`.

## Consequências
- (+) RLS e isolamento por usuário provados a cada fase.
- (-) Gate depende de Docker Desktop ligado na máquina.
