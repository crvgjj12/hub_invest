# ADR-001 - Ordem do MVP: contrato primeiro, uma frente por vez

Status: aceita (2026-12-02) · Autora: Madame Blueprint (arquiteta)

## Contexto
- `api/openapi.yaml` publica 39 operações; 22 respondem `501 nao_implementado` (`internal/httpapi/unimplemented.go`).
- 4 páginas React são placeholder (`TransactionsPage` em ligação na #138; `CardsPage`, `RecurrencesPage`, `ImportPage`); o Dashboard só mostra `—`.
- B07 (recorrências) tem 5 branches concorrentes e 1 stash: retrabalho por falta de dono e ordem.

## Decisão
1. Ordem fixa das frentes: B07 recorrências → B08 cartões e faturas → B10 dashboard → B09 parcelamentos → B11–B13 importação do legado → LGPD completa.
2. Cada frente = uma change OpenSpec + tarefas backend (handler/service/store com sqlc) e, só depois que a operação deixa de ser 501 na `main`, a tarefa frontend que liga a tela. Nunca duas frentes de backend abertas ao mesmo tempo.
3. O contrato OpenAPI não muda dentro de uma tarefa de implementação: mudança de contrato é tarefa própria (arquiteta) com `openspec validate --all`.
4. Uma branch por frente (`backend/<id>-<frente>`); branches concorrentes da mesma frente são arquivadas com tag pela ops depois da escolha da linha canônica (#34).

## Consequências
- (+) Fim das branches concorrentes; a tela sempre tem API real por trás.
- (-) Frontend espera o backend de cada frente.
