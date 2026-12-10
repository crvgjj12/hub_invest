# Tarefas — hub-roadmap-v2

Aulas em `C:\dev\Projetos\_orquestrador\aulas\hub\`; ids em `INDEX.md`. Marque `[x]` no mesmo commit da entrega.

## Fase 0 — Estabilizar (fila atual)
- [ ] #32/#33 (aguarda D23), #36/#37, #135, #136/#148, #138/#149, #139, #140
- [x] #34 (arquiteta) linha canônica do B07 → `backend/vovo-b07-geracao` (aula `B07-linha-canonica.md`)
- [ ] H00 (ops) Pousar `arquiteto/hub-roadmap-v2` na main

## Fase 1 — Recorrências e cartões
- [ ] #35 B07 recorrências (fila atual)
- [x] H01 (backend) B08: cartões — CRUD + melhor dia de compra na API
- [x] H02 (backend) B08: pagamento de fatura no banco e no domínio (ADR-003)
- [x] H03 (backend) B08: faturas na API (listar, pagar, limite disponível)
- [x] H04 (frontend) Tela de cartões e faturas
- [ ] H05 (ops) Rodar `internal/store` com Docker e registrar 0 SKIP
- [ ] H06 (revisao) Gate da Fase 1

## Fase 2 — Visão geral (aulas: tarefa arquiteto)
- [ ] B10 dashboard (API + tela) · B09 parcelamentos (API + tela) · Gate

## Fase 3 — Privacidade e banco real
- [ ] #137 LGPD export/delete + `auth.users` · #101 b08-supabase-endurecimento · validação no Supabase real · Gate

## Fase 4 — Sair da planilha
- [ ] B11–B13 importação do legado com prévia e desfazer · Gate

## Fase 5 — Acessível e bonito
- [ ] `d79-login-h1`, `a11y-task29`, estados vazio/erro/carregando, modo discreto completo · Gate

## Fase 6 — Operação
- [ ] backup/restore local, release empacotada, `docs/STATE.md` vivo, poda de branches · Gate final
