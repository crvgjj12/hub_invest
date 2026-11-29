# Spec Delta

## Purpose

Completa o esquema de dados da Fase 1 com as tabelas que faltavam, mantendo as três defesas do B01-local (privilégio mínimo, RLS forçado, FK composta) e adicionando idempotência à importação.

## ADDED Requirements

### Requirement: O esquema cobre tudo que o contrato publica

O schema `app` SHALL conter as tabelas de todas as rotas de dados do contrato da Fase 1: contas, categorias, cartões, transações, faturas, recorrências, planos parcelados, itens importados e chaves de idempotência.

#### Scenario: Tabela faltando

- **WHEN** o teste lista as tabelas de `app`
- **THEN** todas as tabelas esperadas existem

### Requirement: Toda tabela tem o dono do dado

Toda tabela de `app` SHALL ter coluna `user_id` obrigatória.

#### Scenario: Tabela sem user_id

- **WHEN** uma tabela de `app` não declara `user_id`
- **THEN** o teste de esquema falha apontando a tabela

### Requirement: Toda tabela tem as três políticas

Toda tabela de `app` SHALL ter política de `SELECT`, `INSERT` e `UPDATE` por `user_id`, além de RLS ligado e forçado.

#### Scenario: Tabela com RLS sem política

- **WHEN** uma tabela tem RLS ligado mas não tem política de `SELECT`
- **THEN** o teste de política falha apontando a tabela

#### Scenario: Tabela nova entra na regra

- **WHEN** uma migration cria tabela nova em `app`
- **THEN** a migration de RLS a alcança, porque o laço percorre o schema inteiro

### Requirement: Referência entre tabelas nunca cruza usuário

Toda coluna de referência em `app` SHALL ter FK composta com `user_id`.

#### Scenario: Transação aponta fatura de outro usuário

- **WHEN** a sessão é de A e o insert referencia `invoice_id` de B
- **THEN** o banco recusa por violação de chave estrangeira

#### Scenario: Fatura de outro usuário não é lida

- **WHEN** a sessão é de A e existem faturas de A e de B
- **THEN** a consulta devolve só a fatura de A

### Requirement: Fatura é por cartão e competência, uma só

SHALL existir no máximo uma fatura por cartão em cada competência para cada usuário, e o vencimento SHALL NOT ser anterior ao fechamento.

#### Scenario: Fatura duplicada

- **WHEN** já existe fatura do cartão em `2026-03` e outra é inserida para a mesma competência
- **THEN** o banco recusa pela restrição única

#### Scenario: Vencimento antes do fechamento

- **WHEN** o vencimento é anterior ao fechamento
- **THEN** o banco recusa

### Requirement: O total da fatura é derivado

O total da fatura SHALL ser calculado das transações, nunca gravado em coluna.

#### Scenario: Total confere com as transações

- **WHEN** o total da fatura é consultado
- **THEN** o valor é a soma das transações do cartão na competência, menos estornos

### Requirement: Recorrência exige conta ou cartão e fim após início

Uma recorrência SHALL ter exatamente uma entre conta e cartão, e o fim, quando informado, SHALL NOT ser anterior ao início.

#### Scenario: Recorrência com conta e cartão

- **WHEN** a recorrência informa conta e cartão ao mesmo tempo
- **THEN** o banco recusa

#### Scenario: Fim antes do início

- **WHEN** o mês final é anterior ao inicial
- **THEN** o banco recusa

### Requirement: Parcelamento não começa depois do total de parcelas

O número da parcela inicial SHALL NOT ser maior que o total de parcelas do plano.

#### Scenario: Começar em 4 de 3

- **WHEN** o plano tem 3 parcelas e a inicial é 4
- **THEN** o banco recusa

### Requirement: Importação é idempotente por item

Cada item importado SHALL ter um hash de conteúdo, com restrição única por usuário e origem. Importar o mesmo item duas vezes SHALL criar uma linha só.

#### Scenario: Importar duas vezes

- **WHEN** o mesmo item, com o mesmo hash, é importado duas vezes
- **THEN** o banco recusa a segunda gravação e o total importado permanece 1

#### Scenario: Item alterado no HTML

- **WHEN** o mesmo item aparece com conteúdo diferente, gerando outro hash
- **THEN** entra como linha nova (divergência), sem sobrescrever a anterior

### Requirement: Operação repetível tem chave única

Uma chave de idempotência SHALL ser única por usuário e operação, e a mesma chave PODE ser reutilizada em operação diferente.

#### Scenario: Mesma chave na mesma operação

- **WHEN** a mesma chave é registrada duas vezes na mesma operação
- **THEN** o banco recusa a segunda

#### Scenario: Mesma chave em outra operação

- **WHEN** a mesma chave é usada numa operação diferente
- **THEN** o banco aceita

### Requirement: O dashboard não faz uma consulta por item

Os agregados do mês SHALL sair de consultas de agregação, cujo número não cresce com a quantidade de transações.

#### Scenario: Resumo independente do volume

- **WHEN** o resumo do mês é montado com 20 ou com 2000 transações
- **THEN** o número de consultas é o mesmo

#### Scenario: Total confere com cálculo externo

- **WHEN** o total de despesas do mês é consultado
- **THEN** o valor é igual à soma calculada fora do SQL

### Requirement: Estorno libera limite do cartão

O limite usado SHALL ser a soma das compras menos a soma dos estornos, incluindo parcelas futuras não pagas.

#### Scenario: Compra e estorno

- **WHEN** há compras de 150 e estorno de 20
- **THEN** o limite usado é 130

### Requirement: Consultas frequentes têm índice

SHALL existir índice para os filtros que o contrato promete: competência em transações e usuário em contas.

#### Scenario: Filtro por competência

- **WHEN** o inventário de índices é consultado
- **THEN** existe índice cobrindo `competencia` em `transactions`
