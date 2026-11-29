# Contrato da API (`api/openapi.yaml`)

Fonte da verdade entre a API Go e o Frontend TypeScript. Quem precisa de um campo novo pede mudança aqui; o código gerado não se edita à mão.

## Convenções

| Regra | Detalhe |
|---|---|
| Versionamento | recursos de dados em `/api/v1`; `health` e `config/public` sem versão |
| Dinheiro | inteiro em centavos, entre `-9007199254740991` e `9007199254740991` |
| Data | `YYYY-MM-DD`; competência `YYYY-MM` |
| Erro | sempre `Error` com `code`, `message`, `fields?`, `requestId?` |
| Paginação | `cursor` + `limit` (máximo 200) → `nextCursor` |
| Autenticação | `Authorization: Bearer <JWT>` em toda `/api/v1` |
| Idempotência | `Idempotency-Key` obrigatória em importação, exportação e exclusão |
| Mass assignment | DTOs de escrita não declaram `id`, `userId`, `createdAt`, `updatedAt`, `deletedAt` |

## Rotas por recurso

| Recurso | Rotas |
|---|---|
| Contas | `GET/POST /api/v1/accounts`, `GET/PATCH/DELETE /api/v1/accounts/{id}` |
| Categorias | `GET/POST /api/v1/categories`, `GET/PATCH/DELETE /api/v1/categories/{id}` |
| Transações | `GET/POST /api/v1/transactions`, `GET/PATCH/DELETE /api/v1/transactions/{id}` |
| Cartões | `GET/POST /api/v1/cards`, `GET/PATCH/DELETE /api/v1/cards/{id}`, `GET .../best-purchase-day`, `GET .../invoices` |
| Faturas | `POST /api/v1/cards/{id}/invoices/{competencia}/pay` |
| Recorrências | `GET/POST /api/v1/recurrences`, `GET/PATCH/DELETE /api/v1/recurrences/{id}`, `POST .../confirm` |
| Parcelamentos | `POST /api/v1/installments/preview`, `POST /api/v1/installments`, `DELETE /api/v1/installments/{id}` |
| Dashboard | `GET /api/v1/dashboard?competencia=YYYY-MM` |
| Importação | `POST /api/v1/import/legacy`, `POST /api/v1/import/legacy/commit` |
| Privacidade | `GET /api/v1/privacy/export`, `DELETE /api/v1/privacy/account` |

Total: 37 rotas de dados, mais 2 de serviço.

## Estado das rotas

- Todas as 37 de dados respondem **401** hoje: a autenticação é a B02.
- Sem o middleware de autenticação, as rotas sem implementação respondem **501** (`nao_implementado`).
- Cada tarefa (B05–B13) substitui o stub da sua rota pelo handler de verdade.

## Código gerado

| Saída | Gerador |
|---|---|
| `internal/httpapi/api.gen.go` | `oapi-codegen` 2.8.2 |
| `web/src/api/schema.gen.ts` | `openapi-typescript` 7.13.0 |

Regras: `task gen` regenera; `task check-gen` falha se o contrato mudar sem regerar.

## Onde está

- Contrato: `api/openapi.yaml`
- Configuração do gerador Go: `api/oapi-codegen.yaml`
- Spec: `openspec/changes/b04a-contrato-api/`

## Filtro de arquivadas

Só recurso com campo `archived` tem `includeArchived`. Decisão em
`decisoes/B05-filtro-arquivadas.md`.

| `includeArchived` | Devolve |
|---|---|
| omitido | só não arquivadas |
| `false` | só não arquivadas |
| `true` | arquivadas **e** não arquivadas |

- Conta excluída (soft delete) **nunca** aparece, com ou sem o parâmetro.
- `GET /api/v1/accounts/{id}` devolve conta arquivada; excluída dá 404.
- Não existe `includeDeleted`: exclusão não volta em listagem nenhuma.
- Categorias não têm arquivamento: nenhum parâmetro.

Próximas rotas seguem o mesmo padrão: o filtro tem o nome do campo, e o
`default` do OpenAPI é o mesmo comportamento de quando o parâmetro é omitido.
