# Proposta: Fase 1 (MVP) do hub_invest

## Por que

O usuário mantém hoje o controle financeiro em um único HTML (`Planejamento_Financeiro.html`) com dados pessoais. A Fase 1 substitui esse arquivo por um app de finanças pessoais de um usuário: API em Go e front em TypeScript rodando em `127.0.0.1`, com os dados no Supabase Postgres (schema `app`, RLS).

## O que muda (v3)

- Repositório Git local com remote no GitHub; branch por tarefa.
- API **Go** (`cmd/hub_invest`) como único caminho para os dados; front React + TypeScript em `web/`, embutido no binário.
- Contrato `api/openapi.yaml` gera cliente Go e TypeScript.
- Banco **Supabase Postgres** (`sa-east-1`), schema `app`, RLS forçado, papéis `hub_app` e `hub_migrator`.
- Login pelo Supabase Auth; JWT em memória; connection string local cifrada por DPAPI.
- Domínio de dinheiro em centavos inteiros; parcelas, faturas, competência mensal.
- Importação única e explícita do HTML antigo, sem que o arquivo seja lido por ferramentas de IA.
- Vault Obsidian em `docs/brain/` como memória compartilhada dos agentes.

## Fora de escopo (Fase 1)

- Multiusuário, multitenant, open finance, importação de OFX/CSV.
- Hospedagem da API, app Android, modo offline, backup automático (o plano grátis do Supabase não tem).
- Recuperação de senha própria do banco (D7 removida): o login é do Supabase Auth.
- Alterar, mover ou versionar `Planejamento_Financeiro.html`.

## Capabilities

- `protecao-de-dados-locais`: dados pessoais fora do Git, do grafo, do índice e do Vault; disco local sem dado financeiro; branch por tarefa.

## Riscos

- Ler o HTML antigo com ferramenta de IA exporia dados pessoais: mitigado por `.gitignore`, `.graphifyignore` e regra no Vault, conferido pela Cibersegurança.
- Os dados passam a ficar num serviço de terceiro, legíveis por quem administra o projeto; sem internet o app não abre dados.
- Plano grátis do Supabase pausa após ~7 dias sem uso e não inclui backup automático.
