# Graph Report - hub_invest-b03  (2026-11-28)

## Corpus Check
<<<<<<< HEAD
- 104 files · ~19,974 words
=======
- 107 files · ~23,354 words
>>>>>>> origin/main
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 6 file(s) not represented in the graph (top: (none) 6)

## Summary
<<<<<<< HEAD
- 638 nodes · 1074 edges · 62 communities (50 shown, 12 thin omitted)
- Extraction: 98% EXTRACTED · 2% INFERRED · 0% AMBIGUOUS · INFERRED: 23 edges (avg confidence: 0.88)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `40834773`
=======
- 725 nodes · 1275 edges · 56 communities (47 shown, 9 thin omitted)
- Extraction: 94% EXTRACTED · 6% INFERRED · 0% AMBIGUOUS · INFERRED: 80 edges (avg confidence: 0.89)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `b39d476f`
>>>>>>> origin/main
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- hub_invest — instruções para agentes
- ADDED Requirements
- Proposta: Fase 1 (MVP) do hub_invest
- Design: Fase 1 (MVP) do hub_invest — v3
- Tarefas: Fase 1 (MVP) do hub_invest — v3
- api.gen.go
- package.json
- fase-1-mvp/README.md
- testing.T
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
<<<<<<< HEAD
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
=======
- testing.T
- Requirement: Compra no cartão cai na fatura correta
- f01-base-app/proposal.md
- pnpm-workspace.yaml
- React + TypeScript + Vite
- Design: B03 — Domínio financeiro puro
- tsconfig.json
- github.com/crvgjj12/hub_invest
- money_test.go
- Requirement: Compra no cartão cai na fatura correta
- Domínio financeiro (`internal/domain`)
- Design: B03 — Domínio financeiro puro
- D5 — Banco: Supabase Postgres + Auth
- D7 — Removida
- Tarefas: B03 — Domínio financeiro puro
- b03-dominio-financeiro/README.md
- D7 — Removida
- scripts
- P2 — Auto-lock por inatividade
- Tarefas: B03 — Domínio financeiro puro
- D2 — Competência de compra no cartão
- Decisões — índice
- DESIGN.md
- b03-dominio-financeiro/README.md
>>>>>>> origin/main
- f01-base-app/design.md
- PublicConfig
- RequiredHeaderError
- UnescapedCookieParamError
- UnmarshalingParamError
- tailwindcss
- @types/react-dom

## God Nodes (most connected - your core abstractions)
<<<<<<< HEAD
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
=======
1. `comp()` - 29 edges
2. `Cents` - 25 edges
3. `compilerOptions` - 24 edges
4. `cn()` - 19 edges
5. `EmptyState()` - 16 edges
6. `BalanceMonth()` - 15 edges
7. `compilerOptions` - 15 edges
8. `Calendar` - 14 edges
9. `react` - 14 edges
10. `tx()` - 13 edges
>>>>>>> origin/main

## Surprising Connections (you probably didn't know these)
- `Onda 1 — domínio e front` --references--> `Cents`  [INFERRED]
  docs/brain/status-fases.md → internal/domain/money.go
- `O que muda` --references--> `Cents`  [INFERRED]
  openspec/changes/b03-dominio-financeiro/proposal.md → internal/domain/money.go
- `Trade-off` --references--> `ParseBRL()`  [INFERRED]
  openspec/changes/b03-dominio-financeiro/design.md → internal/domain/money.go
- `O que muda` --references--> `ErrorBoundary`  [INFERRED]
  openspec/changes/f01-base-app/proposal.md → web/src/components/ui/ErrorBoundary.tsx
- `O que muda` --references--> `ErrorBoundary`  [INFERRED]
  openspec/changes/f02-auth-mfa/proposal.md → web/src/components/ui/ErrorBoundary.tsx
- `Requirement: Rotas Navegáveis e Estados da Interface` --references--> `ErrorBoundary`  [INFERRED]
  openspec/changes/f01-base-app/specs/base-app/spec.md → web/src/components/ui/ErrorBoundary.tsx
<<<<<<< HEAD
- `Scenario: Exceção em componente filho` --references--> `ErrorBoundary`  [INFERRED]
  openspec/changes/f02-auth-mfa/specs/auth-mfa/spec.md → web/src/components/ui/ErrorBoundary.tsx
- `Decisões técnicas` --references--> `PublicConfig`  [INFERRED]
  openspec/changes/f02-auth-mfa/design.md → internal/httpapi/api.gen.go
=======
>>>>>>> origin/main

