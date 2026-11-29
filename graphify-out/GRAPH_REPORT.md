# Graph Report - hub_invest  (2026-11-28)

## Corpus Check
- 89 files · ~14,653 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 5 file(s) not represented in the graph (top: (none) 5)

## Summary
- 560 nodes · 847 edges · 52 communities (44 shown, 8 thin omitted)
- Extraction: 98% EXTRACTED · 2% INFERRED · 0% AMBIGUOUS · INFERRED: 17 edges (avg confidence: 0.86)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `c65369b2`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- hub_invest — instruções para agentes
- ADDED Requirements
- Proposta: Fase 1 (MVP) do hub_invest
- Design: Fase 1 (MVP) do hub_invest
- Tarefas: Fase 1 (MVP) do hub_invest — v3
- api.gen.go
- package.json
- README.md
- main.go
- 00-indice.md
- tasks
- compilerOptions
- compilerOptions
- D3 — Pagar fatura é transferência
- D7-removida.md
- oapi-codegen.yaml
- Como rodar e buildar
- .oxlintrc.json
- schema.gen.ts
- D1 — Compra no cartão e fechamento da fatura
- D4 — Status da transação
- D8 — Cartão Inter: `myFuel`, `myMarket`, `myNaofixos`
- P1 — Sessão do `supabase-js` só em memória
- P3 — Cadastro público desligado
- P4 — MFA TOTP obrigatório
- P5 — Porta local fixa e configurável
- P6 — Só chaves JWT assimétricas
- P7 — Chaves estrangeiras compostas com `user_id`
- P8 — Credencial de migração não fica no disco
- Segurança — regras e portões
- App.tsx
- Como sincronizar este Vault
- status-fases.md
- pnpm-workspace.yaml
- React + TypeScript + Vite
- Arquitetura v3 (Go + TypeScript + Supabase)
- tsconfig.json
- github.com/crvgjj12/hub_invest
- ADDED Requirements
- devDependencies
- dependencies
- vitest
- ThemeContext.tsx
- openapi-typescript
- @testing-library/react
- typescript
- Tarefas — mapa e dependências
- scripts
- _indice.md
- DESIGN.md
- f01-base-app/design.md

## God Nodes (most connected - your core abstractions)
1. `compilerOptions` - 24 edges
2. `cn()` - 19 edges
3. `EmptyState()` - 16 edges
4. `compilerOptions` - 15 edges
5. `react` - 14 edges
6. `AppRoutes()` - 13 edges
7. `DashboardPage()` - 12 edges
8. `do()` - 12 edges
9. `lucide-react` - 11 edges
10. `Button()` - 10 edges

## Surprising Connections (you probably didn't know these)
- `O que muda` --references--> `ErrorBoundary`  [INFERRED]
  openspec/changes/f01-base-app/proposal.md → web/src/components/ui/ErrorBoundary.tsx
- `Requirement: Rotas Navegáveis e Estados da Interface` --references--> `ErrorBoundary`  [INFERRED]
  openspec/changes/f01-base-app/specs/base-app/spec.md → web/src/components/ui/ErrorBoundary.tsx
- `Scenario: Conversão BRL para centavos` --references--> `parseBRL()`  [INFERRED]
  openspec/changes/f01-base-app/specs/base-app/spec.md → web/src/lib/money.ts
- `run()` --calls--> `NewHandler()`  [EXTRACTED]
  cmd/hub_invest/main.go → internal/httpapi/server.go
- `TestRotasRespondem()` --calls--> `NewHandler()`  [EXTRACTED]
  cmd/hub_invest/main_test.go → internal/httpapi/server.go

## Import Cycles
- None detected.

## Communities (52 total, 8 thin omitted)

### Community 0 - "hub_invest — instruções para agentes"
Cohesion: 0.20
Nodes (9): 1. Dinheiro, datas e entrada, 2. Git e branches, 3. Ferramentas, Antes de começar, Ao terminar, Estado atual, Estrutura, hub_invest — instruções para agentes (+1 more)

### Community 1 - "ADDED Requirements"
Cohesion: 0.11
Nodes (17): ADDED Requirements, Purpose, Requirement: Configuração de projeto validada pelo OpenSpec, Requirement: Dados pessoais nunca entram no controle de versão, Requirement: Ferramentas de análise não leem dados pessoais, Requirement: Nenhum dado financeiro em disco local, Requirement: Trabalho em branch própria, Scenario: Arquivo HTML antigo ignorado (+9 more)

### Community 2 - "Proposta: Fase 1 (MVP) do hub_invest"
Cohesion: 0.29
Nodes (6): Capabilities, Fora de escopo (Fase 1), O que muda (v3), Por que, Proposta: Fase 1 (MVP) do hub_invest, Riscos

### Community 3 - "Design: Fase 1 (MVP) do hub_invest"
Cohesion: 0.33
Nodes (5): Contexto, Decisões, Design: Fase 1 (MVP) do hub_invest — v3, Pendências que travam o código, Riscos

