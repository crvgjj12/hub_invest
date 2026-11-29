# P5 — Porta local fixa e configurável

**Status:** proposta · **Decide:** CTO + Cibersegurança · **Vale antes de:** B02

## Proposta

Porta local fixa e configurável, padrão **3333** — não aleatória.

## Por quê

O link de recuperação de senha do Supabase Auth precisa de uma URL de retorno cadastrada; porta aleatória quebraria o fluxo a cada execução.

## Consequências

- URL de redirect cadastrada no painel: `http://127.0.0.1:3333/...`.
- Mudar a porta exige mudar o painel.
- Continua escutando só em `127.0.0.1`.