## Import Cycles
- 2-file cycle: `internal/domain/balances_test.go -> internal/domain/installments_test.go -> internal/domain/balances_test.go`
- 2-file cycle: `internal/domain/balances_test.go -> internal/domain/invoice_test.go -> internal/domain/balances_test.go`
- 2-file cycle: `internal/domain/balances_test.go -> internal/domain/money_test.go -> internal/domain/balances_test.go`
- 2-file cycle: `internal/domain/balances_test.go -> internal/domain/overflow_test.go -> internal/domain/balances_test.go`
- 2-file cycle: `internal/domain/installments_test.go -> internal/domain/invoice_test.go -> internal/domain/installments_test.go`
- 2-file cycle: `internal/domain/installments_test.go -> internal/domain/money_test.go -> internal/domain/installments_test.go`
- 2-file cycle: `internal/domain/installments_test.go -> internal/domain/overflow_test.go -> internal/domain/installments_test.go`
- 2-file cycle: `internal/domain/invoice_test.go -> internal/domain/money_test.go -> internal/domain/invoice_test.go`
- 2-file cycle: `internal/domain/invoice_test.go -> internal/domain/overflow_test.go -> internal/domain/invoice_test.go`
- 2-file cycle: `internal/domain/money_test.go -> internal/domain/overflow_test.go -> internal/domain/money_test.go`
- 3-file cycle: `internal/domain/balances_test.go -> internal/domain/installments_test.go -> internal/domain/money_test.go -> internal/domain/balances_test.go`
- 3-file cycle: `internal/domain/balances_test.go -> internal/domain/invoice_test.go -> internal/domain/money_test.go -> internal/domain/balances_test.go`
- 3-file cycle: `internal/domain/balances_test.go -> internal/domain/overflow_test.go -> internal/domain/money_test.go -> internal/domain/balances_test.go`
- 3-file cycle: `internal/domain/balances_test.go -> internal/domain/money_test.go -> internal/domain/installments_test.go -> internal/domain/balances_test.go`
- 3-file cycle: `internal/domain/installments_test.go -> internal/domain/invoice_test.go -> internal/domain/money_test.go -> internal/domain/installments_test.go`
- 3-file cycle: `internal/domain/installments_test.go -> internal/domain/overflow_test.go -> internal/domain/money_test.go -> internal/domain/installments_test.go`
- 3-file cycle: `internal/domain/balances_test.go -> internal/domain/money_test.go -> internal/domain/invoice_test.go -> internal/domain/balances_test.go`
- 3-file cycle: `internal/domain/installments_test.go -> internal/domain/money_test.go -> internal/domain/invoice_test.go -> internal/domain/installments_test.go`
- 3-file cycle: `internal/domain/invoice_test.go -> internal/domain/overflow_test.go -> internal/domain/money_test.go -> internal/domain/invoice_test.go`
- 3-file cycle: `internal/domain/balances_test.go -> internal/domain/money_test.go -> internal/domain/overflow_test.go -> internal/domain/balances_test.go`

<<<<<<< HEAD
## Communities (62 total, 12 thin omitted)
=======
## Communities (56 total, 9 thin omitted)
>>>>>>> origin/main

### Community 0 - "hub_invest — instruções para agentes"
Cohesion: 0.20
Nodes (9): 1. Dinheiro, datas e entrada, 2. Git e branches, 3. Ferramentas, Antes de começar, Ao terminar, Estado atual, Estrutura, hub_invest — instruções para agentes (+1 more)

### Community 1 - "ADDED Requirements"
Cohesion: 0.11
Nodes (17): ADDED Requirements, Purpose, Requirement: Configuração de projeto validada pelo OpenSpec, Requirement: Dados pessoais nunca entram no controle de versão, Requirement: Ferramentas de análise não leem dados pessoais, Requirement: Nenhum dado financeiro em disco local, Requirement: Trabalho em branch própria, Scenario: Arquivo HTML antigo ignorado (+9 more)

### Community 2 - "Proposta: Fase 1 (MVP) do hub_invest"
Cohesion: 0.29
Nodes (6): Capabilities, Fora de escopo (Fase 1), O que muda (v3), Por que, Proposta: Fase 1 (MVP) do hub_invest, Riscos

### Community 3 - "Design: Fase 1 (MVP) do hub_invest — v3"
Cohesion: 0.33
Nodes (5): Contexto, Decisões, Design: Fase 1 (MVP) do hub_invest — v3, Pendências que travam o código, Riscos

### Community 4 - "Tarefas: Fase 1 (MVP) do hub_invest — v3"
Cohesion: 0.33
Nodes (5): Condições herdadas do S0 v3 (para B01/B02), Onda 0 — setup, Onda 1 — domínio e base de dados, Ondas 2–5, Tarefas: Fase 1 (MVP) do hub_invest — v3

