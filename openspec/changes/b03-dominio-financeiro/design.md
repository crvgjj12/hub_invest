# Design: B03 — Domínio financeiro puro

## Contexto

As regras de dinheiro precisam ser idênticas na API Go e no Frontend TypeScript, e verificáveis sem banco. Ficar dentro de `internal/domain` impede que handler ou query contaminem a regra.

## Decisões

- **`Cents int64`.** Um tipo, não `float64`. Toda soma passa por `addChecked`, que devolve erro em estouro.
- **`ParseBRL`/`FormatBRL` no domínio.** O Frontend consome os vetores de `testdata/money_vectors.json`; a regra de leitura não é duplicada em TS.
- **Datas como `time.Time` recebidas, nunca lidas.** Arredondamento de dia usa `Calendar.LastDay`, não `time.Now`.
- **`Calendar` em vez de `time.Time` para competência.** `YYYY-MM` é o que o banco guarda e o que a tela mostra; evita fuso.
- **Resto do parcelamento na primeira parcela.** É o que o critério de aceite exige e o que o usuário espera ver.
- **`MonthBalance.Net()` devolve erro.** O saldo de um mês pode estourar; esconder isso seria pior.
- **`SignedAmount` centraliza o sinal.** Um lugar decide que despesa é negativa e transferência é zero.

## Trade-off

`ParseBRL` aceita ponto como milhar quando há exatamente 3 dígitos depois — ambíguo por natureza. A regra escolhida segue o uso brasileiro e está coberta por vetores; entrada ambígua que não casa nenhum formato é recusada em vez de adivinhada.

## Riscos

- Inverter a inclusão do dia de fechamento muda toda fatura: coberto por três testes (véspera, dia, dia seguinte).
- `int64` no JSON: o limite seguro do JavaScript é exposto por `IsJSSafe` para o handler rejeitar antes de enviar.
