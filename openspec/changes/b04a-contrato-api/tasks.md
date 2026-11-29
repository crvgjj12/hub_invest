# Tarefas: B04a — Contrato OpenAPI

## Contrato

- [x] 1.1 `openapi.yaml` 3.1 com `/api/v1` e as rotas de contas, categorias, transações, cartões, faturas, recorrências, parcelamentos, dashboard, importação e privacidade.
- [x] 1.2 `health` e `config/public` mantidos sem versão.
- [x] 1.3 Erro único (`Error`) com `code`, `message`, `fields` e `requestId`.
- [x] 1.4 Paginação por cursor com `limit` máximo de 200 e `nextCursor`.
- [x] 1.5 `Cents` limitado a `±9007199254740991`.
- [x] 1.6 DTOs de Create/Update explícitos, sem campo de controle.
- [x] 1.7 `operationId` em toda rota.
- [x] 1.8 `Idempotency-Key` obrigatória em importação, exportação e exclusão.
- [x] 1.9 Melhor dia de compra do cartão (`GET /cards/{id}/best-purchase-day`).
- [x] 1.10 LGPD: `GET /privacy/export` e `DELETE /privacy/account` com confirmação explícita.

## Código gerado

- [x] 2.1 `oapi-codegen` 2.8.2 gera `internal/httpapi/api.gen.go`.
- [x] 2.2 `openapi-typescript` gera `web/src/api/schema.gen.ts`.
- [x] 2.3 `go.mod` com `github.com/oapi-codegen/runtime`.

## Comportamento das rotas publicadas

- [x] 3.1 `501` em toda rota `/api/v1` sem implementação (`notImplemented`).
- [x] 3.2 `401` em toda rota `/api/v1` até a B02 (`withAuth`).
- [x] 3.3 `health` e `config/public` continuam públicos.
- [x] 3.4 Host/Origin estranhos recusados com 403.

## Testes

- [x] 4.1 Toda rota `/api/v1` responde 401 e no formato único de erro.
- [x] 4.2 As 37 rotas de dados estão cobertas na lista do teste.
- [x] 4.3 Rota sem implementação responde 501 (chamando o mux sem o middleware).
- [x] 4.4 Nenhum DTO de escrita declara campo de controle (reflexão no struct gerado).
- [x] 4.5 Corpo com campo extra é recusado em decodificação estrita.
- [x] 4.6 `Cents` do contrato bate com `domain.MaxSafeCents`.
- [x] 4.7 Paginação com limite máximo de 200.
- [x] 4.8 Toda rota `/api/v1` tem `operationId`.

## Verificação

- [x] 5.1 `go test ./...` passa.
- [x] 5.2 `task lint`, `task test`, `task build` passam.
- [x] 5.3 `task check-gen` limpo.
- [x] 5.4 `openspec validate --all` passa.
- [x] 5.5 Contrato validado por `kin-openapi`.
- [x] 5.6 Grafo do graphify atualizado.
