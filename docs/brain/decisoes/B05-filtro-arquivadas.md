# B05 — Filtro de arquivadas nas listagens

**Status:** decidida (Tech Lead) · **Aplica em:** `backend/b05-contas` e próximas rotas

## Contexto

`GET /api/v1/accounts?includeDeleted` filtrava contas **arquivadas**, não excluídas. Além do nome errado, o resultado mudava em três casos: omitido trazia ativas e arquivadas; `false`, só ativas; `true`, só arquivadas.

## Decisão

- Renomear `includeDeleted` para `includeArchived` (boolean, padrão `false`), sem alias: o front ainda não usa o parâmetro.
- Omitido ou `false`: só contas não arquivadas. `true`: arquivadas **e** não arquivadas.
- Excluído (`deleted_at`) **nunca** volta em listagem nem em `GET` por id. Nenhuma rota terá `includeDeleted`.
- `GET /api/v1/accounts/{id}` devolve a conta mesmo arquivada (histórico e desarquivar).
- Categorias não têm arquivamento: nenhum parâmetro novo, e nada de criar a coluna agora.

## Padrão para as próximas rotas

- Só recurso com campo `archived` ganha `includeArchived`, com a mesma semântica.
- Outro estado filtrável usa o nome do próprio campo (como `status`).
- O padrão do `openapi.yaml` e o comportamento do handler têm de ser iguais, inclusive quando o parâmetro é omitido.
- Ao trocar o filtro, o cliente recomeça a paginação sem cursor.

## Aceite

- `openapi.yaml` renomeado, código Go e TS regenerado, `task check-gen` limpo, sem `includeDeleted` no repositório fora deste registro.
- Teste de rota com uma conta ativa, uma arquivada e uma excluída: omitido → só a ativa; `false` → só a ativa; `true` → ativa e arquivada; excluída nunca.
- Teste: `GET` por id devolve a arquivada e responde 404 para a excluída.
