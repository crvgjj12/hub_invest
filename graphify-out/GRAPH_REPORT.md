# Graph Report - hub_invest-b04a  (2026-11-28)

## Corpus Check
- 118 files · ~43,805 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 6 file(s) not represented in the graph (top: (none) 6)

## Summary
- 1039 nodes · 2230 edges · 74 communities (63 shown, 11 thin omitted)
- Extraction: 90% EXTRACTED · 10% INFERRED · 0% AMBIGUOUS · INFERRED: 228 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `496673a9`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- hub_invest — instruções para agentes
- ADDED Requirements
- Proposta: Fase 1 (MVP) do hub_invest
- Design: Fase 1 (MVP) do hub_invest — v3
- Tarefas: Fase 1 (MVP) do hub_invest — v3
- server.go
- net/http.ResponseWriter
- fase-1-mvp/README.md
- money_test.go
- Domínio financeiro (`internal/domain`)
- tasks
- compilerOptions
- compilerOptions
- _indice.md
- D7-removida.md
- oapi-codegen.yaml
- Como rodar e buildar
- .oxlintrc.json
- client.ts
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
- Requirement: Compra no cartão cai na fatura correta
- f01-base-app/proposal.md
- pnpm-workspace.yaml
- React + TypeScript + Vite
- api.gen.go
- tsconfig.json
- github.com/crvgjj12/hub_invest
- ADDED Requirements
- package.json
- dependencies
- ADDED Requirements
- testing.T
- invoice_test.go
- BalanceMonth
- DashboardPage.tsx
- 00-indice.md
- Transaction
- Competencia
- Tarefas: B03 — Domínio financeiro puro
- Uuid
- contract_dto_test.go
- DESIGN.md
- b03-dominio-financeiro/README.md
- f01-base-app/design.md
- AppShell.tsx
- Design: B04a — Contrato OpenAPI
- StateViews.tsx
- react
- Tarefas — mapa e dependências
- ThemeContext.tsx
- status-fases.md
- installments_test.go
- LegacyImportItem
- ErrorBoundary
- Proposta: B04a — Contrato OpenAPI da Fase 1
- Como sincronizar este Vault
- CategoryKind
- InvalidParamFormatError
- RequiredHeaderError
- UnescapedCookieParamError
- UnmarshalingParamError
- b04a-contrato-api/README.md

## God Nodes (most connected - your core abstractions)
1. `ServerInterface` - 46 edges
2. `HandlerWithOptions()` - 46 edges
3. `ServerInterfaceWrapper` - 44 edges
4. `notImplemented()` - 42 edges
5. `Id` - 41 edges
6. `Server` - 41 edges
7. `comp()` - 29 edges
8. `compilerOptions` - 24 edges
9. `cn()` - 19 edges
10. `Uuid` - 18 edges

## Surprising Connections (you probably didn't know these)
- `Tipos` --references--> `InvoiceRef`  [INFERRED]
  docs/brain/dominio.md → internal/domain/invoice.go
- `Middleware` --references--> `withAuth()`  [INFERRED]
  openspec/changes/b04a-contrato-api/design.md → internal/httpapi/server.go
- `O que muda` --references--> `ErrorBoundary`  [INFERRED]
  openspec/changes/f01-base-app/proposal.md → web/src/components/ui/ErrorBoundary.tsx
- `Funções` --references--> `SplitInstallments()`  [INFERRED]
  docs/brain/dominio.md → internal/domain/installments.go
