# Tarefas: B05 — API de contas e categorias

## Camada de aplicação

- [x] 1.1 `internal/app` com `ContasService` e tipos de entrada/saída próprios.
- [x] 1.2 `ListarContas`, `ObterConta`, `CriarConta`, `EditarConta`, `ExcluirConta`.
- [x] 1.3 `SaldoDaConta` com saldo derivado (nunca gravado).
- [x] 1.4 Validação de nome, tipo, instituição e limite de dinheiro.
- [x] 1.5 Query `AccountBalance` no sqlc, considerando transferência nas duas pontas.

## Handlers

- [x] 2.1 Cinco handlers de conta substituindo os stubs 501.
- [x] 2.2 `user_id` só do contexto; nunca de corpo ou URL.
- [x] 2.3 Corpo estrito (campo desconhecido → 400) e limite de 1 MiB.
- [x] 2.4 Erro de aplicação traduzido para 400/404/409/500.
- [x] 2.5 Serviço nil → 501, sem lista vazia falsa.
- [x] 2.6 Serviço ligado no `main` quando há cofre e CA.

## Testes de handler (dublê)

- [x] 3.1 Listar devolve as contas e o `user_id` correto chega ao serviço.
- [x] 3.2 Criar devolve 201 com os campos certos.
- [x] 3.3 Campo desconhecido (`userId`, `id`, `deletedAt`) → 400.
- [x] 3.4 Nome vazio → 400.
- [x] 3.5 Conta inexistente → 404; id malformado → 400.
- [x] 3.6 Editar aplica só o enviado (campos ausentes ficam nil).
- [x] 3.7 Excluir → 204.
- [x] 3.8 Toda rota de conta sem token → 401, e o serviço não é chamado.
- [x] 3.9 Serviço desligado → 501.

## Testes de integração (Postgres real, papel `hub_app`, RLS ativo)

- [x] 4.1 Criar e listar.
- [x] 4.2 Obter; inexistente → `ErrNaoEncontrado`.
- [x] 4.3 Editar só o enviado; tipo e saldo preservados.
- [x] 4.4 Excluir some das listas e preserva a transação (histórico).
- [x] 4.5 Excluir duas vezes → `ErrNaoEncontrado`.
- [x] 4.6 Validação: nome vazio, tipo inválido, saldo fora do inteiro seguro.
- [x] 4.7 Saldo calculado: inicial + receita − despesa.
- [x] 4.8 B não lê, não edita e não exclui conta de A.

## Pendente (registrado, fora desta entrega)

- [ ] 5.1 Categorias: caso de uso e handlers. Tabela e RLS já existem (B04b).
- [ ] 5.2 Paginação por cursor real nas listagens.

## Verificação

- [x] 6.1 `gofmt` e `go vet` limpos.
- [x] 6.2 Testes: 6 pacotes, incluindo `app` novo, com Docker.
- [x] 6.3 `task lint`, `task test`, `task build`.
- [x] 6.4 `task check-gen` limpo.
- [x] 6.5 `openspec validate --all`.
