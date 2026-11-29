# Tarefas: B01-local — Banco de dados local

## Conexão

- [x] 1.1 `pgxpool` com `sslmode=verify-full` obrigatório.
- [x] 1.2 CA obrigatória; recusa CA ausente, errada ou malformada.
- [x] 1.3 `InsecureSkipVerify` desligado explicitamente.
- [x] 1.4 `WithUser`: transação com `set_config('app.user_id', $1, true)`.
- [x] 1.5 Sanitização de erro: sem usuário, senha, host, porta ou banco.
- [x] 1.6 `RedactDSN` para diagnóstico.

## Migrations

- [x] 2.1 `00001_base`: schema `app`, extensão `pgcrypto`, papéis.
- [x] 2.2 `00002`: `accounts`, `categories`, `cards` com FK composta.
- [x] 2.3 `00003_transactions`: conta **ou** cartão, transferência, estorno, limites de dinheiro.
- [x] 2.4 `00004_rls`: RLS + FORCE + políticas + grants mínimos.
- [x] 2.5 `goose` embutido no binário (`embed`).
- [x] 2.6 Repetir a migration não altera o esquema.

## Papéis e RLS

- [x] 3.1 `hub_app`: só `SELECT`/`INSERT`/`UPDATE`, sem DDL, sem `DELETE`, sem `SUPERUSER`/`BYPASSRLS`.
- [x] 3.2 `hub_migrator`: DDL, criado sem senha.
- [x] 3.3 `anon` e `authenticated` sem `USAGE` no schema `app`.
- [x] 3.4 Política de select/insert/update por `app.user_id`.
- [x] 3.5 FK composta `(id, user_id)` em `accounts`, `categories`, `cards`, `transactions`.

## sqlc

- [x] 4.1 `sqlc.yaml` com `pgx/v5` e overrides de tipo.
- [x] 4.2 Consultas de contas parametrizadas.
- [x] 4.3 Código gerado compila e roda sob RLS.

## hubctl

- [x] 5.1 `hubctl migrate` com `--dsn-env`.
- [x] 5.2 `hubctl status` lista pendentes.
- [x] 5.3 `hubctl check` valida conexão e esquema.
- [x] 5.4 Credencial nunca por argumento de linha de comando.
- [x] 5.5 Sem terminal e sem env: falha em vez de travar.

## Testes (Postgres real em Docker)

- [x] 6.1 Migrations sobem em banco vazio e repetir não muda nada.
- [x] 6.2 Tabelas ficam no schema `app`.
- [x] 6.3 RLS ligado e forçado em toda tabela.
- [x] 6.4 `anon`/`authenticated` sem acesso ao schema.
- [x] 6.5 `hub_app` sem DDL, sem `DELETE`, sem `SUPERUSER`/`BYPASSRLS`.
- [x] 6.6 A não lê conta de B; A não altera conta de B.
- [x] 6.7 Sem `app.user_id`, zero linhas.
- [x] 6.8 `user_id` não vaza para a próxima requisição (pool de 1 conexão).
- [x] 6.9 A não referencia conta de B (FK composta).
- [x] 6.10 Conta **ou** cartão, nunca os dois.
- [x] 6.11 Transferência exige contas diferentes.
- [x] 6.12 Dinheiro acima de 2^53-1 recusado.
- [x] 6.13 TLS: CA certa aceita; sem CA, CA errada, CA malformada e `sslmode=disable` recusados.
- [x] 6.14 Erro de conexão não vaza connection string.
- [x] 6.15 Nenhuma senha no repositório; papéis criados sem senha.
- [x] 6.16 `hubctl migrate` aplica; segunda execução informa "tudo aplicado".
- [x] 6.17 `sqlc` respeita o RLS e recusa gravar para outro usuário.

## Verificação

- [x] 7.1 `gofmt` e `go vet` limpos.
- [x] 7.2 `go test ./...` passa com Docker.
- [x] 7.3 `task lint`, `task test`, `task build` passam.
- [x] 7.4 `task check-gen` limpo.
- [x] 7.5 `openspec validate --all` passa.
- [x] 7.6 Grafo atualizado (local, sem versionar).
