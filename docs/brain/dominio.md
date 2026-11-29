# Domínio financeiro (`internal/domain`)

Regras puras de dinheiro. Sem I/O, sem `time.Now`, testáveis sem banco. É a fonte da verdade que API e Frontend precisam respeitar.

## Tipos

| Tipo | Papel |
|---|---|
| `Cents` | dinheiro em centavos, `int64`. Nunca float. |
| `Calendar` | competência `YYYY-MM`, sem fuso. |
| `Card` | cartão com `ClosingDay` e `DueDay`. |
| `InvoiceRef` | fatura identificada pelo mês de vencimento. |
| `Transaction` | lançamento com tipo, valor, competência, conta/cartão e status. |

## Funções

| Função | Regra |
|---|---|
| `ParseBRL` / `FormatBRL` | `"R$ 1.234,56"` ↔ `123456`; entrada malformada falha |
| `SplitInstallments` | soma sempre igual ao total, resto na primeira (`10000` em 3 → `3334, 3333, 3333`) |
| `InvoiceFor` | D1: compra no dia do fechamento ou depois vai para a fatura seguinte; D2: competência = vencimento |
| `DueDate` | vencimento ajustado ao mês (dia 31 em fevereiro vira 28 ou 29) |
| `BalanceMonth` | receita − despesa + estorno; transferência fora; previsto fora |
| `AccountBalance` | transferência sai da origem e entra no destino |
| `AvailableLimit` | limite − compras + estornos; pode ficar negativo (estouro) |
| `InvoiceTotal` | compras − estornos do cartão na competência |

## Invariantes provadas por teste

- Soma das parcelas = total, sempre (varredura de 1 a 500 centavos por 1 a 40 parcelas).
- Compra na véspera, no dia e no dia seguinte ao fechamento caem em faturas conforme D1.
- Fevereiro de 28/29, dia 31, 2028, 2000 e 2100 tratados.
- Estorno reduz o total; transferência não vira receita nem despesa.
- Toda soma detecta estouro de `int64` e devolve erro.
- `Cents.IsJSSafe` marca valor acima de 2^53-1, que o JSON do navegador perderia.
- O pacote não importa `net`, `database/sql`, `os`, `log` nem usa `time.Now`.

## Para o Frontend

`testdata/money_vectors.json` é o contrato de leitura/escrita de BRL. Use-o em teste, em vez de reimplementar a regra em TypeScript.

## Onde está

- Código: `internal/domain/`
- Vetores: `testdata/money_vectors.json`
- Spec: `openspec/changes/b03-dominio-financeiro/`
