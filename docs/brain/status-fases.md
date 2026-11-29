# Status das fases

Atualizado: 2026-11-29

## Onda 0 — setup

| Tarefa | Status | Branch |
|---|---|---|
| B00 — setup de Git, OpenSpec, graphify | feito, aguardando revisão | `backend/b00-setup` |
| B00A — Vault Obsidian e docs v3 | feito, aguardando revisão | `backend/b00a-vault-docs` |
| B00B — Go, estrutura, web, contrato | feito, aguardando revisão | `backend/b00b-go-base` |

## Bloqueios atuais

| Bloqueio | Afeta | Quem libera |
|---|---|---|
| S0 v3 em revisão (P1–P8) | B01, B02 e dependentes | Cibersegurança / CTO |
| Projetos Supabase `dev`/`prod` não criados | B01 | usuário |
| Aguardando merge do setup na `main` | F01 (Frontend) | Cibersegurança + Auditor/QA |

## Onda 1 em diante

B01 → B02 → B04 e B03; então B05+ e F01+. Ordem completa em [[tarefas]].

## Liberado agora

B00A, B00B, B03 e F01 (após B00B na `main`) não dependem do S0 v3.
