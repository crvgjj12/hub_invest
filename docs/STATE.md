# Estado do Hub_Invest

Arquivo gerado por `python scripts/atualizar-state.py --write`. Não edite à mão.
Para detectar defasagem: `task state-check`.

## Resumo

- Operações no contrato OpenAPI: 96
- Rotas prontas: 91
- Stubs respondendo 501: 5
- Migrations: 19 (última: `00020_import_profiles_colunas`)
- Rotas do app web: 15
- Roadmap: 70 tarefas feitas de 100 (70%)
- Versões: Go 1.27.5, React 19.3.1, Vite 8.4.0, TypeScript 5.9.3

## Stubs 501

- `CommitLegacyImport`
- `GetDashboard`
- `ListSubscriptions`
- `PreviewLegacyImport`
- `SetSubscriptionMark`

## Migrations

- `00001_base`, `00002_accounts_cards_categories`, `00003_transactions`, `00004_rls`, `00005_invoices_recurrences_installments`, `00007_import_idempotency`, `00008_rls_todas_tabelas`, `00009_privacy_delete`, `00010_recorrencias_idempotencia`, `00011_pagamento_fatura`, `00012_orcamento`, `00013_contas_pagar_receber`, `00014_metas_reserva`, `00015_extratos_historico`, `00016_regras_categoria`, `00017_lancamentos_mais`, `00018_anexos`, `00019_cartoes_mais`, `00020_import_profiles_colunas`

## Rotas do app web

- `/login`
- `/redefinir-senha`
- `/`
- `/transacoes`
- `/recorrencias`
- `/cartoes`
- `/orcamento`
- `/metas`
- `/vencimentos`
- `/contas`
- `/importar`
- `/regras`
- `/historico`
- `/assinaturas`
- `*`

## Progresso por fase/épico

| Seção | Feitas | Abertas |
|---|---|---|
| Fase 0 — Estabilizar (fila atual) | 1 | 2 |
| Fase 1 — Recorrências e cartões | 7 | 0 |
| Fase 2 — Visão geral (aulas: tarefa arquiteto) | 0 | 1 |
| Fase 3 — Privacidade e banco real | 2 | 8 |
| Fase 4 — Sair da planilha | 1 | 1 |
| Fase 5 — Acessível e bonito | 3 | 1 |
| Fase 6 — Operação | 3 | 0 |
| HX3 — Orçamento por categoria | 8 | 1 |
| HX4 — Contas a pagar e receber | 9 | 1 |
| HX6 — Metas e reserva de emergência | 8 | 1 |
| HX12 — Importar extratos e Histórico | 7 | 4 |
| HX2 — Regras de categorização e duplicados | 5 | 3 |
| HX1 — Lançamentos+ | 8 | 2 |
| HX5 — Cartões+ | 6 | 1 |
| HX10 — Assinaturas | 2 | 4 |

## Como atualizar

- `task state-update` regenera este arquivo depois de mudar contrato, stub, migration ou `tasks.md`.
- `task state-check` falha quando o arquivo está defasado; rode antes do push.
