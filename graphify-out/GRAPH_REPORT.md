# Graph Report - hub_invest  (2026-11-28)

## Corpus Check
- 122 files · ~28,697 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 5 file(s) not represented in the graph (top: (none) 5)

## Summary
- 804 nodes · 1503 edges · 71 communities (57 shown, 14 thin omitted)
- Extraction: 94% EXTRACTED · 6% INFERRED · 0% AMBIGUOUS · INFERRED: 86 edges (avg confidence: 0.89)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `6d5310b3`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- App.tsx
- testing.T
- ErrorBoundary
- AuthContext.tsx
- Requirement: Compra no cartão cai na fatura correta
- tasks
- compilerOptions
- main.go
- api.gen.go
- ADDED Requirements
- compilerOptions
- devDependencies
- server_test.go
- net/http.ResponseWriter
- package.json
- _indice.md
- dependencies
- vitest
- hub_invest — instruções para agentes
- Status das fases
- oapi-codegen.yaml
- server.go
- 00-indice.md
- Como sincronizar este Vault
- Domínio financeiro (`internal/domain`)
- Proposta: Fase 1 (MVP) do hub_invest
- Arquitetura v3 (Go + TypeScript + Supabase)
- Como rodar e buildar
- Proposta: B03 — Domínio financeiro puro
- Design: Fase 1 (MVP) do hub_invest — v3
- Tarefas: Fase 1 (MVP) do hub_invest — v3
- .oxlintrc.json
- scripts
- D1 — Compra no cartão e fechamento da fatura
- D4 — Status da transação
- D6 — O que fica no disco local
- D8 — Cartão Inter: `myFuel`, `myMarket`, `myNaofixos`
- P1 — Sessão do `supabase-js` só em memória
- P3 — Cadastro público desligado
- P4 — MFA TOTP obrigatório
- P5 — Porta local fixa e configurável
- P6 — Só chaves JWT assimétricas
- P7 — Chaves estrangeiras compostas com `user_id`
- P8 — Credencial de migração não fica no disco
- Segurança — regras e portões
- Tarefas — mapa e dependências
- Design: B03 — Domínio financeiro puro
- Visão geral
- D2 — Competência de compra no cartão
- D5 — Banco: Supabase Postgres + Auth
- D7 — Removida
- P2 — Auto-lock por inatividade
- Tarefas: B03 — Domínio financeiro puro
- DESIGN.md
- pnpm-workspace.yaml
- React + TypeScript + Vite
- Decisões — índice
- InvalidParamFormatError
- PublicConfig
- RequiredHeaderError
- UnescapedCookieParamError
- UnmarshalingParamError
- tsconfig.json
- b03-dominio-financeiro/README.md
- f01-base-app/design.md
- fase-1-mvp/README.md
- openapi-typescript
- @testing-library/react
- typescript
- github.com/crvgjj12/hub_invest

## God Nodes (most connected - your core abstractions)
1. `comp()` - 29 edges
2. `Cents` - 25 edges
3. `compilerOptions` - 24 edges
4. `cn()` - 19 edges
5. `react` - 18 edges
6. `AppRoutes()` - 16 edges
7. `EmptyState()` - 16 edges
8. `BalanceMonth()` - 15 edges
9. `ErrorBoundary` - 15 edges
10. `AuthProvider()` - 15 edges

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

## Communities (71 total, 14 thin omitted)

### Community 0 - "App.tsx"
Cohesion: 0.06
Nodes (71): lucide-react, react, react-router, @tanstack/react-query, apiClient, createAppQueryClient(), AccountsPage, App() (+63 more)

### Community 1 - "testing.T"
Cohesion: 0.06
Nodes (77): Funções, Tipos, Calendar, Card, Cents, Installment, InvoiceRef, Kind (+69 more)

### Community 2 - "ErrorBoundary"
Cohesion: 0.05
Nodes (35): Capabilities, Fora de escopo, O que muda, Por que, Riscos, ADDED Requirements, Requirement: App Shell Responsivo e Acessível, Requirement: Cliente OpenAPI e Formatação BRL (+27 more)

### Community 3 - "AuthContext.tsx"
Cohesion: 0.09
Nodes (35): @supabase/supabase-js, @supabase/supabase-js@^2.119.2, getApiAccessToken(), notifyUnauthorized(), setApiAccessToken(), setOnUnauthorized(), authMiddleware, components (+27 more)

