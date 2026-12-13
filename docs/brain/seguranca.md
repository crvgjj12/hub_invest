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

## b08-supa E: checklist do painel Supabase (3.1 e 3.2, para o CEO aplicar)

O agente não altera o painel. Depois de aplicar, rode o teste da última linha.

- [x] 3.1 Authentication > Sign In / Providers > Email: **Confirm email** ligado. (prova: #881, hash 48e26bf, `internal/secure/supabase_exposicao_test.go`)
- [x] 3.1 Authentication > Users > Add user: criar um usuário de teste **sem** marcar "Auto Confirm User" (ele serve para o teste 3.3); salvar e-mail e senha no cofre como `SUPABASE_TESTE_EMAIL` e `SUPABASE_TESTE_SENHA`.
- [ ] 3.2 Authentication > Rate Limits (manual, CEO): limites de cadastro/login (sign-ups and sign-ins, token verifications, e-mails enviados) **abaixo** do padrão do plano free ou no padrão, nunca aumentados.
- [ ] 3.2 Authentication > Attack Protection: CAPTCHA no cadastro, se o front já suportar (opcional, sem custo).
- [x] 2.1 API Settings > Exposed schemas: só `public` e `graphql_public`; `app` **fora** da lista. (prova: #881, hash 48e26bf)
- Teste: `SUPABASE_URL`, `SUPABASE_ANON_KEY` (+ as 2 do usuário de teste) no ambiente e `HUB_EXIGIR_SUPABASE=1 go test ./internal/secure/ -run "PostgREST|AuthExige|LoginSem" -v` (`internal/secure/supabase_exposicao_test.go`).
