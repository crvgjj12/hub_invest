# Tarefas: F01 — Base do app Frontend

- [x] 1.1 Criar proposta, spec e design OpenSpec (`f01-base-app`).
- [x] 1.2 Instalar dependências (`react-router`, `@tanstack/react-query`, `lucide-react`, `tailwindcss`, `@tailwindcss/vite`, `clsx`, `tailwind-merge`, `@testing-library/react`, `@testing-library/jest-dom`, `jsdom`) mantendo `typescript ~5.9.3`.
- [x] 1.3 Documentar direção visual e tokens em `web/DESIGN.md` e configurar `web/src/index.css` com tema claro/escuro e `prefers-reduced-motion`.
- [x] 1.4 Implementar utilitários (`src/lib/cn.ts`, `src/lib/money.ts`) e cliente tipado (`src/api/client.ts`).
- [x] 1.5 Implementar contextos de Tema e Modo Discreto (`src/contexts/ThemeContext.tsx`, `src/contexts/DiscreteModeContext.tsx`) e sistema simples de Toast (`src/components/ui/Toast.tsx`).
- [x] 1.6 Implementar primitivos de UI (`Button`, `Card`, `StateViews`, `ErrorBoundary`, `MoneyValue`).
- [x] 1.7 Implementar `AppShell` responsivo (360px mobile + desktop), rotas lazy, telas vazias navegáveis e página 404.
- [x] 1.8 Escrever testes unitários (Vitest) para `money.ts`, modo discreto, estados de UI e navegação/404.
- [x] 1.9 Atualizar Vault (`docs/brain/status-fases.md`), rodar `graphify update .` e validar `lint`, `test` e `build`.