### Community 4 - "Tarefas: Fase 1 (MVP) do hub_invest — v3"
Cohesion: 0.33
Nodes (5): Condições herdadas do S0 v3 (para B01/B02), Onda 0 — setup, Onda 1 — domínio e base de dados, Ondas 2–5, Tarefas: Fase 1 (MVP) do hub_invest — v3

### Community 5 - "api.gen.go"
Cohesion: 0.09
Nodes (23): Error, Health, HealthStatus, InvalidParamFormatError, MiddlewareFunc, PublicConfig, RequiredHeaderError, RequiredParamError (+15 more)

### Community 6 - "package.json"
Cohesion: 0.17
Nodes (11): oxlint, @types/react-dom, oxlint@^1.94.0, @types/react-dom@^19.3.0, engines, node, name, packageManager (+3 more)

### Community 8 - "main.go"
Cohesion: 0.09
Nodes (17): defaultAddr(), main(), run(), TestEnderecoNaoLoopbackRecusado(), TestRotasRespondem(), allowedHost(), allowedOrigin(), New() (+9 more)

### Community 9 - "00-indice.md"
Cohesion: 0.22
Nodes (7): Comece por aqui, hub_invest — memória do projeto (Vault), Regra de ouro, Fontes, O que não é (Fase 1), O que é, Visão geral

### Community 10 - "tasks"
Cohesion: 0.07
Nodes (32): cmds, deps, desc, cmds, desc, cmd, ignore_error, platforms (+24 more)

### Community 11 - "compilerOptions"
Cohesion: 0.08
Nodes (25): compilerOptions, allowArbitraryExtensions, allowImportingTsExtensions, baseUrl, erasableSyntaxOnly, exactOptionalPropertyTypes, jsx, lib (+17 more)

### Community 12 - "compilerOptions"
Cohesion: 0.12
Nodes (16): compilerOptions, allowImportingTsExtensions, erasableSyntaxOnly, lib, module, moduleDetection, noEmit, noFallthroughCasesInSwitch (+8 more)

### Community 13 - "D3 — Pagar fatura é transferência"
Cohesion: 0.50
Nodes (4): Consequências, Contexto, D3 — Pagar fatura é transferência, Decisão

### Community 14 - "D7-removida.md"
Cohesion: 0.13
Nodes (12): Consequências, Contexto, D6 — O que fica no disco local, Decisão, D7 — Removida, O que era, O que substitui, Por que saiu (+4 more)

### Community 15 - "oapi-codegen.yaml"
Cohesion: 0.25
Nodes (7): generate, models, std-http-server, output, output-options, skip-prune, package

### Community 16 - "Como rodar e buildar"
Cohesion: 0.33
Nodes (5): Comandos, Como rodar e buildar, Dev com hot reload, Notas, Pré-requisitos

### Community 17 - ".oxlintrc.json"
Cohesion: 0.33
Nodes (5): plugins, rules, react/only-export-components, react/rules-of-hooks, $schema

### Community 18 - "schema.gen.ts"
Cohesion: 0.33
Nodes (5): components, $defs, operations, paths, webhooks

### Community 19 - "D1 — Compra no cartão e fechamento da fatura"
Cohesion: 0.40
Nodes (4): Consequências, Contexto, D1 — Compra no cartão e fechamento da fatura, Decisão

### Community 20 - "D4 — Status da transação"
Cohesion: 0.40
Nodes (4): Consequências, Contexto, D4 — Status da transação, Decisão

### Community 21 - "D8 — Cartão Inter: `myFuel`, `myMarket`, `myNaofixos`"
Cohesion: 0.40
Nodes (4): Consequências, Contexto, D8 — Cartão Inter: `myFuel`, `myMarket`, `myNaofixos`, Decisão

### Community 22 - "P1 — Sessão do `supabase-js` só em memória"
Cohesion: 0.40
Nodes (4): P1 — Sessão do `supabase-js` só em memória, Por quê, Proposta, Se recusada

### Community 23 - "P3 — Cadastro público desligado"
Cohesion: 0.40
Nodes (4): P3 — Cadastro público desligado, Por quê, Proposta, Se recusada

### Community 24 - "P4 — MFA TOTP obrigatório"
Cohesion: 0.40
Nodes (4): Consequências se aprovada, P4 — MFA TOTP obrigatório, Por quê, Proposta

### Community 25 - "P5 — Porta local fixa e configurável"
Cohesion: 0.40
Nodes (4): Consequências, P5 — Porta local fixa e configurável, Por quê, Proposta

### Community 26 - "P6 — Só chaves JWT assimétricas"
Cohesion: 0.40
Nodes (4): Consequências, P6 — Só chaves JWT assimétricas, Por quê, Proposta

### Community 27 - "P7 — Chaves estrangeiras compostas com `user_id`"
Cohesion: 0.40
Nodes (4): Consequências, P7 — Chaves estrangeiras compostas com `user_id`, Por quê, Proposta

### Community 28 - "P8 — Credencial de migração não fica no disco"
Cohesion: 0.40
Nodes (4): Consequências, P8 — Credencial de migração não fica no disco, Por quê, Proposta