### Community 5 - "api.gen.go"
<<<<<<< HEAD
Cohesion: 0.20
Nodes (14): Error, Health, HealthStatus, MiddlewareFunc, RequiredParamError, ServeMux, ServerInterface, StdHTTPServerOptions (+6 more)
=======
Cohesion: 0.05
Nodes (40): defaultAddr(), main(), run(), TestEnderecoNaoLoopbackRecusado(), TestRotasRespondem(), Error, Health, HealthStatus (+32 more)
>>>>>>> origin/main

### Community 6 - "package.json"
Cohesion: 0.17
Nodes (11): openapi-fetch, oxlint, openapi-fetch@^0.17.0, oxlint@^1.94.0, engines, node, name, packageManager (+3 more)

<<<<<<< HEAD
### Community 8 - "main.go"
Cohesion: 0.16
Nodes (5): defaultAddr(), main(), allowedHost(), allowedOrigin(), withOriginCheck()

### Community 9 - "00-indice.md"
Cohesion: 0.06
Nodes (31): Comece por aqui, hub_invest — memória do projeto (Vault), Regra de ouro, Fontes, O que não é (Fase 1), O que é, Visão geral, Arquitetura v3 (Go + TypeScript + Supabase) (+23 more)
=======
### Community 8 - "testing.T"
Cohesion: 0.06
Nodes (77): Funções, Tipos, Calendar, Card, Cents, Installment, InvoiceRef, Kind (+69 more)

### Community 9 - "00-indice.md"
Cohesion: 0.04
Nodes (40): Comece por aqui, hub_invest — memória do projeto (Vault), Regra de ouro, Fontes, O que não é (Fase 1), O que é, Visão geral, Arquitetura v3 (Go + TypeScript + Supabase) (+32 more)
>>>>>>> origin/main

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

<<<<<<< HEAD
### Community 30 - "App.tsx"
Cohesion: 0.10
Nodes (38): lucide-react, react-router, apiClient, AppShell(), AUTOLOCK_OPTIONS, NAV_ITEMS, Button(), ButtonProps (+30 more)

### Community 31 - "server_test.go"
Cohesion: 0.27
Nodes (9): TestRotasRespondem(), New(), do(), TestHealth(), TestHostEstranhoRecusado(), TestOriginEstranhoRecusado(), TestOriginLocalAceito(), TestPublicConfigAusente() (+1 more)

### Community 32 - "net/http.ResponseWriter"
Cohesion: 0.38
Nodes (4): Server, ServerInterfaceWrapper, WriteError(), writeJSON()
=======
### Community 30 - "testing.T"
Cohesion: 0.06
Nodes (63): lucide-react, react, react-router, @tanstack/react-query, apiClient, createAppQueryClient(), AccountsPage, App() (+55 more)

### Community 31 - "Requirement: Compra no cartão cai na fatura correta"
Cohesion: 0.06
Nodes (35): ADDED Requirements, Purpose, Requirement: Compra no cartão cai na fatura correta, Requirement: Dinheiro é sempre inteiro em centavos, Requirement: Divisão de parcelas não perde centavo, Requirement: Domínio não depende de I/O, Requirement: Saldos respeitam o tipo e o estado do lançamento, Requirement: Soma que estoura o inteiro vira erro (+27 more)

### Community 32 - "f01-base-app/proposal.md"
Cohesion: 0.33
Nodes (5): Capabilities, Fora de escopo, O que muda, Por que, Riscos
>>>>>>> origin/main

### Community 33 - "pnpm-workspace.yaml"
Cohesion: 0.50
Nodes (3): allowBuilds, esbuild, onlyBuiltDependencies

### Community 34 - "React + TypeScript + Vite"
Cohesion: 0.50
Nodes (3): Expanding the Oxlint configuration, React Compiler, React + TypeScript + Vite

<<<<<<< HEAD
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
=======
### Community 35 - "Design: B03 — Domínio financeiro puro"
Cohesion: 0.40
Nodes (4): Contexto, Design: B03 — Domínio financeiro puro, Riscos, Trade-off

### Community 39 - "money_test.go"
Cohesion: 0.14
Nodes (13): ADDED Requirements, Requirement: App Shell Responsivo e Acessível, Requirement: Cliente OpenAPI e Formatação BRL, Requirement: Design System e Privacidade de Rede, Requirement: Modo Discreto e Zero PII em Storage, Requirement: Rotas Navegáveis e Estados da Interface, Scenario: Alternar modo discreto, Scenario: Conversão BRL para centavos (+5 more)

