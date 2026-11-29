# Graph Report - hub_invest  (2026-11-28)

## Corpus Check
- 104 files · ~19,974 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 5 file(s) not represented in the graph (top: (none) 5)

## Summary
- 638 nodes · 1074 edges · 62 communities (50 shown, 12 thin omitted)
- Extraction: 98% EXTRACTED · 2% INFERRED · 0% AMBIGUOUS · INFERRED: 23 edges (avg confidence: 0.88)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `40834773`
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
- _indice.md
- D6 — O que fica no disco local
- oapi-codegen.yaml
- Como rodar e buildar
- .oxlintrc.json
- AuthContext.tsx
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
- server_test.go
- net/http.ResponseWriter
- pnpm-workspace.yaml
- React + TypeScript + Vite
- ADDED Requirements
- tsconfig.json
- github.com/crvgjj12/hub_invest
- ADDED Requirements
- devDependencies
- dependencies
- vitest
- App.tsx
- webui.go
- f01-base-app/proposal.md
- f02-auth-mfa/proposal.md
- D5 — Banco: Supabase Postgres + Auth
- scripts
- D7 — Removida
- P2 — Auto-lock por inatividade
- D2 — Competência de compra no cartão
- Decisões — índice
- DESIGN.md
- InvalidParamFormatError
- f01-base-app/design.md
- PublicConfig
- RequiredHeaderError
- UnescapedCookieParamError
- UnmarshalingParamError
- tailwindcss
- @types/react-dom

## God Nodes (most connected - your core abstractions)
1. `compilerOptions` - 24 edges
2. `cn()` - 19 edges
3. `react` - 18 edges
4. `AppRoutes()` - 16 edges
5. `EmptyState()` - 16 edges
6. `ErrorBoundary` - 15 edges
7. `AuthProvider()` - 15 edges
8. `LoginPage()` - 15 edges
9. `compilerOptions` - 15 edges
10. `Button()` - 14 edges

## Surprising Connections (you probably didn't know these)
- `O que muda` --references--> `ErrorBoundary`  [INFERRED]
  openspec/changes/f01-base-app/proposal.md → web/src/components/ui/ErrorBoundary.tsx
- `O que muda` --references--> `ErrorBoundary`  [INFERRED]
  openspec/changes/f02-auth-mfa/proposal.md → web/src/components/ui/ErrorBoundary.tsx
- `Requirement: Rotas Navegáveis e Estados da Interface` --references--> `ErrorBoundary`  [INFERRED]
  openspec/changes/f01-base-app/specs/base-app/spec.md → web/src/components/ui/ErrorBoundary.tsx
- `Scenario: Exceção em componente filho` --references--> `ErrorBoundary`  [INFERRED]
  openspec/changes/f02-auth-mfa/specs/auth-mfa/spec.md → web/src/components/ui/ErrorBoundary.tsx
- `Decisões técnicas` --references--> `PublicConfig`  [INFERRED]
  openspec/changes/f02-auth-mfa/design.md → internal/httpapi/api.gen.go

## Import Cycles
- None detected.

## Communities (62 total, 12 thin omitted)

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
Cohesion: 0.20
Nodes (14): Error, Health, HealthStatus, MiddlewareFunc, RequiredParamError, ServeMux, ServerInterface, StdHTTPServerOptions (+6 more)

### Community 6 - "package.json"
Cohesion: 0.17
Nodes (11): openapi-fetch, oxlint, openapi-fetch@^0.17.0, oxlint@^1.94.0, engines, node, name, packageManager (+3 more)

### Community 8 - "main.go"
Cohesion: 0.16
Nodes (5): defaultAddr(), main(), allowedHost(), allowedOrigin(), withOriginCheck()

### Community 9 - "00-indice.md"
Cohesion: 0.06
Nodes (31): Comece por aqui, hub_invest — memória do projeto (Vault), Regra de ouro, Fontes, O que não é (Fase 1), O que é, Visão geral, Arquitetura v3 (Go + TypeScript + Supabase) (+23 more)

### Community 10 - "tasks"
Cohesion: 0.07
Nodes (32): cmds, deps, desc, cmds, desc, cmd, ignore_error, platforms (+24 more)