### Community 4 - "Requirement: Compra no cartão cai na fatura correta"
Cohesion: 0.06
Nodes (35): ADDED Requirements, Purpose, Requirement: Compra no cartão cai na fatura correta, Requirement: Dinheiro é sempre inteiro em centavos, Requirement: Divisão de parcelas não perde centavo, Requirement: Domínio não depende de I/O, Requirement: Saldos respeitam o tipo e o estado do lançamento, Requirement: Soma que estoura o inteiro vira erro (+27 more)

### Community 5 - "tasks"
Cohesion: 0.07
Nodes (32): cmds, deps, desc, cmds, desc, cmd, ignore_error, platforms (+24 more)

### Community 6 - "compilerOptions"
Cohesion: 0.08
Nodes (25): compilerOptions, allowArbitraryExtensions, allowImportingTsExtensions, baseUrl, erasableSyntaxOnly, exactOptionalPropertyTypes, jsx, lib (+17 more)

### Community 7 - "main.go"
Cohesion: 0.13
Nodes (5): defaultAddr(), main(), run(), TestEnderecoNaoLoopbackRecusado(), Handler()

### Community 8 - "api.gen.go"
Cohesion: 0.22
Nodes (13): Error, Health, HealthStatus, MiddlewareFunc, RequiredParamError, ServeMux, ServerInterface, StdHTTPServerOptions (+5 more)

### Community 9 - "ADDED Requirements"
Cohesion: 0.11
Nodes (17): ADDED Requirements, Purpose, Requirement: Configuração de projeto validada pelo OpenSpec, Requirement: Dados pessoais nunca entram no controle de versão, Requirement: Ferramentas de análise não leem dados pessoais, Requirement: Nenhum dado financeiro em disco local, Requirement: Trabalho em branch própria, Scenario: Arquivo HTML antigo ignorado (+9 more)

### Community 10 - "compilerOptions"
Cohesion: 0.12
Nodes (16): compilerOptions, allowImportingTsExtensions, erasableSyntaxOnly, lib, module, moduleDetection, noEmit, noFallthroughCasesInSwitch (+8 more)

### Community 11 - "devDependencies"
Cohesion: 0.14
Nodes (13): jsdom, openapi-fetch, tailwindcss, @testing-library/jest-dom, @types/node, @types/react, devDependencies, jsdom@^31.0.1 (+5 more)

### Community 12 - "server_test.go"
Cohesion: 0.27
Nodes (7): do(), TestHealth(), TestHostEstranhoRecusado(), TestOriginEstranhoRecusado(), TestOriginLocalAceito(), TestPublicConfigAusente(), TestPublicConfigSoOPublico()

### Community 13 - "net/http.ResponseWriter"
Cohesion: 0.38
Nodes (4): Server, ServerInterfaceWrapper, WriteError(), writeJSON()

### Community 14 - "package.json"
Cohesion: 0.17
Nodes (11): oxlint, @types/react-dom, oxlint@^1.94.0, @types/react-dom@^19.3.0, engines, node, name, packageManager (+3 more)

### Community 15 - "_indice.md"
Cohesion: 0.25
Nodes (4): Consequências, Contexto, D3 — Pagar fatura é transferência, Decisão

### Community 16 - "dependencies"
Cohesion: 0.18
Nodes (11): clsx, react-dom, tailwind-merge, dependencies, clsx@^2.1.1, lucide-react@^1.82.0, react@^19.3.1, react-dom@^19.3.1 (+3 more)

### Community 17 - "vitest"
Cohesion: 0.18
Nodes (8): @tailwindcss/vite, vite, @vitejs/plugin-react, vitest, @tailwindcss/vite@^4.3.5, vite@^8.4.0, @vitejs/plugin-react@^6.3.0, vitest@^3.2.4

### Community 18 - "hub_invest — instruções para agentes"
Cohesion: 0.20
Nodes (9): 1. Dinheiro, datas e entrada, 2. Git e branches, 3. Ferramentas, Antes de começar, Ao terminar, Estado atual, Estrutura, hub_invest — instruções para agentes (+1 more)

### Community 19 - "Status das fases"
Cohesion: 0.22
Nodes (9): Ambiente instalado, Bloqueios atuais, Liberado agora, Onda 0 — setup, Onda 1 — domínio e front, Onda 2 — Frontend, Status das fases, Verificado em B00B (+1 more)

