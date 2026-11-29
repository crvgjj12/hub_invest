# Spec Delta

## Purpose

Publica o contrato HTTP da Fase 1 como fonte única de verdade entre API Go e Frontend TypeScript, com convenções fixas de dinheiro, erro e paginação, e comportamento honesto para rotas que ainda não têm implementação.

## ADDED Requirements

### Requirement: Recursos de dados ficam em /api/v1

Todo recurso de dados SHALL ser servido sob `/api/v1`. `health` e `config/public` SHALL continuar sem versão, por serem de serviço.

#### Scenario: Rota de dados versionada

- **WHEN** o cliente lista contas
- **THEN** a rota é `GET /api/v1/accounts`

#### Scenario: Rota de serviço não versionada

- **WHEN** o cliente consulta a saúde do processo
- **THEN** a rota é `GET /api/health`, sem `v1`

### Requirement: Erro tem formato único

Toda resposta de erro SHALL usar o mesmo schema `Error`, com `code` e `message` obrigatórios, e `fields` e `requestId` opcionais.

#### Scenario: Erro de rota autenticada sem token

- **WHEN** uma rota `/api/v1` é chamada sem token
- **THEN** a resposta é 401 com corpo `{"error":{"code":"nao_autenticado","message":"..."}}`

#### Scenario: Código de erro é estável

- **WHEN** o mesmo erro acontece duas vezes
- **THEN** o `code` é o mesmo nas duas respostas

### Requirement: Toda rota de dados exige autenticação

Toda rota `/api/v1` SHALL exigir JWT do Supabase no cabeçalho `Authorization`. O `user_id` SHALL NOT vir do corpo nem da URL.

#### Scenario: Sem token

- **WHEN** qualquer rota `/api/v1` é chamada sem `Authorization`
- **THEN** a resposta é 401

#### Scenario: Não autenticado antes da B02

- **WHEN** a autenticação ainda não foi implementada
- **THEN** toda rota `/api/v1` responde 401 e nenhum dado é devolvido

### Requirement: Rota sem implementação responde 501

Rota publicada no contrato e sem implementação SHALL responder 501 com `code` `nao_implementado`, nunca dados falsos nem sucesso fictício.

#### Scenario: Rota publicada sem handler

- **WHEN** uma rota `/api/v1` do contrato é chamada com autenticação válida e ainda não tem implementação
- **THEN** a resposta é 501 com erro `nao_implementado`

### Requirement: Dinheiro é inteiro dentro do inteiro seguro do JavaScript

Todo valor monetário no contrato SHALL ser inteiro em centavos, com mínimo `-9007199254740991` e máximo `9007199254740991`.

#### Scenario: Valor no limite

- **WHEN** o cliente envia o valor `9007199254740991` centavos
- **THEN** o contrato aceita, porque está no limite

#### Scenario: Valor acima do limite

- **WHEN** o cliente envia `9007199254740992` centavos
- **THEN** o contrato recusa, porque o navegador perderia precisão

### Requirement: Listas são paginadas por cursor com limite máximo

Toda listagem SHALL aceitar `cursor` e `limit`, com `limit` no máximo 200, e SHALL devolver `nextCursor` quando houver mais itens.

#### Scenario: Limite máximo respeitado

- **WHEN** o cliente pede `limit=500`
- **THEN** o contrato recusa, porque o máximo é 200

#### Scenario: Próxima página

- **WHEN** existem mais itens do que o limite pedido
- **THEN** a resposta traz `nextCursor` preenchido

### Requirement: DTOs de escrita não aceitam campo de controle

Os schemas de criação e edição SHALL ser explícitos: SHALL NOT declarar `id`, `userId`, `createdAt`, `updatedAt` ou `deletedAt`.

#### Scenario: Corpo tenta forjar dono

- **WHEN** o cliente envia `userId` no corpo de criação
- **THEN** a requisição é recusada, porque o campo não existe no schema

#### Scenario: Corpo tenta trocar data de criação

- **WHEN** o cliente envia `createdAt` no corpo de edição
- **THEN** a requisição é recusada, porque o campo não existe no schema

### Requirement: Código gerado casa com o contrato

O código Go e TypeScript gerados SHALL ser cópia fiel do contrato. Regenerar SHALL NOT produzir diferença, e o contrato alterado sem regenerar SHALL falhar o build.

#### Scenario: Regerar não muda nada

- **WHEN** `task gen` roda duas vezes sobre o mesmo contrato
- **THEN** não há diferença no código gerado

#### Scenario: Contrato alterado sem regenerar

- **WHEN** o contrato muda e o código não é regerado
- **THEN** `task check-gen` falha

### Requirement: Rotas e operações têm identificador estável

Toda rota SHALL declarar `operationId`, de modo que os clientes Go e TypeScript recebam nomes estáveis.

#### Scenario: Operação sem identificador

- **WHEN** uma rota `/api/v1` é publicada sem `operationId`
- **THEN** o teste do contrato falha apontando a rota

### Requirement: Privacidade tem exportação e exclusão

O contrato SHALL publicar exportação completa dos dados do usuário e exclusão real, ambas exclusivas do dono dos dados.

#### Scenario: Exportação de dados

- **WHEN** o usuário autenticado pede `GET /api/v1/privacy/export`
- **THEN** a rota devolve o conjunto completo dos dados dele

#### Scenario: Exclusão exige confirmação explícita

- **WHEN** o cliente pede `DELETE /api/v1/privacy/account`
- **THEN** o corpo precisa conter a confirmação exata `EXCLUIR TUDO`

### Requirement: Operações repetíveis exigem chave de idempotência

Importação do legado, exportação e exclusão SHALL exigir `Idempotency-Key`, para que repetir a chamada não repita o efeito.

#### Scenario: Importação sem chave

- **WHEN** `POST /api/v1/import/legacy` é chamado sem `Idempotency-Key`
- **THEN** a requisição é recusada

#### Scenario: Mesma chave duas vezes

- **WHEN** a importação é chamada duas vezes com a mesma chave
- **THEN** o efeito acontece uma vez só
