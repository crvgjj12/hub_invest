# Design: B07 — Recorrências

## Contexto

B03 já fixou a regra de dinheiro e de competência. B04b criou a tabela `app.recurrences` com conta ou cartão, fim após início e isolamento por `user_id`. B06 criou `app.transactions` com `recurrence_id` e `status` (`planned` ou `posted`, D4).

O que falta: a tabela de transações **não tem** nenhuma garantia de que uma recorrência gere uma única linha por competência. Há índices, mas nenhum é único para `(recurrence_id, competencia)`. Sem essa garantia, a idempotência fica só no código, e código sozinho não segura duas requisições simultâneas.

## Decisões

- **Índice único no banco, não só no código.** Migration `00010_recorrencias_idempotencia.sql`:

  ```sql
  create unique index transactions_recorrencia_competencia_uq
    on app.transactions (user_id, recurrence_id, competencia)
    where recurrence_id is not null;
  ```

  Sem `where deleted_at is null`. Se o índice ignorasse linhas excluídas, excluir uma ocorrência e gerar de novo a recriaria. Quem excluiu uma ocorrência não quer vê-la voltar.

- **Geração com `INSERT ... ON CONFLICT DO NOTHING`.** Conflito no índice vira "já existe", não erro. A conta de quantas linhas foram criadas volta para o serviço.

- **Trava da recorrência antes de gerar.** `SELECT ... FOR UPDATE` na linha da recorrência, na mesma transação da geração. Duas gerações da mesma regra andam em fila; gerações de regras diferentes não se bloqueiam. A trava é a segunda linha de defesa: o índice garante o resultado, e a trava evita que duas gerações façam o mesmo trabalho e gerem conflitos em massa.

- **Horizonte de geração e teto total.** Cada série gera no máximo **60 ocorrências no total**, somando todas as chamadas (`jaGeradas + novas ≤ 60`; constante única `MaxOcorrenciasPorSerie = 60`, provisória). Cada chamada gera da competência seguinte à última gerada até o menor entre: fim da série, horizonte de 12 meses a partir da competência atual, e o teto total. Ao atingir 60, a série não gera mais nada, sem erro. Os números (12 meses e teto de 60) foram definidos pelo Padre Néon.

  **O teto é do total da série, não por chamada.** Uma recorrência que começou em 2000 não vai acumular centenas de linhas: ela gera até 60 competências e para. A retomada continua de `MAX(competencia) + 1`, e não do início, porque uma chamada anterior pode ter parado no teto ou no fim — recomeçar do início só reproduziria o que já existe.

  Ao calcular `MAX(competencia)` **não se filtra `deleted_at`**: é a mesma regra do índice único (que também não filtra). Se a última ocorrência foi excluída logicamente, a retomada continua depois dela em vez de regredir e tentar recriar competência já existente. (Confirmado pelo Padre Néon.)

- **Competência atual vem de fora.** `RecorrenciasService` recebe `hoje` como parâmetro (de um relógio injetado). O domínio não lê o relógio, para o teste de pureza do B03 continuar passando.

- **Confirmar é idempotente.** Confirmar uma ocorrência já `posted` devolve 200 com a mesma transação. Não é erro: um retry de rede não deve virar 400. Confirmar competência sem ocorrência devolve 404.

- **Editar e excluir mexem só em `planned`.** A edição da regra altera ocorrências `planned` de competências ainda não confirmadas. `posted` não muda, como diz o contrato B04a ("editar a regra não altera transações já efetivadas"). Exclusão é soft delete na recorrência e nas ocorrências `planned` futuras (`deleted_at`). Como `hub_app` não tem `DELETE` (B04 / 00004), tudo é `UPDATE`.

- **Erro de referência sem oráculo.** `classificarErroBanco` (criado no B06) traduz `23503` em `ErroDeReferencia`. Conta, cartão ou categoria de outro usuário, ou inexistente, devolvem a mesma mensagem 400 `campo_invalido`.

- **Ordem do cursor `(criada desc, id desc)`.** Mesmo critério de B06: o id desempata registros criados no mesmo instante.

## Trade-off

Gerar sob demanda em vez de job agendado é mais simples e não exige infraestrutura nova. O custo é que uma competência só aparece como `planned` depois que alguém consulta ou confirma. Para o saldo projetado do dashboard (B10), isso precisa ser chamado antes de ler. Se isso incomodar, um job entra depois, e a idempotência já cobre a execução repetida.

## Riscos

- **Migration em tabela com dados:** o índice único falha se já existir duplicata. Hoje não há geração no sistema, então a tabela não tem `recurrence_id` preenchido em produção; a migration deve checar isso e parar com mensagem clara se houver linhas duplicadas.
- **Lock e latência:** a trava da recorrência serializa gerações da mesma regra. Volume alto por regra é improvável (uma série gera no máximo 60 linhas no total).
- **Fuso e dia 31:** dia 31 em fevereiro cai no último dia do mês, como diz a migration 00005. Teste de regressão obrigatório.
- **Migration roda como `hub_migrator`:** o `hub_app` não faz DDL. A ordem de execução segue o mesmo fluxo do B04b.
