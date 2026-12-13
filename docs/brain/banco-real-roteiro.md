# Banco real — roteiro de migração

**Só executar com ordem do CEO.** Nenhum passo aqui autoriza tocar o Supabase real por conta própria.

Variáveis usadas (nunca os valores): `HUB_MIGRATOR_DSN`, `HUB_APP_DSN`, `HUB_DB_CA_FILE`, `SUPABASE_URL`, `SUPABASE_ANON_KEY`, `SUPABASE_TESTE_EMAIL`, `SUPABASE_TESTE_SENHA`.

## 1. Backup antes de tudo

1. No painel do Supabase, confirme que o backup automático do plano está disponível.
2. Faça um `pg_dump` manual com o `HUB_MIGRATOR_DSN` e guarde fora do repositório.
3. Restaure esse dump em um banco local e confira que as tabelas do schema `app` aparecem. Sem restauração testada, parar.

## 2. Migrations com TLS verificado

1. `HUB_MIGRATOR_DSN` e `HUB_DB_CA_FILE` definidos no ambiente do servidor, com `sslmode=verify-full`.
2. `task migrate-status` — lista as migrations pendentes. Se não listar nada, parar e conferir a conexão.
3. `task migrate` — aplica em ordem.
4. `task migrate-status` de novo: nenhuma pendente.
5. `task db-check` com o `HUB_APP_DSN` (papel `hub_app`), também com `verify-full`.

## 3. Testes de exposição

1. `SUPABASE_URL`, `SUPABASE_ANON_KEY`, `SUPABASE_TESTE_EMAIL` e `SUPABASE_TESTE_SENHA` no ambiente de teste.
2. `HUB_EXIGIR_SUPABASE=1 go test ./internal/secure/ -run "PostgREST|AuthExige|LoginSem" -v` — 4 PASS.
3. `GET /rest/v1/` não pode listar o schema `app`; login sem e-mail confirmado devolve 401.

## 4. Dois usuários de teste

1. Crie dois usuários descartáveis no painel (um confirmado, outro não).
2. Com os dois, repita a conferência de RLS: cada um enxerga só as próprias linhas.
3. Apague os dois usuários ao terminar.

## 5. Critério para abortar

- Backup indisponível ou restauração falhou.
- `migrate-status` vazio ou erro de TLS diferente de `verify-full`.
- Qualquer teste de exposição falhando, ou o schema `app` listado pelo PostgREST.
- RLS devolvendo linha de outro usuário.

Em qualquer um desses casos: parar, não repetir a migration e registrar o que falhou.