### Community 11 - "compilerOptions"
Cohesion: 0.08
Nodes (25): compilerOptions, allowArbitraryExtensions, allowImportingTsExtensions, baseUrl, erasableSyntaxOnly, exactOptionalPropertyTypes, jsx, lib (+17 more)

### Community 12 - "compilerOptions"
Cohesion: 0.12
Nodes (16): compilerOptions, allowImportingTsExtensions, erasableSyntaxOnly, lib, module, moduleDetection, noEmit, noFallthroughCasesInSwitch (+8 more)

### Community 13 - "_indice.md"
Cohesion: 0.25
Nodes (4): Consequências, Contexto, D3 — Pagar fatura é transferência, Decisão

### Community 14 - "D6 — O que fica no disco local"
Cohesion: 0.40
Nodes (4): Consequências, Contexto, D6 — O que fica no disco local, Decisão

### Community 15 - "oapi-codegen.yaml"
Cohesion: 0.25
Nodes (7): generate, models, std-http-server, output, output-options, skip-prune, package

### Community 16 - "Como rodar e buildar"
Cohesion: 0.33
Nodes (5): Comandos, Como rodar e buildar, Dev com hot reload, Notas, Pré-requisitos

### Community 17 - ".oxlintrc.json"
Cohesion: 0.33
Nodes (5): plugins, rules, react/only-export-components, react/rules-of-hooks, $schema

### Community 18 - "AuthContext.tsx"
Cohesion: 0.09
Nodes (35): @supabase/supabase-js, getApiAccessToken(), notifyUnauthorized(), setApiAccessToken(), setOnUnauthorized(), authMiddleware, components, $defs (+27 more)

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
Cohesion: 0.40
Nodes (5): Dados pessoais no computador, Invariantes, Propostas pendentes de decisão (P1–P8), S0 v3 — condições para B01/B02, Segurança — regras e portões

### Community 30 - "App.tsx"
Cohesion: 0.10
Nodes (38): lucide-react, react-router, apiClient, AppShell(), AUTOLOCK_OPTIONS, NAV_ITEMS, Button(), ButtonProps (+30 more)

### Community 31 - "server_test.go"
Cohesion: 0.27
Nodes (9): TestRotasRespondem(), New(), do(), TestHealth(), TestHostEstranhoRecusado(), TestOriginEstranhoRecusado(), TestOriginLocalAceito(), TestPublicConfigAusente() (+1 more)

### Community 32 - "net/http.ResponseWriter"
Cohesion: 0.38
Nodes (4): Server, ServerInterfaceWrapper, WriteError(), writeJSON()

### Community 33 - "pnpm-workspace.yaml"
Cohesion: 0.50
Nodes (3): allowBuilds, esbuild, onlyBuiltDependencies

### Community 34 - "React + TypeScript + Vite"
Cohesion: 0.50
Nodes (3): Expanding the Oxlint configuration, React Compiler, React + TypeScript + Vite

### Community 35 - "ADDED Requirements"
Cohesion: 0.20
Nodes (9): ADDED Requirements, Requirement: Auto-Lock, Bloqueio Manual e Limpeza de Cache, Requirement: MFA TOTP Obrigatório (aal2), Requirement: Recuperação de Senha e Mensagens Seguras, Requirement: Sessão Exclusivamente em Memória e Zero Cadastro Público, Scenario: Inatividade atinge o tempo configurado, Scenario: Inicialização sem persistência local, Scenario: Link de recuperação com token na URL (+1 more)

### Community 39 - "ADDED Requirements"
Cohesion: 0.14
Nodes (13): ADDED Requirements, Requirement: App Shell Responsivo e Acessível, Requirement: Cliente OpenAPI e Formatação BRL, Requirement: Design System e Privacidade de Rede, Requirement: Modo Discreto e Zero PII em Storage, Requirement: Rotas Navegáveis e Estados da Interface, Scenario: Alternar modo discreto, Scenario: Conversão BRL para centavos (+5 more)

