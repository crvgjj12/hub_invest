# P6 — Só chaves JWT assimétricas

**Status:** proposta · **Decide:** CTO + Cibersegurança · **Vale antes de:** B02

## Proposta

Aceitar apenas JWT assinado com chave assimétrica (RS256/ES256). Recusar **HS256** e **none**.

## Por quê

Com segredo compartilhado (HS256) o JWKS do projeto não serve para validar, e qualquer vazamento do segredo permite forjar tokens.

## Consequências

- Validação fixa o algoritmo permitido; `alg` do token não decide nada.
- Troca de chave no JWKS funciona sem reiniciar o app.
