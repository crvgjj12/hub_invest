# Tarefas: B05 — API de contas e categorias

## Camada de aplicação

- [x] 1.1 `internal/app` com `ContasService` e `CategoriasService`.
- [x] 1.2 CRUD de contas: listar, obter, criar, editar, excluir.
- [x] 1.3 CRUD de categorias: listar, obter, criar, editar, excluir.
- [x] 1.4 CRUD de conta com saldo derivado (nunca gravado).
- [x] 1.5 Subcategoria com pai do mesmo usuário.
- [x] 1.6 Detecção de ciclo (`CategoryTemCiclo`), com a cadeia subindo do novo pai.
- [x] 1.7 Categoria com filha ativa recusada na exclusão.
- [x] 1.8 `LimparPai` para remover vínculo (nil não distingue "não mexer").
- [x] 1.9 Validação de nome, tipo, natureza, cor e limite de dinheiro.

## Paginação

- [x] 2.1 Cursor opaco: base64 de `(nome, id)`.
- [x] 2.2 Ordem estável `(nome, id)`; desempate por id em nomes repetidos.
- [x] 2.3 Busca de um item a mais para saber se há próxima página.
- [x] 2.4 Teto de 200 aplicado no serviço e no handler.
- [x] 2.5 Limite acima do teto → 400, não corte silencioso.
- [x] 2.6 Cursor inválido → erro claro.
- [x] 2.7 Aplicado em contas e em categorias.

## Handlers

- [x] 3.1 Dez handlers (5 contas + 5 categorias) substituindo os stubs 501.
- [x] 3.2 `user_id` só do contexto; nunca de corpo ou URL.
- [x] 3.3 Corpo estrito (campo desconhecido → 400) e limite de 1 MiB.
- [x] 3.4 Erro de aplicação traduzido para 400/404/409/500.
- [x] 3.5 Serviço nil → 501, sem lista vazia falsa.
- [x] 3.6 `nextCursor` e `hasMore` no contrato.
- [x] 3.7 Serviços ligados no `main` quando há cofre e CA.

## Testes de handler (dublê)

- [x] 4.1 Contas: listar, criar, obter, editar, excluir.
- [x] 4.2 Campo desconhecido (`userId`, `id`, `deletedAt`) → 400 em conta.
- [x] 4.3 Categorias: listar, criar, obter, editar, excluir.
- [x] 4.4 Categoria com filha → 409.
- [x] 4.5 Campo desconhecido em categoria → 400.
- [x] 4.6 `parentId` chega ao serviço na subcategoria.
- [x] 4.7 `nextCursor` e `hasMore` voltam no corpo.
- [x] 4.8 Limite 201 → 400.
- [x] 4.9 Toda rota de conta e categoria sem token → 401, serviço não chamado.
- [x] 4.10 Serviço desligado → 501.

## Testes de integração (Postgres real, papel `hub_app`, RLS ativo)

- [x] 5.1 Contas: criar/listar, obter, editar só o enviado.
- [x] 5.2 Excluir some das listas e preserva a transação (histórico).
- [x] 5.3 Excluir duas vezes → `ErrNaoEncontrado`.
- [x] 5.4 Validação: nome vazio, tipo inválido, saldo fora do inteiro seguro.
- [x] 5.5 Saldo calculado: inicial + receita − despesa.
- [x] 5.6 Categorias: criar/listar; subcategoria com pai do mesmo usuário.
- [x] 5.7 Subcategoria com pai de outro usuário → erro.
- [x] 5.8 Ciclo A→B→A recusado; categoria como pai de si mesma recusada.
- [x] 5.9 Categoria com filha ativa recusada na exclusão; sem filha, passa.
- [x] 5.10 `LimparPai` remove o vínculo.
- [x] 5.11 B não lê, não edita e não exclui conta nem categoria de A.
- [x] 5.12 Lista de B não traz categoria de A.
- [x] 5.13 Paginação de categorias: duas páginas, sem repetir nem perder.
- [x] 5.14 Paginação de contas: duas páginas.
- [x] 5.15 Limite acima do teto → `ErrCampoInvalido`.
- [x] 5.16 Cursor inventado → `ErrCursorInvalido`.

## Verificação

- [x] 6.1 `gofmt` e `go vet` limpos.
- [x] 6.2 Sete pacotes de teste passando, com Docker.
- [x] 6.3 `task lint`, `task test`, `task build`.
- [x] 6.4 `task check-gen` limpo.
- [x] 6.5 `openspec validate --all`.
