# Proposta: B01-local — Banco de dados local

## Por que

Toda regra de dados depende de três coisas que ainda não existem: conexão segura, migrations versionadas e isolamento por usuário. Sem elas, as tarefas de API não têm onde gravar e a revisão de Cibersegurança não tem o que conferir. Este item entrega o banco contra **Postgres local de teste**, sem depender de Supabase nem do S0 v3.

## O que muda

- `pgxpool` com TLS `verify-full` obrigatório e CA embutida; nenhuma conexão sem verificação de certificado.
- Migrations com `goose`, embutidas no binário, repetíveis.
- `hubctl migrate` e `hubctl status`, com a credencial do migrator pedida na hora e nunca guardada (P8).
- Schema `app`; papéis `hub_app` (só DML) e `hub_migrator` (DDL), criados sem senha no repositório.
- `REVOKE ALL` de `anon`, `authenticated` e `PUBLIC`: o PostgREST não alcança o schema.
- RLS ligado e **forçado** em toda tabela, com política por `app.user_id`.
- FKs compostas `(id, user_id)`: impossível referenciar dado de outro usuário.
- `sqlc` gerado das migrations, com consultas parametrizadas.
- Erros de conexão sanitizados: usuário, senha, host e nome do banco não vazam.
- Testes de integração com Postgres real em Docker, com TLS de teste.

## Fora de escopo

- Conexão com o Supabase, pooler real e checagem do PostgREST em produção: isso é B-REAL, bloqueado pelo usuário.
- Autenticação JWT, DPAPI, rate limit: B02.
- Handlers HTTP das rotas: B05 em diante.

## Capabilities

- `isolamento-por-usuario`: RLS forçado, FK composta e negação por padrão.
- `migracoes-seguras`: migrations repetíveis e papéis mínimos.
- `conexao-tls`: `verify-full` obrigatório e erro sem vazar segredo.

## Riscos

- RLS mal configurado dá falsa sensação de segurança: coberto por teste que lê `pg_class` e falha se qualquer tabela estiver sem `FORCE`.
- `set_config` poderia vazar entre requisições numa conexão reutilizada: teste com pool de uma conexão prova que não vaza.
- A FK composta é fácil de esquecer numa tabela nova: o teste de esquema lista as tabelas e as constraints esperadas.
