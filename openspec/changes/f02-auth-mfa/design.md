# Design: F02 — Login, sessão, recuperação e bloqueio

## Decisões técnicas

- **Cliente Supabase sob demanda:** `src/features/auth/supabase.ts` cria uma instância única em memória a partir de `PublicConfig` (`/api/config/public`) com `persistSession: false`, `autoRefreshToken: true`, `detectSessionInUrl: false`.
- **Ponte de Token (`src/api/authBridge.ts`):** mantém `accessToken` apenas em variável de módulo e callback `onUnauthorized` para resposta `401` do `openapi-fetch`, garantindo zero acoplamento circular com React.
- **AuthContext (`src/contexts/auth.ts` + `AuthContext.tsx`):** gerencia estados `booting | unauthenticated | mfa_enroll | mfa_verify | authenticated | config_error`, auto-lock (padrão 15 min, faixa 5–60 min, timer reiniciado por eventos de atividade com *throttle*), `lockSession()` e retorno à rota pretendida após login.
- **Visual (Kinvo / RealValor / Bancos Digitais):** tela de autenticação centralizada com card limpo (`rounded-2xl`), marca `hub_invest` com acento esmeralda (`--hero` / `--accent`), rótulos visíveis, botão de mostrar/ocultar senha, indicador claro de etapas MFA e seletor discreto de tempo de auto-lock no cabeçalho/menu do app.
