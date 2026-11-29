# Proposta: F01 — Base do app Frontend

## Por que

O `B00B` entregou o esqueleto Vite + TypeScript strict em `web/` e o contrato inicial `api/openapi.yaml`. Para iniciar as telas da Fase 1 com identidade visual própria, acessibilidade, navegação previsível e cliente de API tipado, precisamos da fundação completa do frontend (`F01`).

## O que muda

- Tokens de design semânticos (modo claro e escuro) com identidade própria de finanças pessoais ("Precision Ledger"), sem fontes, scripts ou analytics externos.
- Modo discreto global para ocultar valores monetários na tela.
- App Shell responsivo (*mobile-first* a partir de `360px` até desktop), com navegação por teclado, *skip link*, *landmarks* HTML e página 404.
- Roteamento com `react-router` e *code-splitting* por rota para as telas vazias navegáveis do MVP: Dashboard, Transações, Recorrências, Cartões, Contas e Importar.
- Camada de dados com `@tanstack/react-query` e cliente `openapi-fetch` tipado a partir de `src/api/schema.gen.ts`.
- Estados padrão de interface: carregando (skeleton), vazio orientativo, erro com "Tentar novamente", confirmação (toast) e `ErrorBoundary`.
- Utilitário puro de formatação e parsing BRL ↔ centavos inteiros (`src/lib/money.ts`) com testes unitários em Vitest (sem outras regras financeiras em TS; vetores de `testdata/money_vectors.json` serão acoplados após merge de `B03`).

## Fora de escopo

- Autenticação Supabase (`F02`), formulários de negócio (`F03`–`F09`) e testes E2E Playwright (`F10`).
- Alteração de `api/openapi.yaml` ou inclusão de regras financeiras (parcelamento, fechamento de fatura, saldo) no frontend.
- Armazenamento de segredos, tokens ou PII em `localStorage`, `sessionStorage`, `IndexedDB` ou cookies.

## Capabilities

- `base-app`: App Shell responsivo, tokens de design claro/escuro, modo discreto, roteamento lazy, cliente OpenAPI + TanStack Query, estados de UI, acessibilidade WCAG e utilitário BRL ↔ centavos.

## Riscos

- `B03` ainda não foi mesclado na `main`, portanto `testdata/money_vectors.json` ainda não existe no repositório; mitigado com testes unitários locais de `money.ts` e registro explícito de pendência para acoplar o fixture após `B03`.