- `Implementação` --references--> `SplitInstallments()`  [INFERRED]
  openspec/changes/b03-dominio-financeiro/tasks.md → internal/domain/installments.go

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
- 2-file cycle: `internal/httpapi/contract_dto_test.go -> internal/httpapi/contract_test.go -> internal/httpapi/contract_dto_test.go`
- 2-file cycle: `internal/httpapi/contract_dto_test.go -> internal/httpapi/unimplemented_test.go -> internal/httpapi/contract_dto_test.go`
- 2-file cycle: `internal/httpapi/contract_test.go -> internal/httpapi/unimplemented_test.go -> internal/httpapi/contract_test.go`
- 3-file cycle: `internal/domain/balances_test.go -> internal/domain/installments_test.go -> internal/domain/money_test.go -> internal/domain/balances_test.go`
- 3-file cycle: `internal/domain/balances_test.go -> internal/domain/invoice_test.go -> internal/domain/money_test.go -> internal/domain/balances_test.go`
- 3-file cycle: `internal/domain/balances_test.go -> internal/domain/overflow_test.go -> internal/domain/money_test.go -> internal/domain/balances_test.go`
- 3-file cycle: `internal/domain/balances_test.go -> internal/domain/money_test.go -> internal/domain/installments_test.go -> internal/domain/balances_test.go`
- 3-file cycle: `internal/domain/installments_test.go -> internal/domain/invoice_test.go -> internal/domain/money_test.go -> internal/domain/installments_test.go`
- 3-file cycle: `internal/domain/installments_test.go -> internal/domain/overflow_test.go -> internal/domain/money_test.go -> internal/domain/installments_test.go`
- 3-file cycle: `internal/domain/balances_test.go -> internal/domain/money_test.go -> internal/domain/invoice_test.go -> internal/domain/balances_test.go`

## Communities (74 total, 11 thin omitted)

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

### Community 5 - "server.go"
Cohesion: 0.08
Nodes (24): defaultAddr(), main(), run(), TestEnderecoNaoLoopbackRecusado(), TestRotasRespondem(), do(), rotasDeDados(), TestContratoTemTodasAsRotas() (+16 more)

### Community 6 - "net/http.ResponseWriter"
Cohesion: 0.05
Nodes (34): AccountCreate, AccountCreateKind, CommitLegacyImportParams, Cursor, DeleteUserDataParams, ExportUserDataParams, GetDashboardParams, Id (+26 more)

### Community 8 - "money_test.go"
Cohesion: 0.11
Nodes (23): Cents, Vetor, allDigits(), FormatBRL(), ParseBRL(), splitNumber(), carregarVetores(), TestCentsIsJSSafe() (+15 more)

### Community 9 - "Domínio financeiro (`internal/domain`)"
Cohesion: 0.14
Nodes (11): Domínio financeiro (`internal/domain`), Invariantes provadas por teste, Onde está, Para o Frontend, Tipos, Capabilities, Fora de escopo, O que muda (+3 more)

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
Cohesion: 0.15
Nodes (11): Consequências, Contexto, D2 — Competência de compra no cartão, Decisão, Consequências, Contexto, D3 — Pagar fatura é transferência, Decisão (+3 more)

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

### Community 18 - "client.ts"
Cohesion: 0.29
Nodes (6): apiClient, components, $defs, operations, paths, webhooks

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
Cohesion: 0.17
Nodes (15): @tanstack/react-query, @tanstack/react-query@^5.108.4, createAppQueryClient(), AccountsPage, App(), AppProviders(), AppRoutes(), CardsPage (+7 more)

### Community 31 - "Requirement: Compra no cartão cai na fatura correta"
Cohesion: 0.06
Nodes (35): ADDED Requirements, Purpose, Requirement: Compra no cartão cai na fatura correta, Requirement: Dinheiro é sempre inteiro em centavos, Requirement: Divisão de parcelas não perde centavo, Requirement: Domínio não depende de I/O, Requirement: Saldos respeitam o tipo e o estado do lançamento, Requirement: Soma que estoura o inteiro vira erro (+27 more)

### Community 32 - "f01-base-app/proposal.md"
Cohesion: 0.33
Nodes (5): Capabilities, Fora de escopo, O que muda, Por que, Riscos

### Community 33 - "pnpm-workspace.yaml"
Cohesion: 0.50
Nodes (3): allowBuilds, esbuild, onlyBuiltDependencies

### Community 34 - "React + TypeScript + Vite"
Cohesion: 0.50
Nodes (3): Expanding the Oxlint configuration, React Compiler, React + TypeScript + Vite

### Community 35 - "api.gen.go"
Cohesion: 0.06
Nodes (28): AccountUpdate, AccountUpdateKind, CommitLegacyImportJSONRequestBody, ConfigAusente, ConfirmRecurrenceJSONRequestBody, CreateAccountJSONRequestBody, CreateCardJSONRequestBody, CreateCategoryJSONRequestBody (+20 more)

### Community 39 - "ADDED Requirements"
Cohesion: 0.17
Nodes (11): ADDED Requirements, Requirement: App Shell Responsivo e Acessível, Requirement: Cliente OpenAPI e Formatação BRL, Requirement: Design System e Privacidade de Rede, Requirement: Modo Discreto e Zero PII em Storage, Requirement: Rotas Navegáveis e Estados da Interface, Scenario: Alternar modo discreto, Scenario: Conversão BRL para centavos (+3 more)

