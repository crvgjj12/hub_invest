# P1 — Sessão do `supabase-js` só em memória

**Status:** proposta · **Decide:** CTO + Cibersegurança · **Vale antes de:** B02

## Proposta

`persistSession: false` no cliente Supabase. Fechar o app exige novo login.

## Por quê

O padrão da biblioteca guarda o token no `localStorage`, que o requisito de segurança proíbe.

## Se recusada

O token volta ao disco e o requisito de "nenhum segredo em claro no PC" quebra.
