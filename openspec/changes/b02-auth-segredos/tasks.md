# Tarefas: B02-local — Autenticação, isolamento e segredos locais

## Autenticação

- [x] 1.1 Verificação de JWT por JWKS, com `iss`, `aud`, `exp` obrigatórios.
- [x] 1.2 Só algoritmo assimétrico; `none` e `HS256` recusados.
- [x] 1.3 `aal2` obrigatório (P4).
- [x] 1.4 `sub` é o `user_id`; corpo e URL nunca influenciam.
- [x] 1.5 Cache de JWKS com TTL e recarga em `kid` desconhecido.
- [x] 1.6 Cooldown de recarga: `kid` aleatório não martela o provedor.
- [x] 1.7 Provedor fora do ar não derruba token já conhecido.
- [x] 1.8 Sem verificador, toda rota `/api/v1` responde 401.

## Middleware

- [x] 1.9 `withAuth` com claims no contexto e `UserIDDoContexto`.
- [x] 1.10 Token lido só do cabeçalho; query string ignorada.
- [x] 1.11 Rate limit de falhas por IP, com reset em login válido.
- [x] 1.12 Reautenticação recente para `DELETE /privacy/account`.
- [x] 1.13 Auth antes da idempotência: sem token, 401.
- [x] 1.14 Teste anti-bypass em dois caminhos.

## Borda

- [x] 1.15 Cabeçalhos de segurança, com HSTS só em HTTPS.
- [x] 1.16 CSP restritiva (`self` + Supabase).
- [x] 1.17 Host/Origin estritos; sem CORS aberto.
- [x] 1.18 `Idempotency-Key` ausente ou curta = 400 com o campo.
- [x] 1.19 Limite de payload e decodificação estrita (`DisallowUnknownFields`).
- [x] 1.20 Timeouts de servidor e `MaxHeaderBytes`.
- [x] 1.21 Desligamento limpo com drenagem.

## Segredos locais

- [x] 1.22 DPAPI com entropia do app, escopo do usuário.
- [x] 1.23 Diretório `%LOCALAPPDATA%\hub_invest` com DACL restrita.
- [x] 1.24 Arquivo do cofre com DACL restrita e modo 0600.
- [x] 1.25 Recusa caminho fora do `LOCALAPPDATA`.
- [x] 1.26 `hubctl config` grava sem eco; nunca por argumento.
- [x] 1.27 Fora do Windows falha explicitamente, não grava em claro.

## Correções do Cyber

- [x] 1.28 `hubctl migrate`/`status` passam por `parseConfig` (TLS verify-full).
- [x] 1.29 CA do migrator em arquivo temporário restrito, apagado ao final.
- [x] 1.30 Sessão de migração conferida em `pg_stat_ssl` antes de aplicar.
- [x] 1.31 Taskfile passa `--ca-file` a partir de `HUB_DB_CA_FILE`.
- [x] 1.32 Vault (`banco-de-dados.md`) corrigido com o uso de CA.

## Testes

- [x] 2.1 Token ausente, expirado, sem `exp`, adulterado, sem sujeito, malformado.
- [x] 2.2 `alg: none` e `HS256` recusados.
- [x] 2.3 Emissor e audiência errados recusados.
- [x] 2.4 `aal1` e token sem `aal` recusados.
- [x] 2.5 Troca de chave funciona sem reiniciar.
- [x] 2.6 Cooldown de `kid` desconhecido.
- [x] 2.7 JWKS fora do ar mantém token conhecido válido.
- [x] 2.8 Middleware: 401 sem token em toda rota; 501 com token válido.
- [x] 2.9 Sem verificador, 401 em tudo.
- [x] 2.10 Token na query é ignorado.
- [x] 2.11 Reauth: login antigo 401, recente passa.
- [x] 2.12 `Idempotency-Key` ausente/curta = 400, citando o campo.
- [x] 2.13 Cabeçalhos presentes; HSTS ausente em HTTP.
- [x] 2.14 Origin externa 403, sem CORS aberto.
- [x] 2.15 Rate limit 429 após o limite.
- [x] 2.16 `user_id` vem só do token (corpo e query tentam B).
- [x] 2.17 Anti-bypass: handler interno não é chamado sem token.
- [x] 2.18 Cofre cifrado não contém o segredo em claro.
- [x] 2.19 DACL do diretório: 1 ACE efetiva, do usuário atual, herança desligada.
- [x] 2.20 DACL do arquivo: 1 ACE efetiva, do usuário atual.
- [x] 2.21 `hubctl migrate` sem CA falha citando CA.
- [x] 2.22 `hubctl migrate` com `sslmode=disable` recusa.

## Verificação

- [x] 3.1 `go vet ./...` limpo (incluindo o `unsafe` da DACL).
- [x] 3.2 147 testes passando (auth 15, httpapi 32, secure 8, store 47, domain 43, cmd 2).
- [x] 3.3 `task lint`, `task test`, `task build`.
- [x] 3.4 `task check-gen` limpo.
- [x] 3.5 `openspec validate --all` passa.
- [x] 3.6 `main` trazida para a branch antes da revisão.