### Community 40 - "package.json"
Cohesion: 0.06
Nodes (44): jsdom, openapi-fetch, openapi-typescript, oxlint, tailwindcss, @tailwindcss/vite, @testing-library/jest-dom, @testing-library/react (+36 more)

### Community 41 - "dependencies"
Cohesion: 0.22
Nodes (9): clsx, react-dom, tailwind-merge, dependencies, clsx@^2.1.1, lucide-react@^1.82.0, react@^19.3.1, react-dom@^19.3.1 (+1 more)

### Community 42 - "ADDED Requirements"
Cohesion: 0.06
Nodes (34): ADDED Requirements, Purpose, Requirement: Código gerado casa com o contrato, Requirement: Dinheiro é inteiro dentro do inteiro seguro do JavaScript, Requirement: DTOs de escrita não aceitam campo de controle, Requirement: Erro tem formato único, Requirement: Listas são paginadas por cursor com limite máximo, Requirement: Operações repetíveis exigem chave de idempotência (+26 more)

### Community 43 - "testing.T"
Cohesion: 0.22
Nodes (24): neto(), TestAccountBalance(), TestAccountBalanceNegativo(), TestAccountBalanceTransferencia(), TestAvailableLimit(), TestAvailableLimitEstourado(), TestAvailableLimitNegativoRecusado(), TestBalanceMonth() (+16 more)

### Community 44 - "invoice_test.go"
Cohesion: 0.18
Nodes (15): Card, InvoiceRef, Kind, Purchase, Status, Transaction, InvoiceFor(), IsLeapYear() (+7 more)

### Community 45 - "BalanceMonth"
Cohesion: 0.22
Nodes (11): Funções, Calendar, MonthBalance, AccountBalance(), AvailableLimit(), BalanceMonth(), InvoiceTotal(), addChecked() (+3 more)

### Community 46 - "DashboardPage.tsx"
Cohesion: 0.27
Nodes (14): Card(), CardContent(), CardDescription(), CardHeader(), CardTitle(), MoneyValue(), MoneyValueProps, ErrorState() (+6 more)

### Community 47 - "00-indice.md"
Cohesion: 0.11
Nodes (14): Comece por aqui, hub_invest — memória do projeto (Vault), Regra de ouro, Arquitetura v3 (Go + TypeScript + Supabase), Fluxo de uma requisição, Onde mora cada segredo, Peças, Regra central (+6 more)

### Community 48 - "Transaction"
Cohesion: 0.22
Nodes (15): Account, AccountKind, AccountPage, Card, CardPage, Category, CategoryPage, InvoicePage (+7 more)

### Community 49 - "Competencia"
Cohesion: 0.16
Nodes (16): BestPurchaseDay, CentsPositive, Competencia, Data, InstallmentCreate, InstallmentPart, InstallmentPreview, InstallmentPreviewRequest (+8 more)

### Community 50 - "Tarefas: B03 — Domínio financeiro puro"
Cohesion: 0.50
Nodes (3): Tarefas: B03 — Domínio financeiro puro, Testes, Verificação

### Community 51 - "Uuid"
Cohesion: 0.19
Nodes (14): AccountSummary, CardCreate, CardSummary, CardUpdate, CategoryTotal, Cents, Dashboard, DashboardTotals (+6 more)

### Community 52 - "contract_dto_test.go"
Cohesion: 0.14
Nodes (7): TestDomainNaoImportaIOPortaO(), TestCentsLimitadosAoInteiroSeguroDoJS(), TestContratoExigeAutenticacaoEmTodasAsRotasDeDados(), TestContratoTemPaginacaoComLimiteMaximo(), TestDTOsDeEscritaNaoTemCampoDeControle(), TestDTOsDeEscritaRejeitamCorpoComCampoExtra(), TestTodasAsRotasV1TemOperationId()

### Community 53 - "DESIGN.md"
Cohesion: 0.50
Nodes (3): 1. Direção Estética: "Digital Bank & Wealth Ledger", 2. Tokens Semânticos, 3. Tipografia, Espaçamento e Movimento

