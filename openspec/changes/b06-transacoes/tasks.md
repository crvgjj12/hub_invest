# Tarefas: B06 — API de transações

## Serviço

- [x] 1.1 `TransacoesService` com criar, obter, listar, editar, excluir.
- [x] 1.2 Validação pela mesma regra do domínio (`domain.Transaction`).
- [x] 1.3 Competência derivada da data quando omitida; status padrão `posted`.
- [x] 1.4 Estorno conferido contra a soma já estornada, com `SELECT ... FOR UPDATE` no original.
- [x] 1.5 Soft delete.
- [x] 1.6 Queries `SomaEstornos` e `UpdateTransaction` no sqlc.

## Paginação

- [x] 2.1 Cursor com `(data, criada, id)`, ordem estável.
- [x] 2.2 Desempate por id para transações criadas no mesmo instante.
- [x] 2.3 Teto de 200; cursor inválido → `ErrCursorInvalido`.

## Handlers

- [x] 3.1 Cinco handlers substituindo os stubs.
- [x] 3.2 `user_id` só do contexto.
- [x] 3.3 Corpo estrito e limite de 1 MiB.
- [x] 3.4 Tradução de `ErrRegraDeNegocio` para 400 com código `regra_violada`.
- [x] 3.5 Filtros da query traduzidos para o serviço.
- [x] 3.6 Serviço nil → 501.

## Testes de integração (Postgres real, `hub_app`, RLS)

- [x] 4.1 Receita e despesa; competência derivada; status padrão.
- [x] 4.2 Conta ou cartão, nunca os dois nem nenhum.
- [x] 4.3 Transferência: mesma conta recusada; contas diferentes aceita.
- [x] 4.4 Estorno: parcial aceito, acima do restante recusado, restante exato aceito.
- [x] 4.5 Estorno de transação inexistente recusado.
- [x] 4.6 Saldo reflete receita, despesa e transferência nas duas pontas.
- [x] 4.7 Filtros: competência, conta, categoria, tipo, competência vazia.
- [x] 4.8 Paginação com 5 transações no mesmo dia: 3 páginas, sem repetir nem perder.
- [x] 4.9 Edição aplica só o enviado.
- [x] 4.10 Exclusão reflete no saldo e some da leitura.
- [x] 4.11 Transação de outro usuário não é lida nem excluída; lista de B vazia.
- [x] 4.12 Estornos concorrentes: 10 tentativas de 3.000 em original de 10.000, só 3 aceitas, soma no banco nunca passa do original.
- [x] 4.13 Referência a conta, cartão ou categoria de outro usuário (ou inexistente) vira `ErroDeReferencia`.
- [x] 4.14 Mensagem idêntica para "de outro usuário" e "inexistente" (sem oráculo de existência).

## Testes de handler (dublê)

- [x] 5.1 Listar, criar, obter, editar, excluir.
- [x] 5.2 Filtros chegam ao serviço.
- [x] 5.3 Campo desconhecido → 400.
- [x] 5.4 `transferAccountId` chega ao serviço.
- [x] 5.5 Regra de negócio → 400 (`TestRegraDeNegocioDa400`).
- [x] 5.6 Cursor inválido → 400 com `cursor_invalido`.
- [x] 5.7 Sem token → 401 em todas as rotas; serviço não chamado.
- [x] 5.8 Serviço desligado → 501.
- [x] 5.9 Lista de sentinelas inclui `ErrRegraDeNegocio`.
- [x] 5.10 Referência inválida → 400 com o campo, em transação, conta e categoria.

## Verificação

- [x] 6.1 `gofmt` e `go vet` limpos.
- [x] 6.2 Sete pacotes de teste passando, com Docker.
- [x] 6.3 `task lint`, `task test`, `task build`.
- [x] 6.4 `task check-gen` limpo.
- [x] 6.5 `openspec validate --all`.
