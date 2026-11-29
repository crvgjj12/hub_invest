# Proposta: B02-local — Autenticação, isolamento e segredos locais

## Por que

Toda rota de dados está publicada no contrato (B04a) e o banco isola por usuário (B01-local, B04b). Falta a peça que liga as duas: decidir **de quem** é a requisição e dar ao banco esse sujeito. Sem isso, as rotas respondem 401 para sempre e a API não serve para nada.

## O que muda

- Validação de JWT pelo JWKS do Supabase: assinatura, algoritmo, `iss`, `aud`, `exp`.
- Só algoritmo assimétrico (P6): `none` e `HS256` recusados.
- `aal2` obrigatório (P4): senha sozinha não basta.
- `sub` do token é o único `user_id` aceito — nunca do corpo ou da URL.
- Cache de JWKS que recarrega na troca de chave sem reiniciar, com cooldown contra abuso.
- Cofre local: DSN do `hub_app` cifrada por DPAPI, diretório com DACL só do usuário atual e herança desligada.
- `hubctl config` para gravar o segredo; `migrate`/`status`/`check` agora exigem TLS `verify-full` com CA.
- Rate limit em tentativas de autenticação falhas.
- Cabeçalhos de segurança (CSP, `nosniff`, `frame-ancestors`), limite de payload e decodificação estrita.
- `Idempotency-Key` ausente em rota que exige vira 400 com o campo.
- Reautenticação recente para `DELETE /privacy/account`.
- Middleware com teste anti-bypass: se alguém trocar o `withAuth` por um que libera, o teste falha.

## Fora de escopo

- Login real, MFA real e reset de senha: dependem do projeto Supabase (B-REAL).
- Função de exclusão de conta: depende do ADR SEG-1 fechado e é do B13.
- Handlers de dados: B05 em diante.

## Capabilities

- `autenticacao-jwt`: validação estrita do token e sujeito confiável.
- `segredo-local`: cofre cifrado com DACL restrita.
- `defesas-de-borda`: rate limit, cabeçalhos, payload e idempotência.

## Riscos

- Middleware de auth é o ponto onde "falta de configuração" pode virar porta aberta: sem verificador, nega tudo.
- Validação de `aal2` por claim é fácil de afrouxar sem ninguém notar: coberto por teste que exige 401 em `aal1`.
- DPAPI só existe no Windows: outro SO falha explicitamente, não grava nada em claro.
- A nota do Cyber: `hubctl migrate` abria `database/sql` sem verificar TLS. Corrigido aqui, com teste que recusa `sslmode=disable`.