### Community 20 - "oapi-codegen.yaml"
Cohesion: 0.25
Nodes (7): generate, models, std-http-server, output, output-options, skip-prune, package

### Community 21 - "server.go"
Cohesion: 0.43
Nodes (6): TestRotasRespondem(), allowedHost(), allowedOrigin(), New(), NewHandler(), withOriginCheck()

### Community 22 - "00-indice.md"
Cohesion: 0.33
Nodes (3): Comece por aqui, hub_invest — memória do projeto (Vault), Regra de ouro

### Community 23 - "Como sincronizar este Vault"
Cohesion: 0.29
Nodes (6): Como, Como sincronizar este Vault, Estado padrão do Obsidian no Git, O que atualizar, Proibido, Quando atualizar

### Community 24 - "Domínio financeiro (`internal/domain`)"
Cohesion: 0.29
Nodes (5): Domínio financeiro (`internal/domain`), Invariantes provadas por teste, Onde está, Para o Frontend, Riscos

### Community 25 - "Proposta: Fase 1 (MVP) do hub_invest"
Cohesion: 0.29
Nodes (6): Capabilities, Fora de escopo (Fase 1), O que muda (v3), Por que, Proposta: Fase 1 (MVP) do hub_invest, Riscos

### Community 26 - "Arquitetura v3 (Go + TypeScript + Supabase)"
Cohesion: 0.33
Nodes (5): Arquitetura v3 (Go + TypeScript + Supabase), Fluxo de uma requisição, Onde mora cada segredo, Peças, Regra central

### Community 27 - "Como rodar e buildar"
Cohesion: 0.33
Nodes (5): Comandos, Como rodar e buildar, Dev com hot reload, Notas, Pré-requisitos

### Community 28 - "Proposta: B03 — Domínio financeiro puro"
Cohesion: 0.33
Nodes (5): Capabilities, Fora de escopo, O que muda, Por que, Proposta: B03 — Domínio financeiro puro

### Community 29 - "Design: Fase 1 (MVP) do hub_invest — v3"
Cohesion: 0.33
Nodes (5): Contexto, Decisões, Design: Fase 1 (MVP) do hub_invest — v3, Pendências que travam o código, Riscos

### Community 30 - "Tarefas: Fase 1 (MVP) do hub_invest — v3"
Cohesion: 0.33
Nodes (5): Condições herdadas do S0 v3 (para B01/B02), Onda 0 — setup, Onda 1 — domínio e base de dados, Ondas 2–5, Tarefas: Fase 1 (MVP) do hub_invest — v3

### Community 31 - ".oxlintrc.json"
Cohesion: 0.33
Nodes (5): plugins, rules, react/only-export-components, react/rules-of-hooks, $schema

### Community 32 - "scripts"
Cohesion: 0.33
Nodes (6): scripts, build, dev, lint, test, typecheck

### Community 33 - "D1 — Compra no cartão e fechamento da fatura"
Cohesion: 0.40
Nodes (4): Consequências, Contexto, D1 — Compra no cartão e fechamento da fatura, Decisão

### Community 34 - "D4 — Status da transação"
Cohesion: 0.40
Nodes (4): Consequências, Contexto, D4 — Status da transação, Decisão

### Community 35 - "D6 — O que fica no disco local"
Cohesion: 0.40
Nodes (4): Consequências, Contexto, D6 — O que fica no disco local, Decisão

### Community 36 - "D8 — Cartão Inter: `myFuel`, `myMarket`, `myNaofixos`"
Cohesion: 0.40
Nodes (4): Consequências, Contexto, D8 — Cartão Inter: `myFuel`, `myMarket`, `myNaofixos`, Decisão

### Community 37 - "P1 — Sessão do `supabase-js` só em memória"
Cohesion: 0.40
Nodes (4): P1 — Sessão do `supabase-js` só em memória, Por quê, Proposta, Se recusada

### Community 38 - "P3 — Cadastro público desligado"
Cohesion: 0.40
Nodes (4): P3 — Cadastro público desligado, Por quê, Proposta, Se recusada

### Community 39 - "P4 — MFA TOTP obrigatório"
Cohesion: 0.40
Nodes (4): Consequências se aprovada, P4 — MFA TOTP obrigatório, Por quê, Proposta

### Community 40 - "P5 — Porta local fixa e configurável"
Cohesion: 0.40
Nodes (4): Consequências, P5 — Porta local fixa e configurável, Por quê, Proposta

