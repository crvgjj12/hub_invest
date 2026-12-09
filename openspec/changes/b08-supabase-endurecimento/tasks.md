# Tarefas: B08 — Endurecimento do Supabase

**Regra:** nenhum código começa antes do merge do `b07-recorrencias` na `main`. Esta change só tem spec até lá.

## 1. Vazamento de credencial (liberado; roda contra Postgres local)

- [x] 1.1 Sentinela `SENTINELA-b08-<uuid>` como senha da connection string de teste.
- [x] 1.2 Forçar erro de conexão: host inexistente.
- [x] 1.3 Forçar erro de conexão: senha errada.
- [x] 1.4 Forçar erro de banco inexistente.
- [x] 1.5 Forçar `sslmode` inválido.
- [ ] 1.6 Forçar panic recuperado no middleware.
- [ ] 1.7 Forçar falha de escrita no log.
- [x] 1.8 Verificar que a sentinela não aparece em `slog` nem em `WithRequestLog`.
- [ ] 1.9 Verificar que a sentinela não aparece no corpo nem nos cabeçalhos de respostas HTTP de erro.
- [ ] 1.10 Verificar que a sentinela não aparece no corpo de `/healthz`.
- [ ] 1.11 Verificar que a sentinela não aparece no stdout nem no stderr de `hubctl config show` e `hubctl migrate`.
- [ ] 1.12 Verificar que nenhum arquivo de configuração gerado contém a sentinela nem `password=`.
- [x] 1.13 Verificar fragmentos (host, usuário, forma URL-encoded) além da sentinela inteira.
- [ ] 1.14 Teste falha se qualquer canal contiver a sentinela. Não há modo "apenas aviso".

## 2. PostgREST não expõe `app` (bloqueado: projeto Supabase, S0 v3)

- [ ] 2.1 Teste que consulta `GET /rest/v1/` com a anon key e falha se `app` aparecer na lista de schemas.

## 3. Supabase Auth (bloqueado: projeto Supabase; exige Agente 2FA)

- [ ] 3.1 Confirmação de e-mail obrigatória.
- [ ] 3.2 Rate limit de cadastro e de login.
- [ ] 3.3 Teste: login sem e-mail confirmado devolve 401.

## 4. Fechamento

- [ ] 4.1 `task lint`, `task test`, `task build`, `task check-gen` limpos.
- [ ] 4.2 `openspec validate b08-supabase-endurecimento`.
- [ ] 4.3 Revisão de Agente 2FA e Firewall Jr. (itens 3.x e 1.x).
- [ ] 4.4 Revisão final da Dona Minúcia e registro em `docs/brain/seguranca.md`.
