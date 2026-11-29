# Tarefas: B03 — Domínio financeiro puro

## Implementação

- [x] 1.1 `Cents` como `int64`, com leitura e escrita de BRL e erro em valor malformado.
- [x] 1.2 Detecção de estouro em toda soma (`addChecked`), devolvendo erro.
- [x] 1.3 Limite seguro para JSON no navegador (`IsJSSafe`).
- [x] 1.4 `Calendar` (`YYYY-MM`) com `Next`, `Prev`, `LastDay`, `ClampDay` e ano bissexto.
- [x] 1.5 `SplitInstallments`: soma sempre igual ao total, resto na primeira, recusa parcela zerada.
- [x] 1.6 `InvoiceFor`: D1 (fechamento inclusivo para a próxima) e D2 (competência = vencimento).
- [x] 1.7 `DueDate` com ajuste de dia em fevereiro e ano bissexto.
- [x] 1.8 `BalanceMonth`, `AccountBalance`, `AvailableLimit` e `InvoiceTotal` com D3 e D4.
- [x] 1.9 `Transaction.Validate`: conta **ou** cartão, nunca os dois; transferência exige contas distintas.
- [x] 1.10 `testdata/money_vectors.json` publicado para o Frontend.

## Testes

- [x] 2.1 Tabela de vetores de dinheiro lida do JSON publicado.
- [x] 2.2 Véspera, dia e dia seguinte ao fechamento.
- [x] 2.3 Fevereiro (28/29), dia 31 e ano bissexto (2028, 2000, 2100).
- [x] 2.4 Virada de mês e de ano, ida e volta.
- [x] 2.5 Parcelas: caso `10000 em 3`, soma invariante em varredura de 1 a 500 centavos.
- [x] 2.6 Estorno reduz total; transferência não é receita nem despesa.
- [x] 2.7 Estouro de `int64` em todas as somas.
- [x] 2.8 Pureza: proíbe rede, banco, `os`, `log`, aleatório e `time.Now`.

## Verificação

- [x] 3.1 `gofmt` limpo, `go vet` limpo.
- [x] 3.2 `go test ./internal/domain` passa; cobertura 93,5%.
- [x] 3.3 `task lint && task test && task build` na raiz.
- [x] 3.4 `openspec validate --all` passa.
- [x] 3.5 Grafo do graphify atualizado.
