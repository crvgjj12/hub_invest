# D8 — Cartão Inter: `myFuel`, `myMarket`, `myNaofixos`

**Status:** aceita · **Vale antes de:** B12

## Contexto

O HTML antigo tem três controles (`myFuel`, `myMarket`, `myNaofixos`) que o plano do CTO havia mapeado como categorias de despesa comuns. Eles somam na **fatura do cartão Inter**.

## Decisão

Importar cada um como **transação do cartão Inter**, com categoria própria — não como despesa avulsa de conta.

## Consequências

- Correção aplicada no importador (B12), não no HTML.
- Cada um recebe sua categoria; a soma cai na fatura certa.
- Sem copiar valores ou nomes reais: fixtures fictícias.
