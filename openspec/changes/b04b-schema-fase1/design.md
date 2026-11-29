# Design: B04b — Schema da Fase 1

## Contexto

Este item completa o esquema sem mudar as defesas do B01-local. A decisão que governa tudo: **o banco é a última linha**, então constraint e RLS valem mesmo se o Go errar.

## Decisões

- **Total de fatura derivado.** Não existe coluna `total` em `invoices`. Gravar o total criaria duas verdades que divergem no primeiro bug de reprocessamento. O total sai de `sum(amount)` das transações do cartão na competência.
- **RLS por laço sobre `pg_class`.** A migration `00004` listava quatro tabelas à mão. Tabela nova esqueceria de entrar. A `00008` percorre o schema e aplica RLS, grants e políticas em tudo que existe — inclusive o que for criado depois, se a migration rodar de novo.
- **FK composta em toda referência.** `invoice_id`, `recurrence_id` e `installment_plan_id` estavam soltos em `transactions`. Sem a FK composta, A gravaria transação apontando fatura de B e o banco aceitaria — a checagem de FK não passa pelo RLS.
- **Hash do item, não o conteúdo.** `imported_items` guarda o hash, com único por `(user_id, origem, item_hash)`. Importar duas vezes colide e é tratado como "já importado". Item alterado gera outro hash e entra como divergência — não sobrescreve, não duplica.
- **`idempotency_keys` com unique por operação.** A mesma chave em `import` e `export` é legítima; na mesma operação, não.
- **Agregados em SQL, não em laço.** `SumByCompetencia`, `SumByCategoryCompetencia` e `CardUsage` fazem a conta no banco. O teste conta as consultas e falha se passar de duas.
- **`CardUsage` subtrai estorno.** Primeira versão somava tudo como positivo e o teste pegou: 17000 em vez de 13000. Estorno libera limite, então entra negativo.

## Trade-off

`SumByCompetencia` devolve uma linha por tipo, não um objeto pronto. Isso mantém a query simples e deixa a montagem para a camada `app` — que ainda não existe. A alternativa (query devolvendo JSON) esconderia a conta dentro do banco, onde é mais difícil de testar.

## Riscos

- Migration de RLS que roda por laço pode mascarar uma tabela criada em migration posterior: por isso a `00008` é a última em ordem numérica, e o teste confere o estado final, não o passo.
- `imported_items.item_hash` depende de o importador gerar hash estável (ordem de chaves, normalização de texto). Isso é regra do importador (B12), não do banco; o teste aqui garante só a unicidade.
- Índice por `competencia` sem `user_id` na mesma ordem pode não ser usado sob RLS; o índice real é `(user_id, competencia)`, e o teste confere presença, não plano de execução.
