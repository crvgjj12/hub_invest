# Tarefas: F02 — Login, sessão, recuperação e bloqueio

- [x] 2.1 Criar proposta, spec e design OpenSpec (`f02-auth-mfa`).
- [x] 2.2 Instalar `@supabase/supabase-js` em `web/`.
- [x] 2.3 Implementar ponte de token e tratamento de `401` no `openapi-fetch` (`src/api/authBridge.ts`, `src/api/client.ts`).
- [x] 2.4 Implementar cliente Supabase em memória (`persistSession: false`) e utilitários de erro/URL de recuperação (`src/features/auth/supabase.ts`, `src/features/auth/authUtils.ts`).
- [x] 2.5 Implementar `AuthContext` com auto-lock configurável (15 min padrão, 5–60 min), limpeza de `QueryClient` e `lockSession()`.
- [x] 2.6 Implementar `LoginPage`, fluxo MFA TOTP obrigatório (verificação e cadastro com aviso de códigos de recuperação), `ResetPasswordPage` e `RequireAuth`.
- [x] 2.7 Integrar botão "Sair / Bloquear" e seletor de auto-lock no `AppShell`, e garantir `ErrorBoundary` sem stack trace.
- [x] 2.8 Escrever testes unitários (Vitest) para login, MFA TOTP, remoção de token da URL, auto-lock, 401, zero storage de token e `ErrorBoundary`.
- [x] 2.9 Atualizar Vault (`docs/brain/status-fases.md`), rodar `graphify update .`, `pnpm lint`, `pnpm test`, `pnpm build`, `go vet/test/build` e subir branch.
