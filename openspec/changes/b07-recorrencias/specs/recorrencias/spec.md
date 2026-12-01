# Spec Delta

## Purpose

Permite cadastrar uma regra mensal (salário, aluguel, assinatura) que gera lançamentos previstos por competência, sem duplicar nenhum, e permite confirmar cada previsão como lançamento efetivo.

## ADDED Requirements

### Requirement: A regra exige conta ou cartão e fim após início

A API SHALL aceitar uma recorrência apenas com exatamente uma origem (conta ou cartão), dia do mês de 1 a 31, e fim, quando informado, não anterior ao início.

#### Scenario: Conta e cartão juntos

- **WHEN** a recorrência informa conta e cartão
- **THEN** a resposta é 400 com código `regra_violada`

#### Scenario: Sem origem

- **WHEN** a recorrência não informa conta nem cartão
- **THEN** a resposta é 400

#### Scenario: Fim antes do início

- **WHEN** a competência final é anterior à inicial
- **THEN** a resposta é 400

#### Scenario: Dia fora da faixa

- **WHEN** o dia do mês é 0 ou 32
- **THEN** a resposta é 400

### Requirement: Cada competência tem no máximo uma ocorrência por recorrência

O sistema SHALL garantir, no banco, uma única transação por par (recorrência, competência), e a geração SHALL ser idempotente.

#### Scenario: Geração repetida

- **WHEN** a geração roda duas vezes para o mesmo período
- **THEN** a segunda não cria linha nova e não causa erro

#### Scenario: Gerações simultâneas

- **WHEN** dez gerações da mesma recorrência rodam ao mesmo tempo
- **THEN** existe exatamente uma ocorrência por competência e nenhuma resposta é 500

#### Scenario: Ocorrência já confirmada

- **WHEN** a competência já tem ocorrência `posted` e a geração roda
- **THEN** a geração não cria outra linha para ela e não altera a `posted`

### Requirement: A geração respeita início, fim e horizonte

Cada série SHALL gerar no máximo 60 ocorrências no total, somando todas as chamadas (`jaGeradas + novas ≤ 60`; constante única `MaxOcorrenciasPorSerie = 60`, provisória). Cada chamada SHALL gerar da competência seguinte à última gerada até o menor entre: o fim da série (`endCompetencia`), o horizonte de doze meses a partir da competência atual, e o teto total. Ao atingir 60 ocorrências, a série SHALL NOT gerar mais nada, e isso não é erro.

#### Scenario: Recorrência com fim

- **WHEN** a regra começa em 2026-01 e termina em 2026-06
- **THEN** são criadas seis ocorrências, de janeiro a junho de 2026

#### Scenario: Recorrência sem fim

- **WHEN** a regra não tem fim e começa em 2026-01, com a competência atual em 2026-11
- **THEN** as ocorrências vão de 2026-01 a 2027-11

#### Scenario: Teto total da série entre 59 e 60

- **WHEN** a série já tem 59 ocorrências geradas
- **THEN** a chamada cria exatamente 1 ocorrência, chegando a 60

#### Scenario: Teto total atingido não gera nada

- **WHEN** a série já tem 60 ocorrências geradas
- **THEN** a chamada cria 0 ocorrências
- **AND** não devolve erro

#### Scenario: Retomada continua depois da última competência gerada

- **WHEN** a regra começa dez anos antes da competência atual e é chamada repetidamente
- **THEN** cada chamada continua depois da última competência já gerada, sem recomeçar do início
- **AND** a série para de gerar ao somar 60 ocorrências no total
- **AND** `MAX(competencia)` considera ocorrências excluídas logicamente, para a retomada não regredir

### Requirement: Dia 31 cai no último dia do mês

Quando o dia do mês não existe na competência, a ocorrência SHALL usar o último dia do mês.

#### Scenario: Dia 31 em fevereiro

- **WHEN** a regra é dia 31 e a competência é 2026-02
- **THEN** a data da ocorrência é 2026-02-28

#### Scenario: Dia 31 em ano bissexto

- **WHEN** a regra é dia 31 e a competência é 2028-02
- **THEN** a data da ocorrência é 2028-02-29

### Requirement: Confirmar efetiva a ocorrência sem recriar a linha

Confirmar SHALL mudar a ocorrência `planned` para `posted`, mantendo o mesmo identificador.

#### Scenario: Confirmação normal

- **WHEN** o usuário confirma a competência 2026-11 de uma recorrência
- **THEN** a transação vira `posted` e o identificador não muda

#### Scenario: Confirmação repetida

- **WHEN** a mesma competência é confirmada de novo
- **THEN** a resposta é 200 com a mesma transação, sem erro

#### Scenario: Competência sem ocorrência

- **WHEN** o usuário confirma uma competência que não foi gerada
- **THEN** a resposta é 404

#### Scenario: Confirmações simultâneas

- **WHEN** duas confirmações da mesma competência chegam ao mesmo tempo
- **THEN** uma efetiva e a outra devolve a mesma transação

### Requirement: Editar e excluir não alteram lançamentos efetivados

Editar a regra SHALL alterar só ocorrências `planned`. Excluir SHALL fazer soft delete da regra e das ocorrências `planned` futuras, e SHALL NOT remover ocorrências `posted`.

#### Scenario: Editar o valor

- **WHEN** o valor da regra muda
- **THEN** as ocorrências `planned` mudam e as `posted` continuam com o valor antigo

#### Scenario: Excluir a regra

- **WHEN** a regra é excluída
- **THEN** a regra e as `planned` futuras somem da leitura, e as `posted` permanecem

#### Scenario: Excluir uma ocorrência não a ressuscita

- **WHEN** uma ocorrência é excluída e a geração roda de novo
- **THEN** a ocorrência excluída não volta

### Requirement: A recorrência pertence ao usuário da sessão

Toda operação SHALL usar o `user_id` do token, e uma recorrência de outro usuário SHALL ser tratada como inexistente.

#### Scenario: Usuário B acessa recorrência de A

- **WHEN** B tenta ler, editar, confirmar ou excluir uma recorrência de A
- **THEN** a resposta é 404

#### Scenario: Lista de B

- **WHEN** B lista recorrências
- **THEN** nenhuma recorrência de A aparece

### Requirement: Referência a registro de outro usuário não revela existência

Conta, cartão ou categoria de outro usuário, ou inexistente, SHALL devolver a mesma resposta 400 `campo_invalido`.

#### Scenario: Conta de outro usuário

- **WHEN** a regra aponta para conta de outro usuário
- **THEN** a resposta é 400 `campo_invalido` com o campo

#### Scenario: Conta inexistente

- **WHEN** a regra aponta para conta que não existe
- **THEN** a resposta é idêntica à do caso anterior

### Requirement: A listagem pagina por cursor estável

A listagem SHALL paginar por cursor com ordem `(criada desc, id desc)` e teto de 200.

#### Scenario: Registros no mesmo instante

- **WHEN** cinco recorrências são criadas no mesmo instante
- **THEN** a paginação não repete nem pula registro

#### Scenario: Cursor inválido

- **WHEN** o cursor é inventado
- **THEN** a resposta é 400 `cursor_invalido`, não 500

### Requirement: Erro de regra devolve 400, não 500

Toda violação de regra SHALL ser traduzida para 400 com código próprio.

#### Scenario: Sentinela sem mapeamento

- **WHEN** um erro sentinela de recorrência não tem caso na tradução
- **THEN** o teste de sentinelas falha, porque o erro cairia em 500
