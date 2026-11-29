# Proposta: B06 — API de transações

## Por que

Conta e categoria existem, mas sem transação não há dinheiro se movendo: o saldo é sempre o inicial e nenhum relatório faz sentido. Este item é o que transforma o cadastro em controle financeiro.

## O que muda

- `TransacoesService` com criação, leitura, edição, exclusão e listagem.
- Quatro tipos: receita, despesa, estorno e transferência.
- Validação de regra pelo `domain`, a mesma que calcula saldo — duas regras seriam duas verdades.
- Estorno limitado ao original: a soma dos estornos não passa do valor estornado.
- Transferência exige contas diferentes.
- Filtros por competência, conta, cartão, categoria, status e tipo.
- Paginação por cursor com ordem `(data desc, criada desc, id desc)`.
- Soft delete: a transação some e o saldo reflete.
- Handlers substituindo os stubs, com tradução de erro de regra para 400.

## Fora de escopo

- Recorrências: B07.
- Faturas e limite: B08.
- Parcelamento: B09.

## Capabilities

- `transacoes`: registro de movimento de dinheiro com integridade de regra.

## Riscos

- Estorno sem limite inflaria o saldo: coberto por teste de estorno parcial, excesso e valor exato restante.
- Ordem instável na paginação: a importação cria várias transações no mesmo instante, então o cursor leva data, criada e id.
- Erro de regra não mapeado vira 500: o mesmo bug do B05. Coberto pela lista de sentinelas no teste.
