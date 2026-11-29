# Segurança — regras e portões

## Invariantes

1. Dados financeiros **nunca** em disco local; só no Postgres do Supabase.
2. Só a API Go fala com o banco. Clientes não recebem credencial nem `service_role`.
3. Toda entrada validada no Go (Zod no front é só UX). SQL só por `sqlc`/parâmetros.
4. Logs sem valor financeiro, descrição, nome, e-mail, senha, token, connection string, cookie ou corpo de request/response.
5. `Planejamento_Financeiro.html`, export JSON, banco e `.env*` fora do Git, do grafo, do índice e de qualquer ferramenta de IA.
6. RLS ligado **e forçado** em todas as tabelas do schema `app`; `anon`/`authenticated` sem acesso ao schema.

## S0 v3 — condições para B01/B02

Aprovado o desenho; estas condições precisam ser **provadas** em teste:

1. `ALTER TABLE ... FORCE ROW LEVEL SECURITY` + teste com outro `user_id` retornando **0 linhas**.
2. Supabase Auth com confirmação de e-mail **e** rate limit.
3. Checagem de que o PostgREST **não expõe** o schema `app`.
4. Teste de que a connection string vinda do DPAPI **nunca** aparece em log, erro ou config.

## Propostas pendentes de decisão (P1–P8)

Ver [[decisoes/_indice]]. P1, P2, P3, P5, P6, P7 são pré-requisitos de B02; P4 (MFA obrigatório) e P8 dependem do CTO/Cyber.

## Dados pessoais no computador

- `%LOCALAPPDATA%\hub_invest\`: DACL só do usuário atual, herança desligada, só config e segredo cifrado.
- Sem sincronização com nuvem de arquivos (OneDrive, Drive) para esse diretório.