### Community 29 - "Segurança — regras e portões"
Cohesion: 0.18
Nodes (9): Consequências, Contexto, D5 — Banco: Supabase Postgres + Auth, Decisão, Dados pessoais no computador, Invariantes, Propostas pendentes de decisão (P1–P8), S0 v3 — condições para B01/B02 (+1 more)

### Community 30 - "App.tsx"
Cohesion: 0.07
Nodes (54): lucide-react, react, react-router, @tanstack/react-query, apiClient, createAppQueryClient(), AccountsPage, App() (+46 more)

### Community 31 - "Como sincronizar este Vault"
Cohesion: 0.29
Nodes (6): Como, Como sincronizar este Vault, Estado padrão do Obsidian no Git, O que atualizar, Proibido, Quando atualizar

### Community 32 - "status-fases.md"
Cohesion: 0.29
Nodes (6): Ambiente instalado, Bloqueios atuais, Liberado agora, Onda 0 â€” setup, Onda 1 — Frontend, Verificado em B00B

### Community 33 - "pnpm-workspace.yaml"
Cohesion: 0.50
Nodes (3): allowBuilds, esbuild, onlyBuiltDependencies

### Community 34 - "React + TypeScript + Vite"
Cohesion: 0.50
Nodes (3): Expanding the Oxlint configuration, React Compiler, React + TypeScript + Vite

### Community 35 - "Arquitetura v3 (Go + TypeScript + Supabase)"
Cohesion: 0.33
Nodes (5): Arquitetura v3 (Go + TypeScript + Supabase), Fluxo de uma requisição, Onde mora cada segredo, Peças, Regra central

### Community 39 - "ADDED Requirements"
Cohesion: 0.08
Nodes (19): Capabilities, Fora de escopo, O que muda, Por que, Riscos, ADDED Requirements, Requirement: App Shell Responsivo e Acessível, Requirement: Cliente OpenAPI e Formatação BRL (+11 more)

### Community 40 - "devDependencies"
Cohesion: 0.14
Nodes (13): jsdom, openapi-fetch, tailwindcss, @testing-library/jest-dom, @types/node, @types/react, devDependencies, jsdom@^31.0.1 (+5 more)

### Community 41 - "dependencies"
Cohesion: 0.18
Nodes (11): clsx, react-dom, tailwind-merge, dependencies, clsx@^2.1.1, lucide-react@^1.82.0, react@^19.3.1, react-dom@^19.3.1 (+3 more)

### Community 42 - "vitest"
Cohesion: 0.18
Nodes (8): @tailwindcss/vite, vite, @vitejs/plugin-react, vitest, @tailwindcss/vite@^4.3.5, vite@^8.4.0, @vitejs/plugin-react@^6.3.0, vitest@^3.2.4

### Community 43 - "ThemeContext.tsx"
Cohesion: 0.31
Nodes (8): ThemeContext, ThemeContextValue, ThemeMode, getSystemTheme(), readStoredTheme(), ThemeProvider(), cycleTheme(), setTheme()

### Community 47 - "Tarefas — mapa e dependências"
Cohesion: 0.40
Nodes (5): API, Domínio e dados, Ordem de execução, Setup, Tarefas — mapa e dependências

### Community 48 - "scripts"
Cohesion: 0.33
Nodes (6): scripts, build, dev, lint, test, typecheck

### Community 51 - "_indice.md"
Cohesion: 0.22
Nodes (7): Consequências, Contexto, D2 — Competência de compra no cartão, Decisão, Decisões — índice, Propostas do Tech Lead (pendentes), Tomadas (D1–D8)

### Community 53 - "DESIGN.md"
Cohesion: 0.50
Nodes (3): 1. Direção Estética: "Digital Bank & Wealth Ledger", 2. Tokens Semânticos, 3. Tipografia, Espaçamento e Movimento

## Knowledge Gaps
- **1 isolated node(s):** `github.com/crvgjj12/hub_invest`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 269 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **8 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `ErrorBoundary` connect `ADDED Requirements` to `App.tsx`?**
  _High betweenness centrality (0.021) - this node is a cross-community bridge._
- **What connects `github.com/crvgjj12/hub_invest` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `ADDED Requirements` be split into smaller, more focused modules?**
  _Cohesion score 0.1111111111111111 - nodes in this community are weakly interconnected._
- **Why does `react` connect `App.tsx` to `dependencies`, `ThemeContext.tsx`, `package.json`?**
  _High betweenness centrality (0.020) - this node is a cross-community bridge._
- **Should `api.gen.go` be split into smaller, more focused modules?**
  _Cohesion score 0.08792270531400966 - nodes in this community are weakly interconnected._
- **Should `main.go` be split into smaller, more focused modules?**
  _Cohesion score 0.09146341463414634 - nodes in this community are weakly interconnected._
- **Should `tasks` be split into smaller, more focused modules?**
  _Cohesion score 0.07386363636363637 - nodes in this community are weakly interconnected._