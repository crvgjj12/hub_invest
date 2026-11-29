# Spec Delta

## Purpose

Permite ao usuário manter suas contas pela API, com exclusão que não quebra o histórico e saldo sempre derivado das transações, mantendo cada usuário isolado nos seus próprios dados.

## ADDED Requirements

### Requirement: Contas pertencem ao usuário da sessão

Toda operação de conta SHALL usar o `user_id` do token. O sistema SHALL NOT aceitar `user_id` por corpo, query ou cabeçalho.

#### Scenario: Corpo tenta definir dono

- **WHEN** o corpo da criação traz `userId`
- **THEN** a requisição é recusada com 400, porque o campo não existe no DTO

#### Scenario: Um usuário acessa conta de outro

- **WHEN** o usuário B tenta ler, editar ou excluir conta de A
- **THEN** a operação devolve 404, sem revelar que a conta existe

### Requirement: Conta pode ser criada, lida, editada e excluída

A API SHALL oferecer criação, leitura, edição e exclusão de contas.

#### Scenario: Criação

- **WHEN** o usuário cria uma conta com nome e tipo válidos
- **THEN** a resposta é 201 com a conta criada

#### Scenario: Leitura de conta inexistente

- **WHEN** o identificador não existe
- **THEN** a resposta é 404

#### Scenario: Identificador malformado

- **WHEN** o identificador não é um UUID
- **THEN** a resposta é 400

### Requirement: A edição aplica só os campos enviados

A edição SHALL alterar apenas os campos presentes no corpo; os ausentes permanecem como estavam.

#### Scenario: Editar só o nome

- **WHEN** o corpo traz apenas `name`
- **THEN** o nome muda e tipo e saldo inicial continuam iguais

### Requirement: A exclusão é lógica e preserva o histórico

Excluir uma conta SHALL fazer soft delete: ela some das listas e das leituras, e as transações que apontam para ela permanecem.

#### Scenario: Conta excluída some das listas

- **WHEN** a conta é excluída
- **THEN** ela não aparece na listagem nem na leitura por id

#### Scenario: Histórico preservado

- **WHEN** existe uma transação na conta e a conta é excluída
- **THEN** a transação continua existindo

#### Scenario: Excluir duas vezes

- **WHEN** a mesma conta é excluída duas vezes
- **THEN** a segunda devolve 404

### Requirement: O saldo é calculado, nunca gravado

O saldo de uma conta SHALL ser derivado do saldo inicial mais as transações efetivadas da conta.

#### Scenario: Saldo com receita e despesa

- **WHEN** o saldo inicial é 1000 e há receita de 500 e despesa de 200
- **THEN** o saldo é 1300

#### Scenario: Transação prevista não conta

- **WHEN** existe transação com status `planned`
- **THEN** ela não entra no saldo

### Requirement: A entrada é validada no servidor

O serviço SHALL validar nome, tipo, instituição e saldo antes de gravar, devolvendo 400 com o campo.

#### Scenario: Nome vazio

- **WHEN** o nome é vazio
- **THEN** a resposta é 400 citando o campo

#### Scenario: Tipo desconhecido

- **WHEN** o tipo não está na lista permitida
- **THEN** a resposta é 400

#### Scenario: Saldo fora do inteiro seguro

- **WHEN** o saldo inicial excede 2^53-1
- **THEN** a resposta é 400

### Requirement: Sem serviço configurado, a rota não finge sucesso

Quando o serviço de contas não está ligado, as rotas SHALL responder 501.

#### Scenario: Servidor sem banco

- **WHEN** a API sobe sem banco configurado
- **THEN** as rotas de conta respondem 501, não 200 com lista vazia

### Requirement: Autenticação vale para os handlers de conta

Nenhum handler de conta SHALL responder sem token válido.

#### Scenario: Sem token

- **WHEN** qualquer rota de conta é chamada sem `Authorization`
- **THEN** a resposta é 401 e o serviço não é chamado
