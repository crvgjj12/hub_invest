# Proposta: B03 — Domínio financeiro puro

## Por que

As regras de dinheiro, parcelamento, fatura e saldo decidem o resultado que o usuário vê. Hoje não existem: sem elas a API não tem o que mostrar e cada tela inventaria a sua conta. Elas precisam ser puras, testáveis sem banco e idênticas para API e Frontend.

## O que muda

- Novo pacote `internal/domain`, sem I/O, sem `time.Now`.
- Dinheiro em centavos (`Cents` é `int64`), com leitura e escrita de valores em BRL.
- Divisão de parcelas que nunca perde centavo: o resto vai para a primeira.
- Fatura de uma compra conforme D1 (dia do fechamento pertence à fatura seguinte) e D2 (competência é o mês de vencimento).
- Saldo do mês, saldo de conta, limite disponível do cartão e total da fatura, considerando D3 (transferência não é receita/despesa) e D4 (`planned` fora do saldo real).
- Estorno reduz o total.
- `testdata/money_vectors.json` publicado para o Frontend conferir a mesma formatação.

## Fora de escopo

- HTTP, banco, OpenAPI, `sqlc`: nada disso entra aqui.
- Recorrências e importação do HTML antigo (B07, B11–B13).
- Arredondamento de juros, multa ou conversão de moeda: não existem na Fase 1.

## Capabilities

- `dominio-financeiro`: cálculos de dinheiro, parcelas, fatura, saldo e limite.

## Riscos

- Regra de fatura é fácil de inverter (dia do fechamento é inclusivo para a próxima): coberto por teste de véspera, dia exato e dia seguinte.
- `int64` pode estourar em soma de valores absurdos: toda soma verifica overflow e devolve erro.
- JSON no navegador perde precisão acima de 2^53: `Cents.IsJSSafe` expõe o limite.
