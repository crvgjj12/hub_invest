# Graph Report - hub_invest  (2026-11-28)

## Corpus Check
- 8 files · ~1,519 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 4 file(s) not represented in the graph (top: (none) 4)

## Summary
- 42 nodes · 36 edges · 8 communities (6 shown, 2 thin omitted)
- Extraction: 100% EXTRACTED · 0% INFERRED · 0% AMBIGUOUS
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `142039e1`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- hub_invest — instruções para agentes
- ADDED Requirements
- Proposta: Fase 1 (MVP) do hub_invest
- Design: Fase 1 (MVP) do hub_invest
- Tarefas: Fase 1 (MVP) do hub_invest
- Spec Delta
- Requirement: Dados pessoais nunca entram no controle de versão
- README.md

## God Nodes (most connected - your core abstractions)
1. `Proposta: Fase 1 (MVP) do hub_invest` - 6 edges
2. `Design: Fase 1 (MVP) do hub_invest` - 5 edges
3. `ADDED Requirements` - 5 edges
4. `hub_invest — instruções para agentes` - 4 edges
5. `Regras obrigatórias (valem para todo agente)` - 4 edges
6. `Tarefas: Fase 1 (MVP) do hub_invest` - 4 edges
7. `Spec Delta` - 3 edges
8. `Requirement: Dados pessoais nunca entram no controle de versão` - 3 edges
9. `Requirement: Ferramentas de análise não leem dados pessoais` - 3 edges
10. `Requirement: Trabalho em branch própria` - 2 edges

## Surprising Connections (you probably didn't know these)
- None detected - all connections are within the same source files.

## Communities (8 total, 2 thin omitted)

### Community 0 - "hub_invest — instruções para agentes"
Cohesion: 0.25
Nodes (7): 1. Dinheiro, datas e entrada, 2. Git e branches, 3. Ferramentas, Estado atual, Estrutura, hub_invest — instruções para agentes, Regras obrigatórias (valem para todo agente)

### Community 1 - "ADDED Requirements"
Cohesion: 0.25
Nodes (8): ADDED Requirements, Requirement: Configuração de projeto validada pelo OpenSpec, Requirement: Ferramentas de análise não leem dados pessoais, Requirement: Trabalho em branch própria, Scenario: Branch de tarefa criada, Scenario: Grafo sem o HTML antigo, Scenario: Validação do OpenSpec, Scenario: Índice sem dados pessoais

### Community 2 - "Proposta: Fase 1 (MVP) do hub_invest"
Cohesion: 0.29
Nodes (6): Capabilities, Fora de escopo (Fase 1), O que muda, Por que, Proposta: Fase 1 (MVP) do hub_invest, Riscos

### Community 3 - "Design: Fase 1 (MVP) do hub_invest"
Cohesion: 0.33
Nodes (5): Contexto, Decisões, Design: Fase 1 (MVP) do hub_invest, Pendências que travam o código, Riscos

### Community 4 - "Tarefas: Fase 1 (MVP) do hub_invest"
Cohesion: 0.40
Nodes (4): B00 — Setup de Git e do protocolo de trabalho, B01 — Monorepo (BLOQUEADO), B02–B13 (BLOQUEADOS), Tarefas: Fase 1 (MVP) do hub_invest

### Community 6 - "Requirement: Dados pessoais nunca entram no controle de versão"
Cohesion: 0.67
Nodes (3): Requirement: Dados pessoais nunca entram no controle de versão, Scenario: Arquivo HTML antigo ignorado, Scenario: Banco e segredos ignorados

## Knowledge Gaps
- **2 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `ADDED Requirements` connect `ADDED Requirements` to `Spec Delta`, `Requirement: Dados pessoais nunca entram no controle de versão`?**
  _High betweenness centrality (0.082) - this node is a cross-community bridge._
- **Why does `Spec Delta` connect `Spec Delta` to `ADDED Requirements`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._
- **Why does `Requirement: Dados pessoais nunca entram no controle de versão` connect `Requirement: Dados pessoais nunca entram no controle de versão` to `ADDED Requirements`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._