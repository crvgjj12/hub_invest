# hub_invest

Aplicativo de finanças pessoais para uso no computador: API em Go, interface em React embutida no mesmo binário e dados em Postgres no Supabase.

> **Fase 1 (MVP) operacional.** Módulos B01 a B06 integrados (banco local/Supabase, auth, domínio e transações). Veja o [status de estado](docs/STATE.md).

## Arquitetura

```mermaid
flowchart LR
  W[Interface React] -->|HTTP em 127.0.0.1| G[API Go]
  W -. login e MFA .-> A[Supabase Auth]
  G -->|pgx| P[(Supabase Postgres)]
```

- A API Go é o único caminho até os dados; o navegador não recebe credencial do banco.
- O navegador recebe apenas a URL do Supabase e a chave pública `anon`. A chave `service_role` não entra no app.
- O servidor só aceita escutar em `127.0.0.1`/`localhost`.
- As regras financeiras ficam em `internal/domain`, sem acesso a banco ou rede.
- O diagrama mostra a arquitetura ativa: a API Go conecta-se ao banco via camada `internal/store` e módulos B01 a B06.

## Stack

| Parte | Tecnologia |
|---|---|
| Backend | Go (`net/http`), pgx, sqlc, goose |
| Contrato | OpenAPI 3.1, oapi-codegen, openapi-typescript |
| Frontend | React, TypeScript, Vite, Tailwind CSS, React Router, TanStack Query, supabase-js |
| Banco e login | Postgres e Supabase Auth |
| Testes | `go test`, testcontainers-go, Vitest |

## Pré-requisitos

