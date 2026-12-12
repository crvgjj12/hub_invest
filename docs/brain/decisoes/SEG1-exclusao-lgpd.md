# SEG-1 — Exclusão LGPD por função `SECURITY DEFINER` isolada

**Status:** decidida (CTO) · aprovada por Cibersegurança com 1 correção de RLS e 2 condições (incorporadas abaixo) · **Vale antes de:** B02/B13

## Decisão

Opção **(b)**: a exclusão real da conta (`DELETE /api/v1/privacy/account`) roda por **uma única função** `app.privacy_delete_my_account()`, `SECURITY DEFINER`, cujo dono é um papel dedicado sem login. O `hub_app` só pode **executar** essa função; continua sem `DELETE` em qualquer tabela.

Opção (a) rejeitada: a API precisaria ter, em tempo de execução, a credencial do `hub_migrator` (ou do dono), que tem DDL. Isso contraria o P8 (credencial de migração nunca guardada) e, na fase Android, deixaria uma credencial de DDL no servidor hospedado.

## Desenho

- Papel `hub_privacy_owner`: `NOLOGIN`, sem DDL, com `DELETE` (e o `SELECT` necessário) **só** nas tabelas do schema `app`. É o dono da função; criado pela migração.
- **RLS (correção obrigatória de Cibersegurança):** a migração 00008 usa `FORCE ROW LEVEL SECURITY` e as políticas atuais são `TO hub_app`. Sem política própria, o `DELETE` da função apagaria **zero linhas sem erro** (204 falso, falha grave de LGPD). Cada tabela de `app` ganha políticas explícitas para o dono da função:
  - `CREATE POLICY privacy_owner_select ON app.<tabela> FOR SELECT TO hub_privacy_owner USING (user_id = app.current_user_id());`
  - `CREATE POLICY privacy_owner_delete ON app.<tabela> FOR DELETE TO hub_privacy_owner USING (user_id = app.current_user_id());`
  - Nenhuma política de `INSERT`/`UPDATE` para `hub_privacy_owner`.
- Função **sem parâmetros**: o alvo é `app.current_user_id()` (lê `app.user_id`), definido pelo Go via `SET LOCAL` **na mesma transação** em que a função é chamada, a partir do JWT validado. Nenhum `user_id` vem de fora da sessão; se a configuração estiver ausente ou vazia, a função falha com `user_id ausente`.
- Defesa extra: depois dos `DELETE`, a função confere que não sobrou nenhuma linha do usuário em nenhuma tabela; se sobrar, faz `RAISE EXCEPTION` (rollback) em vez de retornar sucesso.
- `SET search_path = pg_catalog, app` na definição; nomes qualificados com schema no corpo.
- `REVOKE ALL ON FUNCTION ... FROM PUBLIC`; `GRANT EXECUTE ... TO hub_app` e a mais ninguém (`anon` e `authenticated` sem acesso).
- Apaga filhas → pais numa só transação (ordem fixa, respeitando as FKs compostas do P7); retorna só as contagens por tabela.
- Precondições na API, antes de chamar: sessão `aal2` recente (MFA feito há ≤ 5 min) e confirmação explícita no corpo (ex.: digitar "EXCLUIR").
- Log: só o evento, horário e as contagens; sem e-mail, `user_id` em claro ou dados financeiros.

## Sessões depois da exclusão (condição 1 de Cibersegurança)

- O front limpa na hora a sessão local (token em memória, cache do TanStack Query, formulários) e volta para a tela de login.
- **Fase 1:** a tela de sucesso orienta o logout global e a remoção do usuário pelo painel do Supabase.
- **Fase hospedada:** a API faz o signOut global e remove o usuário pela Admin API (`service_role` só no gerenciador de segredos do host).

## Fora do escopo da função

- **Usuário do Supabase Auth (`auth.users`):** a função do banco não o apaga, mas a API agora faz a remoção pela Admin API quando `SUPABASE_SERVICE_ROLE_KEY` está no gerenciador de segredos do servidor (D39, opção A). Dados primeiro (transação fechada), login depois; falha no login devolve `502 login_nao_removido` e a retentativa é segura (as duas etapas são idempotentes). Sem a chave (modo local), a remoção continua manual pelo painel. Limite conhecido: o token antigo continua válido até expirar; não há lista de bloqueio nesta fase.
- **Backups do provedor:** Se o plano contratado tiver backups, eles retêm os dados conforme a política do plano (confirme no painel); no plano gratuito o Supabase não guarda backup acessível — resta o que você mesmo exportou. Documentar isso na tela e no README como limite da exclusão.

## Testes de aceite

- **DELETE real com 2 usuários:** com FORCE RLS ativo, a função apaga todas as linhas do usuário da sessão (contagem antes > 0 e depois = 0 em cada tabela) e não toca em nenhuma linha do outro usuário.
- **Políticas do `hub_privacy_owner`:** existem políticas de `SELECT` e `DELETE` para ele em todas as tabelas de `app` (o teste lê `pg_policies` e falha se faltar alguma tabela); sem uma delas, o teste de DELETE real falha.
- **SET LOCAL na mesma transação (condição 2):** `BEGIN; SET LOCAL app.user_id = ...; SELECT app.privacy_delete_my_account(); COMMIT;` funciona; chamar a função fora dessa transação (sem `app.user_id`) falha com `user_id ausente`.
- **Sessões revogadas:** depois da exclusão, o front não tem token nem cache, e uma chamada à API com o token antigo não devolve dados (e2e).
- `hub_app` recebe `permission denied` em `DELETE` direto em qualquer tabela de `app`.
- `anon`/`authenticated` → `permission denied` no `EXECUTE`.
- `search_path` malicioso na sessão não muda o comportamento.
- Rodar duas vezes é idempotente (contagens zero).
