# Banco de dados

Postgres com isolamento por usuário. A regra central: **quem filtra é o banco, não o Go**. Um filtro esquecido num handler não pode virar acesso indevido.

## Peças

| Peça | Onde |
|---|---|
| Conexão e TLS | `internal/store/db.go` |
| Migrations (goose, embutidas) | `internal/store/migrations/` |
| Código gerado do sqlc | `internal/store/sqldb/` |
| Consultas | `internal/store/queries/` |
| CLI de manutenção | `cmd/hubctl/` |

## As três defesas

1. **Privilégio mínimo.** `hub_app` só faz `SELECT`/`INSERT`/`UPDATE`. Sem `DELETE` (exclusão é soft delete por `UPDATE`), sem DDL, sem `SUPERUSER`, sem `BYPASSRLS`.
2. **RLS forçado.** Toda tabela tem `ROW LEVEL SECURITY` e `FORCE ROW LEVEL SECURITY`. `FORCE` é o que faz a política valer até para o dono da tabela.
3. **FK composta `(id, user_id)`.** A checagem de FK não passa pelo RLS; sem a chave composta, `transactions.account_id` aceitaria conta de outro usuário.

## Como o sujeito entra

```go
store.WithUser(ctx, pool, userID, func(tx pgx.Tx) error {
    // select set_config('app.user_id', $1, true) já rodou nesta transação
    return nil
})
```

`set_config(..., true)` vale só na transação e volta ao anterior no commit — mesmo com o pool reutilizando a conexão. Teste com pool de uma conexão prova que não vaza.

## Schema `app`

| Tabela | Papel |
|---|---|
| `accounts` | contas do usuário |
| `categories` | categorias, com pai na mesma tabela |
| `cards` | cartões, com fechamento e vencimento |
| `transactions` | lançamentos; conta **ou** cartão, nunca os dois |

Constraints que valem no banco, não só no Go:

- conta **ou** cartão (`transactions_conta_ou_cartao`)
- transferência com contas diferentes
- estorno não é de si mesmo
- dinheiro entre `-9007199254740991` e `9007199254740991`
- `competencia` no formato `YYYY-MM`
- categoria não é pai de si mesma

## Papéis

| Papel | Acesso |
|---|---|
| `hub_app` | DML nas tabelas de `app` |
| `hub_migrator` | DDL; criado **sem senha** no repositório (P8) |
| `anon`, `authenticated` | **nada**: sem `USAGE` no schema `app` |

`anon` e `authenticated` sem acesso é o que impede o PostgREST de expor as tabelas mesmo com a chave `anon` vazada.

## TLS

`sslmode=verify-full` é obrigatório. A CA vem da configuração; sem CA, CA errada ou CA malformada, a conexão é recusada antes de qualquer consulta. `InsecureSkipVerify` fica desligado explicitamente.

## Migrar

```bash
# A credencial NÃO vai por argumento de linha de comando: use variável de
# ambiente ou digite quando pedido (sem eco).
export HUB_MIGRATOR_DSN='postgres://...?sslmode=verify-full'

# A CA é obrigatória em TODA operação que fala com o banco, inclusive
# migrate e status. Sem ela, o comando falha citando a CA.
export HUB_DB_CA_FILE=/caminho/para/ca.pem

task migrate           # aplica pendentes
task migrate-status    # lista pendentes
task db-check          # confere conexão e esquema (credencial do app)
```

O Taskfile repassa `HUB_DB_CA_FILE` como `--ca-file`; chamando o binário
direto, o caminho é o mesmo: `hubctl migrate --ca-file ca.pem`.

Repetir `task migrate` não muda nada: o goose registra a versão aplicada.

**TLS também na migração.** `hubctl migrate` e `status` passam pelo mesmo
`parseConfig` da API: a DSN é reescrita para `sslmode=verify-full`, a CA vai
para um arquivo temporário restrito e a sessão é conferida em `pg_stat_ssl`
antes de aplicar qualquer migration. Uma DSN com `sslmode=disable` é recusada,
mesmo com CA informada — antes, `sql.Open` aceitava a DSN crua e aplicava
migration sem TLS.

## Quando uma migration muda

1. Crie o arquivo em `internal/store/migrations/`.
2. Rode `task gen` para o `sqlc` regenerar.
3. Rode `task test` — os testes de esquema conferem RLS, FORCE e constraints.

## Testes

Integração usa Postgres em Docker (`testcontainers-go`), com TLS de teste
gerado no start do container. Sem Docker, esses testes são marcados como
`skip` — e o revisor precisa saber que não rodaram.

Testes que provam o isolamento:

- `TestUserANaoLeDadoDeUserB` — A não vê conta de B
- `TestUserANaoAlteraDadoDeB` — A não altera conta de B
- `TestSemUserIdNenhumaLinha` — sem sujeito, zero linhas
- `TestUserIdVoltaAoAnteriorProximaRequisicao` — não vaza entre requisições
- `TestUserANaoReferenciaContaDeB` — FK composta barra referência cruzada
- `TestRLLigadoEForcadoEmTodasAsTabelas` — nenhuma tabela fica fora

## O que este item NÃO cobre

Conexão com o Supabase, pooler real e checagem do PostgREST em produção.
Isso é B-REAL, e depende do usuário criar o projeto.
