# Spec Delta

## Purpose

Permite registrar entrada e saída de dinheiro — receita, despesa, estorno e transferência — com a mesma regra que calcula saldo, mantendo cada usuário isolado e o histórico consultável.

## ADDED Requirements

### Requirement: Os quatro tipos de transação são aceitos

A API SHALL aceitar `income`, `expense`, `refund` e `transfer`, recusando qualquer outro.

#### Scenario: Tipo desconhecido

- **WHEN** o tipo não é um dos quatro
- **THEN** a resposta é 400

#### Scenario: Valor não positivo

- **WHEN** o valor é zero ou negativo
- **THEN** a resposta é 400, porque estorno usa `refund` com valor positivo

### Requirement: Exatamente uma origem por transação

Fora transferência, a transação SHALL ter conta **ou** cartão, nunca os dois nem nenhum.

#### Scenario: Conta e cartão juntos

- **WHEN** a transação informa conta e cartão
- **THEN** a resposta é 400 com código de regra violada

#### Scenario: Sem origem

- **WHEN** a transação não informa conta nem cartão
- **THEN** a resposta é 400

### Requirement: Transferência exige contas diferentes

Transferência SHALL ter conta de origem e destino, e as duas SHALL ser diferentes.

#### Scenario: Mesma conta nos dois lados

- **WHEN** origem e destino são a mesma conta
- **THEN** a resposta é 400

#### Scenario: Transferência válida

- **WHEN** origem e destino são contas diferentes
- **THEN** a transação é criada e o saldo sai da origem e entra no destino

### Requirement: Estorno não passa do original

A soma dos estornos de uma transação SHALL NOT exceder o valor original.

#### Scenario: Estorno parcial

- **WHEN** uma despesa de 100 recebe estorno de 40
- **THEN** o estorno é aceito

#### Scenario: Estorno acima do restante

- **WHEN** já estornou 40 e tenta estornar 70 de uma despesa de 100
- **THEN** a resposta é 400

#### Scenario: Estorno do restante exato

- **WHEN** já estornou 40 e tenta estornar 60 de uma despesa de 100
- **THEN** o estorno é aceito

#### Scenario: Estorno de transação inexistente

- **WHEN** o `refundOfId` não existe
- **THEN** a resposta é 400

### Requirement: A competência é derivada quando omitida

Sem competência informada, o sistema SHALL usar o mês da data da transação.

#### Scenario: Data em março

- **WHEN** a data é 2026-03-10 e a competência não é informada
- **THEN** a competência é 2026-03

### Requirement: A listagem filtra e pagina por cursor

A listagem SHALL aceitar filtros de competência, conta, cartão, categoria, status e tipo, e SHALL paginar por cursor com teto de 200.

#### Scenario: Filtro por competência

- **WHEN** o cliente filtra por 2026-03
- **THEN** só transações daquela competência voltam

#### Scenario: Ordem estável com transações no mesmo instante

- **WHEN** existem várias transações com a mesma data e o mesmo horário de criação
- **THEN** a paginação não repete nem pula registro, porque o id desempata

#### Scenario: Cursor inválido

- **WHEN** o cursor é inventado
- **THEN** a resposta é 400, não 500

### Requirement: A exclusão é lógica e reflete no saldo

Excluir SHALL fazer soft delete: a transação some da leitura e do saldo.

#### Scenario: Excluir reflete no saldo

- **WHEN** uma despesa de 50 é excluída
- **THEN** o saldo da conta volta ao valor anterior

#### Scenario: Excluir transação inexistente

- **WHEN** o identificador não existe
- **THEN** a resposta é 404

### Requirement: Transação pertence ao usuário da sessão

Toda operação SHALL usar o `user_id` do token.

#### Scenario: Um usuário acessa transação de outro

- **WHEN** B tenta ler ou excluir transação de A
- **THEN** a resposta é 404

#### Scenario: Lista de B

- **WHEN** B lista transações
- **THEN** nenhuma transação de A aparece

### Requirement: Erro de regra devolve 400, não 500

Toda violação de regra de negócio SHALL ser traduzida para 400 com código próprio.

#### Scenario: Regra violada

- **WHEN** a criação viola uma regra do domínio
- **THEN** a resposta é 400 com código `regra_violada`

#### Scenario: Sentinela sem mapeamento

- **WHEN** um erro sentinela do serviço não tem caso na tradução
- **THEN** o teste de sentinelas falha, porque o erro cairia em 500
