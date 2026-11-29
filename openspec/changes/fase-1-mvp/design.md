# Design: Fase 1 (MVP) do hub_invest — v3

## Contexto

Substituir o HTML de controle financeiro por um app de um usuário. O CTO escolheu Postgres gerenciado (Supabase) para permitir o app Android na Fase 2 sem reescrever regra de negócio.

## Decisões

- **Dois processos, um binário.** `cmd/hub_invest` serve API e front embutido em `127.0.0.1`; `cmd/hubctl` faz migrate, config, import e check.
- **Contrato primeiro.** `api/openapi.yaml` (3.1) gera Go (`oapi-codegen`) e TS (`openapi-typescript` + `openapi-fetch`). Código gerado não se edita.
- **Banco.** Supabase Postgres `sa-east-1`, schema `app`, RLS forçado, papéis `hub_app` (DML) e `hub_migrator` (DDL, pedido a cada migração).
- **Acesso.** Toda query roda em transação com `set_config('app.user_id', $1, true)` a partir do `sub` do JWT validado por JWKS.
- **Dinheiro.** `int64` no Go, `bigint` no banco, inteiro no JSON. Nenhum float.
- **Disco local.** Só config e connection string cifradas por DPAPI em `%LOCALAPPDATA%\hub_invest\`, DACL restrita.
- **Privacidade de ferramentas.** `.gitignore` e `.graphifyignore` cobrem HTML antigo, exportações e `.env*`; o Vault registra a mesma regra.

## Pendências que travam o código

- S0 v3 em revisão: P1–P8 precisam de decisão antes de B02.
- Projetos Supabase `dev`/`prod` precisam ser criados pelo usuário antes de B01.
- `oapi-codegen` ≥ 2.8.0 tem suporte inicial a OpenAPI 3.1: se não bastar, avisar o CTO antes de cair para 3.0.3.

## Riscos

- Ler o HTML antigo em ferramenta de IA expõe dados pessoais irreversivelmente: mitigação por exclusão de arquivo, conferida pela Cibersegurança.
- Sem internet o app não abre dados; o plano grátis pausa após ~7 dias sem uso e não tem backup automático.
- Migração exige credencial humana (P8): não roda em CI sem decisão explícita.