### Community 41 - "P6 — Só chaves JWT assimétricas"
Cohesion: 0.40
Nodes (4): Consequências, P6 — Só chaves JWT assimétricas, Por quê, Proposta

### Community 42 - "P7 — Chaves estrangeiras compostas com `user_id`"
Cohesion: 0.40
Nodes (4): Consequências, P7 — Chaves estrangeiras compostas com `user_id`, Por quê, Proposta

### Community 43 - "P8 — Credencial de migração não fica no disco"
Cohesion: 0.40
Nodes (4): Consequências, P8 — Credencial de migração não fica no disco, Por quê, Proposta

### Community 44 - "Segurança — regras e portões"
Cohesion: 0.40
Nodes (5): Dados pessoais no computador, Invariantes, Propostas pendentes de decisão (P1–P8), S0 v3 — condições para B01/B02, Segurança — regras e portões

### Community 45 - "Tarefas — mapa e dependências"
Cohesion: 0.40
Nodes (5): API, Domínio e dados, Ordem de execução, Setup, Tarefas — mapa e dependências

### Community 46 - "Design: B03 — Domínio financeiro puro"
Cohesion: 0.40
Nodes (4): Contexto, Design: B03 — Domínio financeiro puro, Riscos, Trade-off

### Community 47 - "Visão geral"
Cohesion: 0.50
Nodes (4): Fontes, O que não é (Fase 1), O que é, Visão geral

### Community 48 - "D2 — Competência de compra no cartão"
Cohesion: 0.50
Nodes (4): Consequências, Contexto, D2 — Competência de compra no cartão, Decisão

### Community 49 - "D5 — Banco: Supabase Postgres + Auth"
Cohesion: 0.50
Nodes (4): Consequências, Contexto, D5 — Banco: Supabase Postgres + Auth, Decisão

### Community 50 - "D7 — Removida"
Cohesion: 0.50
Nodes (4): D7 — Removida, O que era, O que substitui, Por que saiu

### Community 51 - "P2 — Auto-lock por inatividade"
Cohesion: 0.50
Nodes (4): P2 — Auto-lock por inatividade, Por quê, Proposta, Se recusada

### Community 52 - "Tarefas: B03 — Domínio financeiro puro"
Cohesion: 0.50
Nodes (3): Tarefas: B03 — Domínio financeiro puro, Testes, Verificação

### Community 53 - "DESIGN.md"
Cohesion: 0.50
Nodes (3): 1. Direção Estética: "Digital Bank & Wealth Ledger", 2. Tokens Semânticos, 3. Tipografia, Espaçamento e Movimento

### Community 54 - "pnpm-workspace.yaml"
Cohesion: 0.50
Nodes (3): allowBuilds, esbuild, onlyBuiltDependencies

### Community 55 - "React + TypeScript + Vite"
Cohesion: 0.50
Nodes (3): Expanding the Oxlint configuration, React Compiler, React + TypeScript + Vite

### Community 56 - "Decisões — índice"
Cohesion: 0.67
Nodes (3): Decisões — índice, Propostas do Tech Lead (pendentes), Tomadas (D1–D8)

## Knowledge Gaps
- **1 isolated node(s):** `github.com/crvgjj12/hub_invest`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 337 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **14 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Domínio financeiro (`internal/domain`)` connect `Domínio financeiro (`internal/domain`)` to `testing.T`?**
  _High betweenness centrality (0.072) - this node is a cross-community bridge._
- **Are the 19 inferred relationships involving `comp()` (e.g. with `TestAccountBalance()` and `TestAccountBalanceNegativo()`) actually correct?**
  _`comp()` has 19 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/crvgjj12/hub_invest` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `App.tsx` be split into smaller, more focused modules?**
  _Cohesion score 0.05654712260216847 - nodes in this community are weakly interconnected._
- **Why does `Funções` connect `testing.T` to `Domínio financeiro (`internal/domain`)`?**
  _High betweenness centrality (0.049) - this node is a cross-community bridge._
- **Are the 4 inferred relationships involving `Cents` (e.g. with `Tipos` and `Onda 1 — domínio e front`) actually correct?**
  _`Cents` has 4 INFERRED edges - model-reasoned connections that need verification._
- **Should `testing.T` be split into smaller, more focused modules?**
  _Cohesion score 0.06074766355140187 - nodes in this community are weakly interconnected._