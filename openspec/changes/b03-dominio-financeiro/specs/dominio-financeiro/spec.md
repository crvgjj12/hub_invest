# Spec Delta

## Purpose

Fornece as regras financeiras puras do hub_invest — dinheiro, parcelas, fatura de cartão, saldo e limite — para que API e Frontend cheguem ao mesmo resultado, com valores sempre em centavos.

## ADDED Requirements

### Requirement: Dinheiro é sempre inteiro em centavos

Todo valor monetário SHALL ser representado em centavos inteiros. O sistema SHALL NOT usar ponto flutuante em cálculo monetário.

#### Scenario: Leitura de valor brasileiro

- **WHEN** o valor `"R$ 1.234,56"` é lido
- **THEN** o resultado é `123456` centavos

#### Scenario: Leitura de valor com ponto decimal

- **WHEN** o valor `"1234.56"` é lido
- **THEN** o resultado é `123456` centavos, o mesmo de `"1234,56"`

#### Scenario: Escrita de valor brasileiro

- **WHEN** o valor `123456` centavos é escrito
- **THEN** o texto é `"R$ 1.234,56"`
- **AND** `-5` centavos é escrito como `"-R$ 0,05"`

#### Scenario: Valor malformado é recusado

- **WHEN** o texto `"1.2.3"` ou `"1,234"` ou `"abc"` é lido
- **THEN** a leitura falha com erro de valor inválido
- **AND** nenhum valor é devolvido

#### Scenario: Valor acima do inteiro seguro do JavaScript é identificável

- **WHEN** um valor em centavos excede 2^53-1
- **THEN** o valor é marcado como não seguro para JSON no navegador

### Requirement: Divisão de parcelas não perde centavo

A divisão de um total em N parcelas SHALL produzir parcelas cuja soma é exatamente o total, com o resto na primeira parcela.

#### Scenario: Divisão com resto

- **WHEN** `10000` centavos são divididos em 3 parcelas
- **THEN** as parcelas são `3334`, `3333` e `3333`
- **AND** a soma é `10000`

#### Scenario: Parcelas iguais

- **WHEN** `100` centavos são divididos em 2 parcelas
- **THEN** as parcelas são `50` e `50`

#### Scenario: Divisão impossível é recusada

- **WHEN** o total é `5` centavos e o número de parcelas é `6`
- **THEN** a divisão falha, porque geraria parcela zerada

#### Scenario: Número de parcelas inválido é recusado

- **WHEN** o número de parcelas é `0` ou negativo
- **THEN** a divisão falha com erro de número de parcelas inválido

### Requirement: Compra no cartão cai na fatura correta

A fatura de uma compra SHALL seguir D1 e D2: compra no dia do fechamento ou depois vai para a fatura seguinte, e a competência é o mês de vencimento da fatura.

#### Scenario: Compra na véspera do fechamento

- **WHEN** o cartão fecha dia 20 e vence dia 10, e a compra é em 19 de março
- **THEN** a fatura fecha em março e a competência é abril

#### Scenario: Compra no dia do fechamento

- **WHEN** o cartão fecha dia 20 e vence dia 10, e a compra é em 20 de março
- **THEN** a compra entra na fatura que fecha em abril
- **AND** a competência é maio

#### Scenario: Fechamento no dia 31 em fevereiro

- **WHEN** o cartão fecha dia 31 e a compra é em 28 de fevereiro de ano não bissexto
- **THEN** o fechamento é tratado como o último dia do mês, e a compra vai para a fatura seguinte

#### Scenario: Ano bissexto e dia 29

- **WHEN** o cartão fecha dia 31 e a compra é em 29 de fevereiro de 2028
- **THEN** o último dia do mês é 29 e a compra vai para a fatura seguinte

#### Scenario: Vencimento antes do fechamento

- **WHEN** o cartão fecha dia 20 e vence dia 5
- **THEN** o vencimento cai no mês seguinte ao fechamento

#### Scenario: Virada de ano

- **WHEN** a compra é em 25 de dezembro, depois do fechamento
- **THEN** a competência é fevereiro do ano seguinte

#### Scenario: Cartão com dia inválido é recusado

- **WHEN** o dia de fechamento ou de vencimento é `0` ou maior que `31`
- **THEN** o cálculo falha com erro de dia inválido

### Requirement: Saldos respeitam o tipo e o estado do lançamento

O saldo SHALL somar receita, subtrair despesa, somar estorno e ignorar transferência; lançamentos previstos SHALL ficar fora do saldo real.

#### Scenario: Saldo do mês

- **WHEN** um mês tem receita de `500000`, despesas de `150000` e estorno de `20000`, todos efetivados
- **THEN** o resultado do mês é `370000` centavos

#### Scenario: Transferência não é receita nem despesa

- **WHEN** há uma transferência de `200000` entre contas
- **THEN** receita e despesa do mês permanecem inalteradas
- **AND** a conta de origem perde `200000` e a de destino ganha `200000`

#### Scenario: Estorno reduz o total

- **WHEN** uma despesa de `100000` recebe estorno de `100000`
- **THEN** o resultado do mês é `0`

#### Scenario: Lançamento previsto não entra no saldo real

- **WHEN** o único lançamento do mês está com estado `planned`
- **THEN** a despesa do mês é `0`

#### Scenario: Limite disponível do cartão

- **WHEN** o limite é `500000`, há compras de `150000` e estorno de `20000`
- **THEN** o limite disponível é `370000`

#### Scenario: Limite estourado

- **WHEN** as compras superam o limite em `100000`
- **THEN** o limite disponível é `-100000`, indicando estouro

### Requirement: Soma que estoura o inteiro vira erro

Toda soma de valores monetários SHALL detectar estouro de `int64` e devolver erro, em vez de um resultado incorreto.

#### Scenario: Estouro na soma de receitas

- **WHEN** duas receitas próximas do máximo de `int64` são somadas
- **THEN** a operação falha com erro de estouro

#### Scenario: Estouro ao somar despesas no saldo

- **WHEN** duas despesas no valor máximo de `int64` entram no mesmo saldo
- **THEN** a operação falha com erro de estouro

### Requirement: Domínio não depende de I/O

O pacote de domínio SHALL NOT importar rede, banco, sistema de arquivos, log ou gerador de números aleatórios, e SHALL NOT ler o relógio.

#### Scenario: Importação indevida falha o build

- **WHEN** um arquivo do domínio importa `net/http`, `database/sql`, `os` ou `log`
- **THEN** o teste de pureza falha apontando o arquivo e o pacote

#### Scenario: Leitura do relógio falha o teste

- **WHEN** um arquivo do domínio usa `time.Now`
- **THEN** o teste de pureza falha, porque o cálculo deixaria de ser determinístico
