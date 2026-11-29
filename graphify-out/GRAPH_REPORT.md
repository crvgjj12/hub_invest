# Graph Report - hub_invest-b03  (2026-11-28)

## Corpus Check
- 74 files · ~18,266 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 6 file(s) not represented in the graph (top: (none) 6)

## Summary
- 585 nodes · 953 edges · 47 communities (42 shown, 5 thin omitted)
- Extraction: 92% EXTRACTED · 8% INFERRED · 0% AMBIGUOUS · INFERRED: 73 edges (avg confidence: 0.89)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `594be522`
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
- testing.T
- D5 — Banco: Supabase Postgres + Auth
- P2 — Auto-lock por inatividade
- pnpm-workspace.yaml
- React + TypeScript + Vite
- Decisões — índice
- tsconfig.json
- github.com/crvgjj12/hub_invest
- money_test.go
- Requirement: Compra no cartão cai na fatura correta
- Domínio financeiro (`internal/domain`)
- Design: B03 — Domínio financeiro puro
- D2 — Competência de compra no cartão
- D7 — Removida
- Tarefas: B03 — Domínio financeiro puro
- b03-dominio-financeiro/README.md

## God Nodes (most connected - your core abstractions)
1. `comp()` - 29 edges
2. `Cents` - 24 edges
3. `compilerOptions` - 22 edges
4. `BalanceMonth()` - 15 edges
5. `compilerOptions` - 15 edges
6. `Calendar` - 14 edges
7. `tx()` - 13 edges
8. `Transaction` - 13 edges
9. `ParseBRL()` - 13 edges
10. `InvoiceFor()` - 12 edges

## Surprising Connections (you probably didn't know these)
- `O que muda` --references--> `Cents`  [INFERRED]
  openspec/changes/b03-dominio-financeiro/proposal.md → internal/domain/money.go
- `Trade-off` --references--> `ParseBRL()`  [INFERRED]
  openspec/changes/b03-dominio-financeiro/design.md → internal/domain/money.go
- `Funções` --references--> `SplitInstallments()`  [INFERRED]
  docs/brain/dominio.md → internal/domain/installments.go
- `Implementação` --references--> `SplitInstallments()`  [INFERRED]
  openspec/changes/b03-dominio-financeiro/tasks.md → internal/domain/installments.go
- `Funções` --references--> `ParseBRL()`  [INFERRED]
  docs/brain/dominio.md → internal/domain/money.go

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

## Communities (47 total, 5 thin omitted)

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
Cohesion: 0.09
Nodes (22): Error, Health, HealthStatus, InvalidParamFormatError, MiddlewareFunc, PublicConfig, RequiredHeaderError, RequiredParamError (+14 more)

### Community 6 - "package.json"
Cohesion: 0.06
Nodes (41): openapi-fetch, openapi-typescript, oxlint, react, react-dom, @types/node, @types/react, @types/react-dom (+33 more)

### Community 8 - "main.go"
Cohesion: 0.09
Nodes (18): defaultAddr(), main(), run(), TestEnderecoNaoLoopbackRecusado(), TestRotasRespondem(), Server, allowedHost(), allowedOrigin() (+10 more)

### Community 9 - "00-indice.md"
Cohesion: 0.06
Nodes (30): Comece por aqui, hub_invest — memória do projeto (Vault), Regra de ouro, Fontes, O que não é (Fase 1), O que é, Visão geral, Arquitetura v3 (Go + TypeScript + Supabase) (+22 more)

### Community 10 - "tasks"
Cohesion: 0.07
Nodes (32): cmds, deps, desc, cmds, desc, cmd, ignore_error, platforms (+24 more)

### Community 11 - "compilerOptions"
Cohesion: 0.08
Nodes (23): compilerOptions, allowArbitraryExtensions, allowImportingTsExtensions, erasableSyntaxOnly, exactOptionalPropertyTypes, jsx, lib, module (+15 more)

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
Cohesion: 0.40
Nodes (5): Dados pessoais no computador, Invariantes, Propostas pendentes de decisão (P1–P8), S0 v3 — condições para B01/B02, Segurança — regras e portões

