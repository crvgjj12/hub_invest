# Arquitetura v3 (Go + TypeScript + Supabase)

```mermaid
flowchart LR
  W[Web React/TS<br/>no binário] -->|HTTP 127.0.0.1 + JWT| G[API Go]
  W -. login .-> S[Supabase Auth]
  G -->|pgx, TLS verify-full| P[(Supabase Postgres<br/>schema app)]
```

## Peças

| Peça | Responsabilidade | Onde fica |
|---|---|---|
| Web (React + Vite + TS) | UI; só login pelo `supabase-js` e chamadas à API Go | `web/`, embutido no binário |
| API Go | regras de negócio, validação, acesso a dados | `cmd/hub_invest/`, `internal/` |
| `hubctl` | migrate, config, import, check | `cmd/hubctl/` |
| Supabase Auth | login, JWT, MFA | serviço |
| Supabase Postgres | dados no schema `app`, RLS | serviço, `sa-east-1` |
| Contrato | `api/openapi.yaml` gera Go e TS | `api/` |

## Fluxo de uma requisição

1. Web manda JWT do Supabase no cabeçalho.
2. API valida assinatura (JWKS), `iss`, `aud`, `exp` e algoritmo; `sub` = `user_id`.
3. API abre transação e faz `set_config('app.user_id', $1, true)`.
4. RLS filtra por `user_id`; query roda; commit.

## Regra central

Nenhum cliente recebe credencial do banco nem a chave `service_role`. Dados só pela API Go. A connection string fica no PC, cifrada por DPAPI.

## Onde mora cada segredo

| Segredo | Local | Nunca em |
|---|---|---|
| Connection string `hub_app` | arquivo cifrado por DPAPI em `%LOCALAPPDATA%\hub_invest\` | repositório, log, argumento de CLI, variável de ambiente |
| Credencial `hub_migrator` | pedida a cada migração (P8) | disco, repositório |
| Chave `anon` do Supabase | config pública lida em runtime | — (é pública, mas só serve para login) |
| Chave `service_role` | **não usada pelo app** | em lugar nenhum do projeto |