### Community 56 - "AppShell.tsx"
Cohesion: 0.19
Nodes (12): react-router, react-router@^8.5.3, AppShell(), NAV_ITEMS, Button(), ButtonProps, ButtonSize, ButtonVariant (+4 more)

### Community 57 - "Design: B04a — Contrato OpenAPI"
Cohesion: 0.14
Nodes (11): Contexto, Design: B04a — Contrato OpenAPI, Middleware, Riscos, Trade-off, Comportamento das rotas publicadas, Contrato, Código gerado (+3 more)

### Community 58 - "StateViews.tsx"
Cohesion: 0.35
Nodes (7): lucide-react, EmptyState(), AccountsPage(), CardsPage(), ImportPage(), RecurrencesPage(), TransactionsPage()

### Community 59 - "react"
Cohesion: 0.23
Nodes (7): react, ToastItem, ToastProvider(), DiscreteModeContext, DiscreteModeContextValue, ToastContext, ToastContextValue

### Community 60 - "Tarefas — mapa e dependências"
Cohesion: 0.18
Nodes (9): Fontes, O que não é (Fase 1), O que é, Visão geral, API, Domínio e dados, Ordem de execução, Setup (+1 more)

### Community 61 - "ThemeContext.tsx"
Cohesion: 0.31
Nodes (8): ThemeContext, ThemeContextValue, ThemeMode, getSystemTheme(), readStoredTheme(), ThemeProvider(), cycleTheme(), setTheme()

### Community 62 - "status-fases.md"
Cohesion: 0.22
Nodes (8): Ambiente instalado, B04a — contrato OpenAPI (worktree `hub_invest-b04a`), Bloqueios atuais, Liberado agora, Onda 0 — setup, Onda 1 — domínio e front, Verificado em B00B, Verificado em B03

### Community 63 - "installments_test.go"
Cohesion: 0.47
Nodes (6): Installment, SplitInstallments(), SumInstallments(), TestSplitInstallmentsCasosDoPlano(), TestSplitInstallmentsRecusa(), TestSplitInstallmentsSomaSempreIgualAoTotal()

### Community 64 - "LegacyImportItem"
Cohesion: 0.25
Nodes (6): LegacyImportItem, LegacyImportItemAcao, LegacyImportItemOrigem, LegacyImportPreview, LegacyImportResult, LegacyImportTotal

### Community 65 - "ErrorBoundary"
Cohesion: 0.25
Nodes (3): ErrorBoundary, Props, State

### Community 66 - "Proposta: B04a — Contrato OpenAPI da Fase 1"
Cohesion: 0.29
Nodes (6): Capabilities, Fora de escopo, O que muda, Por que, Proposta: B04a — Contrato OpenAPI da Fase 1, Riscos

### Community 67 - "Como sincronizar este Vault"
Cohesion: 0.33
Nodes (6): Como, Como sincronizar este Vault, Estado padrão do Obsidian no Git, O que atualizar, Proibido, Quando atualizar

### Community 68 - "CategoryKind"
Cohesion: 0.40
Nodes (4): CategoryCreate, CategoryKind, CategoryNature, CategoryUpdate

## Knowledge Gaps
- **1 isolated node(s):** `github.com/crvgjj12/hub_invest`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 395 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **11 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Domínio financeiro (`internal/domain`)` connect `Domínio financeiro (`internal/domain`)` to `BalanceMonth`?**
  _High betweenness centrality (0.119) - this node is a cross-community bridge._
- **Are the 39 inferred relationships involving `HandlerWithOptions()` (e.g. with `.CancelInstallments()` and `.CommitLegacyImport()`) actually correct?**
  _`HandlerWithOptions()` has 39 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/crvgjj12/hub_invest` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `ADDED Requirements` be split into smaller, more focused modules?**
  _Cohesion score 0.1111111111111111 - nodes in this community are weakly interconnected._
- **Why does `Funções` connect `BalanceMonth` to `money_test.go`, `Domínio financeiro (`internal/domain`)`, `invoice_test.go`, `installments_test.go`?**
  _High betweenness centrality (0.099) - this node is a cross-community bridge._
- **Should `server.go` be split into smaller, more focused modules?**
  _Cohesion score 0.0841813135985199 - nodes in this community are weakly interconnected._
- **Why does `do()` connect `server.go` to `testing.T`, `net/http.ResponseWriter`?**
  _High betweenness centrality (0.042) - this node is a cross-community bridge._