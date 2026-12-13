# Tarefas — hub-roadmap-v2

Aulas em `C:\dev\Projetos\_orquestrador\aulas\hub\`; ids em `INDEX.md`. Marque `[x]` no mesmo commit da entrega.

## Fase 0 — Estabilizar (fila atual)
- [ ] #32/#33 (aguarda D23), #36/#37, #135, #136/#148, #138/#149, #139, #140
- [x] #34 (arquiteta) linha canônica do B07 → `backend/vovo-b07-geracao` (aula `B07-linha-canonica.md`)
- [ ] H00 (ops) Pousar `arquiteto/hub-roadmap-v2` na main

## Fase 1 — Recorrências e cartões
- [x] #35 B07 recorrências (fila atual)
- [x] H01 (backend) B08: cartões — CRUD + melhor dia de compra na API
- [x] H02 (backend) B08: pagamento de fatura no banco e no domínio (ADR-003)
- [x] H03 (backend) B08: faturas na API (listar, pagar, limite disponível)
- [x] H04 (frontend) Tela de cartões e faturas
- [x] H05 (ops) Rodar `internal/store` com Docker e registrar 0 SKIP
- [x] H06 (revisao) Gate da Fase 1

## Fase 2 — Visão geral (aulas: tarefa arquiteto)
- [ ] B10 dashboard (API + tela) · B09 parcelamentos (API + tela) · Gate

## Fase 3 — Privacidade e banco real
- [x] H13 (backend) LGPD - contrato do export completo (18 listas novas) · fila #1910
- [ ] H14 (backend) LGPD - export: corrigir o que ja existe e teste-guarda por coluna · fila #1911
- [ ] H15 (backend) LGPD - export: metas, aportes, faturas e parcelamentos · fila #1912
- [x] H16 (backend) LGPD - export: tags, divisoes, centros de custo e regras · fila #1913
- [x] H17 (backend) LGPD - export: importacoes, anexos e versao 2 · fila #1914
- [x] H18 (frontend) LGPD - tela /privacidade: baixar meus dados · fila #1915
- [ ] H19 (frontend) LGPD - tela /privacidade: excluir minha conta · fila #1917
- [x] H20 (backend) LGPD - apagar tambem o login (auth.users) pelo servidor (D39) · fila #1916
- [x] H21 (backend) b08 - fechar checklist, corrigir README e roteiro do banco real · fila #1918
- [ ] H22 (revisao) gate da Fase 3 (privacidade e banco real) · fila #1919

## Fase 4 — Sair da planilha
- [x] B11 exportador `web/tools/exportar-planilha.js` (HTML antigo → JSON do legado)
- [ ] H31..H36 importação da planilha antiga: contrato da prévia, gravação, desfazer, formatos e tela · aulas H31–H36 · Gate

## Fase 5 — Acessível e bonito
- [x] `d79-login-h1`, `a11y-task29` (já na main: 3f8173e, 46a9b72, da46012)
- [x] H23 títulos de `/orcamento` e `/redefinir-senha`, modo discreto lembrado
- [x] H24
- [ ] H25

## Fase 6 — Operação
- [x] H26 backup/restore local (scripts + prova em Docker)
- [x] release empacotada, `docs/STATE.md` vivo, poda de branches · Gate final
- [x] H28 `docs/STATE.md` vivo com gerador e verificador (task state-update/state-check)

## HX3 — Orçamento por categoria
- [x] HX3-00 (backend) contrato OpenAPI + stubs 501 + regras R1-R8 do épico
- [x] HX3-01 (backend) regras puras no domínio
- [x] HX3-02 (backend) migration 00012, RLS e exclusão LGPD
- [x] HX3-03 (backend) queries sqlc + serviço do mês
- [x] HX3-04 (backend) API do mês, ano e preenchimento
- [x] HX3-05 (backend) sazonais e modelo 50/30/20 na API
- [x] HX3-06 (frontend) tela do mês (envelopes e alertas)
- [x] HX3-07 (frontend) visão anual, 50/30/20 e sazonais na tela
- [ ] HX3-08 (revisao) gate do épico Orçamento (HX3, fila #820)

## HX4 — Contas a pagar e receber
- [x] HX4-00 (backend) contas: contrato OpenAPI /bills + stubs 501 + regras R1-R8 do épico
- [x] HX4-01 (backend) contas: status e encargos (juros simples, math/big) no domínio
- [x] HX4-02 (backend) contas: migration 00013 (colunas, sem tabela nova) + queries sqlc
- [x] HX4-03 (backend) contas: serviço do calendário do mês
- [x] HX4-04 (backend) contas: pagar e receber (vira posted, encargos no amount)
- [x] HX4-05 (backend) contas: agendar + encargos na conta e na recorrência
- [x] HX4-06 (backend) contas: handlers HTTP (troca os 501)
- [x] HX4-07 (frontend) contas: tela /vencimentos (/contas já é contas bancárias)
- [x] HX4-08 (frontend) contas: pagar, agendar e encargos na tela
- [ ] HX4-09 (revisao) gate do épico Contas a pagar e receber (HX4, fila #821)

## HX6 — Metas e reserva de emergência
- [x] HX6-00 (backend) metas e reserva - contrato OpenAPI + stubs 501 + regras R1-R8
- [x] HX6-01 (backend) metas - regras puras no domínio
- [x] HX6-02 (backend) metas - migration 00014, RLS e queries sqlc
- [x] HX6-03 (backend) metas - serviço CRUD e contribuições atômicas
- [x] HX6-04 (backend) metas - reserva 6m, arredondamento e sugestões
- [x] HX6-05 (backend) metas - handlers HTTP (troca os 501)
- [x] HX6-06 (frontend) metas - tela /metas (lista, cofrinhos e marcos)
- [x] HX6-07 (frontend) metas - reserva, arredondamento e formulários na tela
- [ ] HX6-08 (revisao) gate do épico Metas e reserva (HX6, fila #822)

## HX12 — Importar extratos e Histórico
- [x] HX12-00 (backend) extratos e histórico - contrato OpenAPI + stubs 501 + regras R1-R8
- [x] HX12-01 (backend) extratos - migration 00015, RLS e queries sqlc
- [x] HX12-02 (backend) extratos - parser OFX (SGML e XML) em Go puro
- [ ] HX12-03 (backend) extratos - parser CSV e CRUD de perfis salvos
- [x] HX12-04 (backend) extratos - prévia, dedupe, confirmação e undo de lote
- [x] HX12-05 (backend) extratos - cartão na fatura certa e parcelas
- [x] HX12-06 (backend) extratos - categorização automática via regras HX2
- [x] HX12-07 (backend) histórico - resumo do mês e insights estatísticos locais
- [x] HX12-08 (frontend) extratos - tela /importar (OFX/CSV, prévia e desfazer)
- [x] HX12-09 (frontend) histórico - tela /historico (linha do tempo e insights)
- [ ] HX12-10 (revisao) gate do épico Extratos OFX/CSV e Histórico (HX12, fila #832)
## HX2 — Regras de categorização e duplicados
- [x] HX2-00 (backend) regras e duplicados: contrato OpenAPI + stubs 501 + regras R1-R7
- [x] HX2-01 (backend) regras e duplicados: funções puras no domínio
- [ ] HX2-02 (backend) regras: migration 00016, RLS e queries sqlc
- [x] HX2-03 (backend) regras: serviço, aplicação na criação e correções
- [x] HX2-04 (backend) regras: handlers HTTP (troca os 501)
- [x] HX2-05 (frontend) regras: tela /regras (lista, criar, apagar, sugestoes)
- [ ] HX2-06 (frontend) duplicados: aviso no formulario de transacao
- [ ] HX2-07 (revisao) gate do épico Regras e duplicados (HX2, fila #824)

## HX1 — Lançamentos+
- [x] HX1-00 (backend) lançamentos+ - contrato OpenAPI + stubs 501 + regras R1-R8
- [x] HX1-01 (backend) lançamentos+ - regras puras no domínio
- [x] HX1-02 (backend) lançamentos+ - migration (tags, divisão, centros, necessidade), RLS e sqlc
- [x] HX1-03 (backend) anexos - migration no Postgres (D116), RLS e cota
- [ ] HX1-04 (backend) lançamentos+ - serviço e API de obs, tags, divisão, centros, necessidade
- [x] HX1-05 (backend) lançamentos+ - edição e exclusão em lote atômica
- [x] HX1-06 (backend) anexos - enviar, listar, baixar e apagar
- [x] HX1-07 (frontend) lançamentos+ - formulário com campos novos e aviso de duplicado
- [x] HX1-08 (frontend) lançamentos+ - lista com seleção em lote e anexos
- [ ] HX1-09 (revisao) gate do épico Lançamentos+ (HX1, fila #823)

## HX5 — Cartões+
- [x] HX5-00 (backend) cartões+ - contrato OpenAPI + stubs 501 + regras R1-R8
- [x] HX5-01 (backend) cartões+ - regras puras no domínio (simulador, alertas, limite compartilhado)
- [x] HX5-02 (backend) cartões+ - migration 00019 (adicionais e alerta), RLS, LGPD e sqlc
- [x] HX5-03 (backend) cartões+ - serviço de adicionais, fatura consolidada, alertas e simulador
- [x] HX5-04 (backend) cartões+ - handlers HTTP de adicionais, alertas e simulador
- [x] HX5-05 (frontend) cartões+ - tela de adicionais, alertas de fechamento e simulador
- [ ] HX5-06 (revisao) gate do épico Cartões+ (HX5, fila #825)
## HX10 — Assinaturas
- [x] HX10-00 (backend) assinaturas - contrato OpenAPI + stubs 501 + regras A1-A9
- [ ] HX10-01 (backend) assinaturas - detector e séries puras no domínio
- [ ] HX10-02 (backend) assinaturas - migration (marca por usuário), RLS e sqlc
- [ ] HX10-03 (backend) assinaturas - serviço da lista, totais e alertas
- [ ] HX10-04 (backend) assinaturas - handlers HTTP (troca os 501)
- [x] HX10-05 (frontend) assinaturas - tela /assinaturas

## HX11 — Imposto de Renda
- [x] HX11-00 (backend) imposto de renda - contrato OpenAPI + stubs 501 + regras I1-I9
- [ ] HX11-01 (backend) imposto de renda - migration das marcas, RLS, LGPD e queries
- [ ] HX11-02 (backend) imposto de renda - API do relatorio
- [ ] HX11-03 (backend) imposto de renda - CSV
- [x] HX11-04 (frontend) imposto de renda - tela
- [ ] HX11-05 (revisao) gate do epico Imposto de Renda


## HX9 - Relatórios
- [x] HX9-00 (backend) relatórios - contrato OpenAPI + stubs 501 + regras R1-R8
- [ ] HX9-01 (backend) relatórios - projeção de caixa e comparação no domínio
- [ ] HX9-02 (backend) relatórios - ranking, sobra e insights no domínio
- [ ] HX9-03 (backend) relatórios - handlers HTTP dos 6 endpoints
- [ ] HX9-04 (backend) relatórios - exportação CSV e XLSX
- [ ] HX9-05 (frontend) relatórios - tela /relatorios com os 4 relatórios
- [ ] HX9-06 (revisao) gate do épico Relatórios (HX9)
