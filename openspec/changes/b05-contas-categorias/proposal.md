# Proposta: B05 — API de contas e categorias

## Por que

Contas e categorias são a base de tudo: sem elas não há transação, fatura nem relatório. O contrato existe (B04a), o banco existe (B01-local/B04b) e a autenticação existe (B02-local), mas as rotas respondem 501 — não há como o Frontend testar nada de verdade.

## O que muda

- Camada `internal/app`: casos de uso de contas **e** categorias. O handler só traduz HTTP.
- Handlers de contas e categorias substituindo os stubs.
- **Paginação por cursor real** em contas e categorias, com teto de 200.
- Soft delete nas duas: some das listas e preserva o histórico.
- Subcategoria com pai do mesmo usuário, garantida pela FK composta.
- **Detecção de ciclo**: A→B→A é recusada, e não trava a listagem.
- Categoria com filha ativa não pode ser excluída.
- Saldo calculado das transações, nunca gravado em coluna.
- Validação no servidor antes do banco, com mensagem por campo.
- Corpo estrito: campo desconhecido é 400, fechando mass assignment.

## Como a paginação funciona

O cursor é opaco para o cliente: base64 de `(nome, id)` do último item. A ordem é `(nome, id)`, estável mesmo com nomes repetidos.

Por que não `offset`: com `offset`, inserir um item no meio empurra os seguintes para a próxima página e o cliente perde ou repete registro. Com cursor, não.

Limite acima de 200 é **400**, não corte silencioso: quem pediu 500 precisa saber que não vai receber 500.

## Fora de escopo

- Transações: B06.
- Filtro por intervalo de data na listagem: entra com B06, onde há volume.

## Capabilities

- `contas`: CRUD com isolamento por usuário e saldo derivado.
- `categorias`: CRUD com hierarquia, sem ciclo, e exclusão protegida.
- `paginacao-por-cursor`: ordem estável com teto de 200.

## Riscos

- Soft delete que não preserva histórico é pior que não excluir: coberto por teste que confere a transação viva após a exclusão.
- Ciclo em categoria vira laço infinito na listagem: coberto por teste A→B→A.
- Cursor inventado pelo cliente pode derrubar a API: coberto por teste que devolve erro claro.
- Handler com regra própria diverge do `app`: por isso o handler só converte.
