# D1 — Compra no cartão e fechamento da fatura

**Status:** aceita · **Vale antes de:** B08

## Contexto

Uma compra feita no dia do fechamento (ou depois) não pode entrar na fatura que está fechando: o valor ainda não foi cobrado.

## Decisão

Compra com data **igual ou posterior** ao dia de fechamento vai para a **próxima** fatura. Dia de fechamento inexistente no mês (ex.: 31 em fevereiro) usa o **último dia** do mês.

## Consequências

- Regra pura em `internal/domain`, testada com véspera, dia exato, dia seguinte, virada de ano, fevereiro e dia 31.
- Front não recalcula fatura: consome o que a API devolve.
