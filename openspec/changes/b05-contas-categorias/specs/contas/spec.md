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

### Requirement: A listagem pagina por cursor com teto

Contas e categorias SHALL paginar por cursor com ordem estável `(nome, id)`, e `limit` SHALL NOT passar de 200.

#### Scenario: Página com mais itens que o limite

- **WHEN** existem 4 categorias e o cliente pede limite 2
- **THEN** vêm 2 e a resposta traz `nextCursor`

#### Scenario: Segunda página

- **WHEN** a segunda página é pedida com o cursor recebido
- **THEN** vêm os 2 itens seguintes, sem repetir nem pular

#### Scenario: Limite acima do teto

- **WHEN** o cliente pede `limit=201`
- **THEN** a resposta é 400, não um corte silencioso para 200

#### Scenario: Cursor inválido

- **WHEN** o cliente manda um cursor inventado
- **THEN** a resposta é erro claro, não 500

### Requirement: Categoria pertence ao usuário da sessão

Toda operação de categoria SHALL usar o `user_id` do token, nunca do corpo.

#### Scenario: Um usuário acessa categoria de outro

- **WHEN** o usuário B tenta ler, editar ou excluir categoria de A
- **THEN** a operação devolve 404

#### Scenario: Lista de B não mostra categoria de A

- **WHEN** B lista as categorias
- **THEN** nenhuma categoria de A aparece

### Requirement: Subcategoria exige pai do mesmo usuário

Ao criar uma subcategoria, o pai SHALL existir e ser do mesmo usuário.

#### Scenario: Pai de outro usuário

- **WHEN** B tenta criar categoria com pai de A
- **THEN** a resposta é 400 e nada é gravado

#### Scenario: Pai inexistente

- **WHEN** o `parentId` não existe
- **THEN** a resposta é 400

### Requirement: A hierarquia não aceita ciclo

Editar uma categoria SHALL NOT permitir que ela vire descendente de si mesma.

#### Scenario: A vira filha de B, que é filha de A

- **WHEN** o cliente tenta definir o pai de A como B, sendo B filha de A
- **THEN** a resposta é 400 e o vínculo não muda

#### Scenario: Categoria como pai de si mesma

- **WHEN** o `parentId` é a própria categoria
- **THEN** a resposta é 400

#### Scenario: Remover o pai

- **WHEN** a edição pede para limpar o pai
- **THEN** a categoria fica sem pai

### Requirement: Categoria com filha ativa não é excluída

Excluir uma categoria que tem subcategoria ativa SHALL ser recusado com 409.

#### Scenario: Excluir pai com filha

- **WHEN** o cliente exclui uma categoria que tem filha ativa
- **THEN** a resposta é 409 e nada é excluído

#### Scenario: Excluir categoria sem filha

- **WHEN** a categoria não tem filha ativa
- **THEN** a exclusão passa e ela some das listas

### Requirement: Sem serviço configurado, a rota não finge sucesso

Quando o serviço não está ligado, as rotas SHALL responder 501.

#### Scenario: Servidor sem banco

- **WHEN** a API sobe sem banco configurado
- **THEN** as rotas de conta e de categoria respondem 501, não 200 com lista vazia

### Requirement: Autenticação vale para os handlers de conta e categoria

Nenhum handler de conta ou categoria SHALL responder sem token válido.

#### Scenario: Sem token

- **WHEN** qualquer rota de conta ou categoria é chamada sem `Authorization`
- **THEN** a resposta é 401 e o serviço não é chamado