### Community 40 - "devDependencies"
Cohesion: 0.12
Nodes (15): jsdom, openapi-typescript, @testing-library/jest-dom, @testing-library/react, @types/node, @types/react, typescript, devDependencies (+7 more)

### Community 41 - "dependencies"
Cohesion: 0.17
Nodes (12): clsx, react-dom, tailwind-merge, dependencies, clsx@^2.1.1, lucide-react@^1.82.0, react@^19.3.1, react-dom@^19.3.1 (+4 more)

### Community 42 - "vitest"
Cohesion: 0.18
Nodes (8): @tailwindcss/vite, vite, @vitejs/plugin-react, vitest, @tailwindcss/vite@^4.3.5, vite@^8.4.0, @vitejs/plugin-react@^6.3.0, vitest@^3.2.4

### Community 43 - "App.tsx"
Cohesion: 0.07
Nodes (35): Requirement: Token Restrito à API Própria e ErrorBoundary Seguro, Scenario: Exceção em componente filho, react, @tanstack/react-query, createAppQueryClient(), AccountsPage, App(), AppProviders() (+27 more)

### Community 44 - "webui.go"
Cohesion: 0.25
Nodes (3): run(), TestEnderecoNaoLoopbackRecusado(), Handler()

### Community 45 - "f01-base-app/proposal.md"
Cohesion: 0.33
Nodes (5): Capabilities, Fora de escopo, O que muda, Por que, Riscos

### Community 46 - "f02-auth-mfa/proposal.md"
Cohesion: 0.33
Nodes (5): Capabilities, Fora de escopo, O que muda, Por que, Riscos

### Community 47 - "D5 — Banco: Supabase Postgres + Auth"
Cohesion: 0.50
Nodes (4): Consequências, Contexto, D5 — Banco: Supabase Postgres + Auth, Decisão

### Community 48 - "scripts"
Cohesion: 0.33
Nodes (6): scripts, build, dev, lint, test, typecheck

### Community 49 - "D7 — Removida"
Cohesion: 0.50
Nodes (4): D7 — Removida, O que era, O que substitui, Por que saiu

### Community 50 - "P2 — Auto-lock por inatividade"
Cohesion: 0.50
Nodes (4): P2 — Auto-lock por inatividade, Por quê, Proposta, Se recusada

### Community 51 - "D2 — Competência de compra no cartão"
Cohesion: 0.50
Nodes (4): Consequências, Contexto, D2 — Competência de compra no cartão, Decisão

### Community 52 - "Decisões — índice"
Cohesion: 0.67
Nodes (3): Decisões — índice, Propostas do Tech Lead (pendentes), Tomadas (D1–D8)

### Community 53 - "DESIGN.md"
Cohesion: 0.50
Nodes (3): 1. Direção Estética: "Digital Bank & Wealth Ledger", 2. Tokens Semânticos, 3. Tipografia, Espaçamento e Movimento

## Knowledge Gaps
- **1 isolated node(s):** `github.com/crvgjj12/hub_invest`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 291 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **12 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `ErrorBoundary` connect `App.tsx` to `f01-base-app/proposal.md`, `f02-auth-mfa/proposal.md`, `ADDED Requirements`?**
  _High betweenness centrality (0.044) - this node is a cross-community bridge._
- **What connects `github.com/crvgjj12/hub_invest` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `ADDED Requirements` be split into smaller, more focused modules?**
  _Cohesion score 0.1111111111111111 - nodes in this community are weakly interconnected._
- **Why does `react` connect `App.tsx` to `dependencies`, `AuthContext.tsx`, `package.json`, `App.tsx`?**
  _High betweenness centrality (0.020) - this node is a cross-community bridge._
- **Should `00-indice.md` be split into smaller, more focused modules?**
  _Cohesion score 0.05555555555555555 - nodes in this community are weakly interconnected._
- **Why does `Requirement: Token Restrito à API Própria e ErrorBoundary Seguro` connect `App.tsx` to `ADDED Requirements`?**
  _High betweenness centrality (0.012) - this node is a cross-community bridge._
- **Should `tasks` be split into smaller, more focused modules?**
  _Cohesion score 0.07386363636363637 - nodes in this community are weakly interconnected._