### Community 30 - "testing.T"
Cohesion: 0.09
Nodes (54): Funções, Tipos, Calendar, Card, Cents, InvoiceRef, Kind, MonthBalance (+46 more)

### Community 31 - "D5 — Banco: Supabase Postgres + Auth"
Cohesion: 0.50
Nodes (4): Consequências, Contexto, D5 — Banco: Supabase Postgres + Auth, Decisão

### Community 32 - "P2 — Auto-lock por inatividade"
Cohesion: 0.50
Nodes (4): P2 — Auto-lock por inatividade, Por quê, Proposta, Se recusada

### Community 33 - "pnpm-workspace.yaml"
Cohesion: 0.50
Nodes (3): allowBuilds, esbuild, onlyBuiltDependencies

### Community 34 - "React + TypeScript + Vite"
Cohesion: 0.50
Nodes (3): Expanding the Oxlint configuration, React Compiler, React + TypeScript + Vite

### Community 35 - "Decisões — índice"
Cohesion: 0.67
Nodes (3): Decisões — índice, Propostas do Tech Lead (pendentes), Tomadas (D1–D8)

### Community 39 - "money_test.go"
Cohesion: 0.11
Nodes (23): Installment, Vetor, SplitInstallments(), SumInstallments(), TestSplitInstallmentsCasosDoPlano(), TestSplitInstallmentsRecusa(), TestSplitInstallmentsSomaSempreIgualAoTotal(), allDigits() (+15 more)

### Community 40 - "Requirement: Compra no cartão cai na fatura correta"
Cohesion: 0.06
Nodes (35): ADDED Requirements, Purpose, Requirement: Compra no cartão cai na fatura correta, Requirement: Dinheiro é sempre inteiro em centavos, Requirement: Divisão de parcelas não perde centavo, Requirement: Domínio não depende de I/O, Requirement: Saldos respeitam o tipo e o estado do lançamento, Requirement: Soma que estoura o inteiro vira erro (+27 more)

### Community 41 - "Domínio financeiro (`internal/domain`)"
Cohesion: 0.15
Nodes (10): Domínio financeiro (`internal/domain`), Invariantes provadas por teste, Onde está, Para o Frontend, Capabilities, Fora de escopo, O que muda, Por que (+2 more)

### Community 42 - "Design: B03 — Domínio financeiro puro"
Cohesion: 0.40
Nodes (4): Contexto, Design: B03 — Domínio financeiro puro, Riscos, Trade-off

### Community 43 - "D2 — Competência de compra no cartão"
Cohesion: 0.50
Nodes (4): Consequências, Contexto, D2 — Competência de compra no cartão, Decisão

### Community 44 - "D7 — Removida"
Cohesion: 0.50
Nodes (4): D7 — Removida, O que era, O que substitui, Por que saiu

### Community 45 - "Tarefas: B03 — Domínio financeiro puro"
Cohesion: 0.50
Nodes (3): Tarefas: B03 — Domínio financeiro puro, Testes, Verificação

## Knowledge Gaps
- **1 isolated node(s):** `github.com/crvgjj12/hub_invest`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 280 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **5 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Domínio financeiro (`internal/domain`)` connect `Domínio financeiro (`internal/domain`)` to `testing.T`?**
  _High betweenness centrality (0.160) - this node is a cross-community bridge._
- **Are the 19 inferred relationships involving `comp()` (e.g. with `TestAccountBalance()` and `TestAccountBalanceNegativo()`) actually correct?**
  _`comp()` has 19 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/crvgjj12/hub_invest` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `ADDED Requirements` be split into smaller, more focused modules?**
  _Cohesion score 0.1111111111111111 - nodes in this community are weakly interconnected._
- **Why does `Funções` connect `testing.T` to `Domínio financeiro (`internal/domain`)`, `money_test.go`?**
  _High betweenness centrality (0.097) - this node is a cross-community bridge._
- **Are the 3 inferred relationships involving `Cents` (e.g. with `Tipos` and `O que muda`) actually correct?**
  _`Cents` has 3 INFERRED edges - model-reasoned connections that need verification._
- **Should `api.gen.go` be split into smaller, more focused modules?**
  _Cohesion score 0.09302325581395349 - nodes in this community are weakly interconnected._