### Community 40 - "Requirement: Compra no cartão cai na fatura correta"
Cohesion: 0.14
Nodes (13): jsdom, openapi-fetch, tailwindcss, @testing-library/jest-dom, @types/node, @types/react, devDependencies, jsdom@^31.0.1 (+5 more)

### Community 41 - "Domínio financeiro (`internal/domain`)"
Cohesion: 0.18
Nodes (11): clsx, react-dom, tailwind-merge, dependencies, clsx@^2.1.1, lucide-react@^1.82.0, react@^19.3.1, react-dom@^19.3.1 (+3 more)
>>>>>>> origin/main

### Community 42 - "Design: B03 — Domínio financeiro puro"
Cohesion: 0.18
Nodes (8): @tailwindcss/vite, vite, @vitejs/plugin-react, vitest, @tailwindcss/vite@^4.3.5, vite@^8.4.0, @vitejs/plugin-react@^6.3.0, vitest@^3.2.4

<<<<<<< HEAD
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
=======
### Community 43 - "D5 — Banco: Supabase Postgres + Auth"
Cohesion: 0.50
Nodes (4): Consequências, Contexto, D5 — Banco: Supabase Postgres + Auth, Decisão

### Community 47 - "D7 — Removida"
Cohesion: 0.50
Nodes (4): D7 — Removida, O que era, O que substitui, Por que saiu
>>>>>>> origin/main

### Community 48 - "scripts"
Cohesion: 0.33
Nodes (6): scripts, build, dev, lint, test, typecheck

<<<<<<< HEAD
### Community 49 - "D7 — Removida"
Cohesion: 0.50
Nodes (4): D7 — Removida, O que era, O que substitui, Por que saiu

### Community 50 - "P2 — Auto-lock por inatividade"
Cohesion: 0.50
Nodes (4): P2 — Auto-lock por inatividade, Por quê, Proposta, Se recusada

=======
### Community 49 - "P2 — Auto-lock por inatividade"
Cohesion: 0.50
Nodes (4): P2 — Auto-lock por inatividade, Por quê, Proposta, Se recusada

### Community 50 - "Tarefas: B03 — Domínio financeiro puro"
Cohesion: 0.50
Nodes (3): Tarefas: B03 — Domínio financeiro puro, Testes, Verificação

>>>>>>> origin/main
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
<<<<<<< HEAD
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 291 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **12 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.
=======
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 314 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **9 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.
>>>>>>> origin/main

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

<<<<<<< HEAD
- **Why does `ErrorBoundary` connect `App.tsx` to `f01-base-app/proposal.md`, `f02-auth-mfa/proposal.md`, `ADDED Requirements`?**
  _High betweenness centrality (0.044) - this node is a cross-community bridge._
=======
- **Why does `Cents` connect `testing.T` to `00-indice.md`?**
  _High betweenness centrality (0.091) - this node is a cross-community bridge._
- **Are the 19 inferred relationships involving `comp()` (e.g. with `TestAccountBalance()` and `TestAccountBalanceNegativo()`) actually correct?**
  _`comp()` has 19 INFERRED edges - model-reasoned connections that need verification._
>>>>>>> origin/main
- **What connects `github.com/crvgjj12/hub_invest` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `ADDED Requirements` be split into smaller, more focused modules?**
  _Cohesion score 0.1111111111111111 - nodes in this community are weakly interconnected._
<<<<<<< HEAD
- **Why does `react` connect `App.tsx` to `dependencies`, `AuthContext.tsx`, `package.json`, `App.tsx`?**
  _High betweenness centrality (0.020) - this node is a cross-community bridge._
- **Should `00-indice.md` be split into smaller, more focused modules?**
  _Cohesion score 0.05555555555555555 - nodes in this community are weakly interconnected._
- **Why does `Requirement: Token Restrito à API Própria e ErrorBoundary Seguro` connect `App.tsx` to `ADDED Requirements`?**
  _High betweenness centrality (0.012) - this node is a cross-community bridge._
- **Should `tasks` be split into smaller, more focused modules?**
  _Cohesion score 0.07386363636363637 - nodes in this community are weakly interconnected._
=======
- **Why does `Onda 1 — domínio e front` connect `00-indice.md` to `testing.T`?**
  _High betweenness centrality (0.080) - this node is a cross-community bridge._
- **Are the 4 inferred relationships involving `Cents` (e.g. with `Tipos` and `Onda 1 — domínio e front`) actually correct?**
  _`Cents` has 4 INFERRED edges - model-reasoned connections that need verification._
- **Should `api.gen.go` be split into smaller, more focused modules?**
  _Cohesion score 0.050286058416139714 - nodes in this community are weakly interconnected._
>>>>>>> origin/main
