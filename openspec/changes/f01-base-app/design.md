# Design: F01 — Base do app Frontend

## Decisões técnicas

- **Estilização:** Tailwind CSS v4 (`@tailwindcss/vite`) com tokens semânticos CSS (`--bg`, `--surface`, `--surface-elevated`, `--fg`, `--muted`, `--border`, `--accent`, `--warning`, `--destructive`) para modo claro ("Papel Editorial") e escuro ("Ardósia Profunda").
- **Tipografia:** Pilha nativa do sistema (`Segoe UI`, `system-ui`, `-apple-system`, `sans-serif`) e monoespaçada tabular (`tabular-nums`) para números e valores monetários, garantindo zero requisições externas.
- **Ícones:** Exclusivamente `lucide-react`.
- **Roteamento:** `react-router` v7 com `createBrowserRouter` ou `BrowserRouter` + `React.lazy` por página.
- **Estado servidor:** `@tanstack/react-query` com `QueryClient` configurado e cliente `openapi-fetch` centralizado em `src/api/client.ts`.
- **Organização:** Baseada em funcionalidades (`src/features/{dashboard,transactions,recurrences,cards,accounts,import}/`), primitivos de UI reutilizáveis em `src/components/ui/` e layout/shell em `src/components/layout/`.
- **Dinheiro:** `src/lib/money.ts` opera apenas manipulação de strings/dígitos para conversão `BRL ↔ centavos inteiros` (`Number.isSafeInteger`).
