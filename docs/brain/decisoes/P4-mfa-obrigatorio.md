# P4 — MFA TOTP obrigatório

**Status:** proposta · **Decide:** Cibersegurança · **Vale antes de:** B02

## Proposta

MFA TOTP obrigatório no Supabase Auth; a API exige `aal2` no token.

## Por quê

O CTO recomenda. Quem obrigar (API ou apenas painel) é decisão de Cybersegurança.

## Consequências se aprovada

- Token `aal1` recebe 401.
- O app precisa de tela de segundo fator.
- Recuperação passa a depender dos códigos de backup do TOTP.
