# Tarefas: B07 — Recorrências

## Banco

- [ ] 1.1 Migration `00010_recorrencias_idempotencia.sql`: índice único parcial `(user_id, recurrence_id, competencia)` em `app.transactions`, sem filtro de `deleted_at`.
- [ ] 1.2 Migration aborta com mensagem clara se já houver duplicata antes do índice.
- [ ] 1.3 Queries sqlc: criar recorrência, listar com cursor, obter, atualizar, soft delete, `GetRecurrenceForUpdate` (`FOR UPDATE`), inserir ocorrência com `ON CONFLICT DO NOTHING`, atualizar ocorrências `planned` futuras, confirmar ocorrência por competência.
- [ ] 1.4 `task check-gen` limpo após o sqlc.

## Domínio

- [x] 2.1 `domain.Recurrence` valida: tipo, valor positivo, dia 1 a 31, conta ou cartão, fim não anterior ao início.
- [x] 2.2 Função pura que gera a lista de competências entre início e horizonte, respeitando fim e o teto **total** da série. Cada série gera no máximo 60 ocorrências no total, somando todas as chamadas (`jaGeradas + novas ≤ 60`; constante única `MaxOcorrenciasPorSerie = 60`, provisória). Cada chamada gera da competência seguinte à última gerada até o menor entre: fim da série, horizonte de 12 meses a partir da competência atual, e o teto total. Ao atingir 60, a série não gera mais nada, sem erro. Sem `time.Now`.
- [x] 2.3 Dia 31 cai no último dia do mês em fevereiro e meses de 30 dias.
- [x] 2.4 Teste de pureza do B03 continua passando.

## Serviço

- [ ] 3.1 `RecorrenciasService` com criar, obter, listar, editar, excluir, confirmar.
- [ ] 3.2 Geração idempotente: trava a recorrência, insere com `ON CONFLICT DO NOTHING`, devolve quantas foram criadas.
- [ ] 3.3 Editar altera só `planned` de competências não confirmadas.
- [ ] 3.4 Excluir marca a recorrência e as `planned` futuras com `deleted_at`; `posted` fica.
- [ ] 3.5 Confirmar: `planned` → `posted`; já `posted` devolve a mesma transação; competência sem ocorrência → 404.
- [ ] 3.6 `user_id` só do contexto.
- [ ] 3.7 Cursor `(criada, id)`, teto de 200, cursor inválido → `ErrCursorInvalido`.

## Handlers

- [ ] 4.1 Cinco handlers e confirmar substituindo os stubs da B04a.
- [ ] 4.2 Corpo estrito, limite de 1 MiB, campo desconhecido → 400.
- [ ] 4.3 Regra violada → 400 `regra_violada`; referência inválida → 400 `campo_invalido`.
- [ ] 4.4 Sem token → 401 em todas as rotas; serviço não chamado.
- [ ] 4.5 Serviço desligado → 501.

## Testes de integração (Postgres real, `hub_app`, RLS)

- [ ] 5.1 Criar mensal com conta; criar com cartão; conta e cartão juntos recusados pelo banco e pela aplicação.
- [ ] 5.2 Fim antes do início recusado.
- [ ] 5.3 Geração: uma ocorrência `planned` por competência do início ao horizonte, sem passar do fim.
- [ ] 5.4 **Concorrência:** 10 gerações simultâneas da mesma recorrência → exatamente uma linha por competência, nenhum erro 500.
- [ ] 5.5 **Concorrência de confirmação:** 2 confirmações simultâneas da mesma competência → uma `posted`, a outra devolve a mesma transação.
- [ ] 5.6 Geração repetida não cria duplicata nem altera ocorrência já `posted`.
- [ ] 5.7 Excluir ocorrência e gerar de novo não a ressuscita.
- [ ] 5.8 Editar a regra não altera ocorrência `posted`.
- [ ] 5.9 Excluir recorrência some da listagem e as `planned` futuras somem do saldo projetado; `posted` continua.
- [ ] 5.10 Dia 31 em fevereiro cai em 28 ou 29.
- [ ] 5.11 Usuário B não lê, edita, confirma nem exclui recorrência de A; lista de B vazia.
- [ ] 5.12 Conta, cartão ou categoria de outro usuário, ou inexistente: mesma mensagem 400 `campo_invalido`.
- [ ] 5.13 Paginação com 5 recorrências criadas no mesmo instante: 3 páginas, sem repetir nem perder.
- [ ] 5.14 Migration `00010` falha de forma clara quando há duplicata prévia.

## Testes de handler (dublê)

- [ ] 6.1 Listar, criar, obter, editar, excluir, confirmar.
- [ ] 6.2 Regra de negócio → 400 `regra_violada`.
- [ ] 6.3 Cursor inválido → 400 `cursor_invalido`.
- [ ] 6.4 Lista de sentinelas inclui todos os erros novos.

## Verificação

- [ ] 7.1 `gofmt` e `go vet` limpos.
- [ ] 7.2 Pacotes de teste passando, com Docker.
- [ ] 7.3 `task lint`, `task test`, `task build`, `task check-gen`.
- [ ] 7.4 `openspec validate b07-recorrencias`.
- [ ] 7.5 Revisão de segurança (Agente 2FA e Firewall Jr.) antes da Dona Minúcia. Não há login, pagamento nem dado pessoal novo nesta fase, mas a regra de isolamento entre usuários é revisada.
