# Design: F03 — Contas e categorias

## Decisões técnicas

- **Camada de dados (`api.ts`):** `useInfiniteQuery` com `initialPageParam: undefined`; `cursor` só entra na query quando existe (`exactOptionalPropertyTypes`). Mutations invalidam `["accounts"]` ou `["categories"]`.
- **Retentativa:** erros `4xx` não são repetidos; até 2 retentativas para falha de rede ou `5xx`.
- **Mensagens:** `friendlyError(error)` deriva a mensagem do status e do código (`cursor_invalido`, `404`, `401`/`403`, `429`, `5xx`, `TypeError` de rede). A mensagem da API só é usada por campo (`fields[].message`).
- **Corpo estrito:** formulários montam o corpo só com as chaves do contrato; campos vazios opcionais são omitidos (no update, `parentId: null` remove o pai).
- **Persistência:** nenhum dado de conta ou categoria em `localStorage`/`sessionStorage`; só o cache do TanStack Query em memória, limpo no bloqueio (F02).
- **Organização:** `labels.ts` (rótulos pt-BR), `Field.tsx` (campo com erro), `fieldStyles.ts` (estilo único de campo), `AccountsSection.tsx`, `CategoriesSection.tsx` e `AccountsPage.tsx` como composição.
