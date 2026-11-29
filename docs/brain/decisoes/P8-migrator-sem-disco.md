# P8 — Credencial de migração não fica no disco

**Status:** proposta · **Decide:** CTO + Cibersegurança · **Vale antes de:** B01

## Proposta

A credencial `hub_migrator` é **pedida a cada migração** e usada só em memória. Não é guardada, cifrada nem não.

## Por quê

Menos segredo no PC. DDL só roda quando alguém pede explicitamente.

## Consequências

- `hubctl migrate` pergunta a senha sem eco.
- O segredo não vai para DPAPI, log, histórico de shell nem argumento de linha de comando.
- Migração exige ação humana; não roda em background.