| Ferramenta | Versão |
|---|---|
| Go | 1.27.4 (declarada no `go.mod`) |
| Node | 22 ou superior |
| pnpm | 12.16.1 |
| [Task](https://taskfile.dev) | testado com 3.54.0 |
| Docker | para os testes de integração do banco |
| oapi-codegen | 2.8.2 |
| sqlc | 1.31.1 |

`oapi-codegen` e `sqlc` são usados por `task gen`, e portanto também por `task lint`, `task build` e `task check-gen`:

```sh
go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.8.2
go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1
pnpm install --dir web
```

## Configuração

O arquivo [`.env.example`](.env.example) lista as variáveis. **O app não carrega `.env` sozinho:** defina as variáveis no ambiente do terminal.

| Variável | Uso hoje |
|---|---|
| `SUPABASE_URL` | URL do projeto, entregue por `GET /api/config/public` |
| `SUPABASE_ANON_KEY` | chave pública `anon` |
| `HUB_PORT` | porta do servidor (padrão 3333) |
| `HUB_DB_CA_FILE` | consta no exemplo, mas ainda não é lida pelo código |

Sem `SUPABASE_URL` e `SUPABASE_ANON_KEY`, a rota de configuração responde 503 e a tela de login avisa que a autenticação está indisponível.

```powershell
$env:SUPABASE_URL = "<url do projeto>"
$env:SUPABASE_ANON_KEY = "<chave anon>"
```

**Nunca** grave senha ou connection string no repositório, no `.env.example` ou em argumento de linha de comando.

## Como rodar

Desenvolvimento, em dois terminais:

```sh
task dev               # API em 127.0.0.1:3333
pnpm --dir web dev     # interface; o Vite encaminha /api para a porta 3333
```

Abra o endereço que o Vite mostrar. Se mudar `HUB_PORT`, o encaminhamento em `web/vite.config.ts` continua apontando para 3333.

Binário com a interface embutida:

```sh
task build             # gera bin/hub_invest.exe no Windows (bin/hub_invest no Linux e macOS)
```

O binário não abre o navegador sozinho; acesse `http://127.0.0.1:3333`.

## Banco de dados (`hubctl`)

| Comando | O que faz |
|---|---|
| `hubctl migrate` | aplica as migrations pendentes |
| `hubctl status` | lista as migrations pendentes |
| `hubctl check` | testa a conexão e conta as tabelas do schema `app` |

A connection string é lida de uma variável de ambiente indicada por `--dsn-env`. Em terminal interativo, sem a opção, ela é digitada sem aparecer na tela.

```powershell
# Defina HUB_MIGRATOR_DSN e HUB_APP_DSN no ambiente, sem salvar em arquivo do repositório.
# Use sempre sslmode=verify-full (e sslrootcert=<arquivo da CA>) na connection string.
go run ./cmd/hubctl status  --dsn-env HUB_MIGRATOR_DSN
go run ./cmd/hubctl migrate --dsn-env HUB_MIGRATOR_DSN
go run ./cmd/hubctl check   --dsn-env HUB_APP_DSN --ca-file <arquivo da CA em PEM>
```

Pontos de atenção:

- `check`, `migrate` e `status` **recusam** conexão sem `sslmode=verify-full` e exigem `--ca-file` (ou `HUB_DB_CA_FILE`).
- As migrations criam o papel `hub_app` sem login e sem senha, e `hub_migrator` sem senha. Habilitar o acesso desses papéis é um passo manual, feito fora do repositório, ainda não automatizado. A primeira migração precisa de um usuário com permissão para criar papéis.
- Os atalhos `task migrate` e `task migrate-status` não passam `--dsn-env` (pedem a connection string no terminal). `task db-check` não passa `--ca-file` e por isso falha hoje; use o comando completo acima.
- A conexão com um projeto Supabase real ainda não foi validada.

Detalhes em [docs/brain/banco-de-dados.md](docs/brain/banco-de-dados.md).

## Comandos

| Comando | O que faz |
|---|---|
| `task gen` | gera o código Go e os tipos TypeScript do OpenAPI e o código do sqlc |
| `task check-gen` | falha se o código gerado estiver desatualizado |
| `task lint` | roda `task gen`, `go vet` e o lint da interface |
| `task test` | `go test ./...` e Vitest |
| `task build` | roda `task gen`, compila a interface e o binário |
| `task dev` | sobe a API |
| `task tidy` | `go mod tidy` |

Os testes de integração do banco usam Postgres em Docker. **Sem Docker eles são pulados** (`skip`) e o resultado pode parecer aprovado sem que o isolamento tenha sido testado.

## Estrutura de pastas

```text
api/                 contrato OpenAPI (fonte da verdade) e configuração do gerador
cmd/hub_invest/      servidor local
cmd/hubctl/          manutenção do banco
internal/domain/     regras financeiras puras
internal/httpapi/    rotas e verificações HTTP
internal/store/      conexão, migrations, consultas e código do sqlc
internal/webui/      interface embutida no binário
web/                 interface React
testdata/            casos de teste fictícios
docs/brain/          documentação do projeto (Vault do Obsidian)
openspec/            propostas e especificações
```

## Segurança

| Proteção | Situação |
|---|---|
| RLS ligado e **forçado** nas tabelas do schema `app`; `anon`/`authenticated` sem acesso | nas migrations, testado em Postgres local |
| Chaves estrangeiras compostas com `user_id` | nas migrations, testado em Postgres local |
| TLS `verify-full` na conexão do app com o banco | no código de conexão; falta validar no Supabase |
| MFA TOTP obrigatório (`aal2`) | exigido pela interface; **a API ainda não valida** (B02) |
| Sessão só em memória (`persistSession: false`) | na interface; fechar ou recarregar exige novo login |
| Auto-lock por inatividade | 15 minutos por padrão, ajustável entre 5 e 60 |
| Recusa de `Host`/`Origin` que não sejam locais | na API |
| Validação do token na API | **em andamento** (B02) |

Os logs não devem conter valores financeiros, dados pessoais, senhas, tokens ou connection strings. Regras completas em [docs/brain/seguranca.md](docs/brain/seguranca.md).

### Ao ativar o TOTP: salve a recuperação

> **Importante: salve os códigos de recuperação no momento em que ativar o TOTP**, em um local seguro e separado do celular. Sem o autenticador e sem uma forma de recuperação, você pode perder o acesso.

O app **não gera nem exibe** códigos de recuperação, e as páginas de MFA do Supabase [sobre TOTP](https://supabase.com/docs/guides/auth/auth-mfa/totp) não descrevem esses códigos para usuários de aplicativos. Se nenhum código for fornecido, guarde em um gerenciador de senhas a **chave manual (TOTP)** mostrada na tela de ativação: com ela é possível configurar o autenticador de novo. Trate essa chave como uma senha.

Redefinir a senha por e-mail não substitui o segundo fator.

## Privacidade e limites da exclusão (LGPD)

Exportação e exclusão da conta estão no contrato da API e implementadas no servidor. O desenho da exclusão está em [SEG-1](docs/brain/decisoes/SEG1-exclusao-lgpd.md), com estes limites:

**O que a exportação entrega:** contas, categorias, transações, cartões e faturas, recorrências, orçamentos e sazonais, metas e contribuições, parcelamentos, tags e divisões, centros de custo, regras de categoria e lotes/perfis de importação. Os anexos saem como metadados (tipo, tamanho, hash e link de download), não como o arquivo em si.

- A exclusão apaga os dados do usuário no schema `app`.
- **O login (`auth.users`) é removido pelo servidor** quando a chave `service_role` está configurada no servidor (decisão D39, opção A): primeiro os dados do schema `app`, depois o login, pela Admin API do Supabase. A chave nunca fica no cliente nem em commit. Sem a chave (modo local), remova o usuário **manualmente pelo painel do Supabase**, depois de encerrar todas as sessões. O token antigo continua válido até expirar.
- **Backups do provedor:** Se o plano contratado tiver backups, eles retêm os dados conforme a política do plano (confirme no painel); no plano gratuito o Supabase não guarda backup acessível — resta o que você mesmo exportou.
- Arquivos que você mesmo tenha exportado ou copiado não são alcançados pela exclusão.

Os dados ficam em um serviço de terceiro e são legíveis por quem administra o projeto no Supabase. Não há modo offline.

## Status das fases

| Item | Situação |
|---|---|
| F01: base da interface | na `main` |
| F02: login, MFA, sessão e bloqueio | na `main` |
| B03: domínio financeiro | na `main` |
| B04a: contrato da API | na `main` |
| B01-local: banco local com RLS e TLS | na `main` |
| B04b: schema da Fase 1 | na `main` |
| B02-local: autenticação na API | em andamento |
| Validação em um projeto Supabase real | pendente |

## Documentação

- [Índice do Vault](docs/brain/00-indice.md)
- [Visão geral](docs/brain/01-visao-geral.md) e [arquitetura](docs/brain/02-arquitetura-v3.md)
- [Contrato da API](docs/brain/contrato-api.md) e [`api/openapi.yaml`](api/openapi.yaml)
- [Decisões](docs/brain/decisoes/_indice.md)
- [Como rodar](docs/brain/como-rodar.md)
- [Mudanças e especificações (OpenSpec)](openspec/changes/)
