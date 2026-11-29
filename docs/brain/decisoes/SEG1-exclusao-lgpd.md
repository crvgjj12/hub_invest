# SEG-1 — Exclusão LGPD por função `SECURITY DEFINER` isolada

**Status:** decidida (CTO) · **Revisa:** Cibersegurança · **Vale antes de:** B02/B13

## Decisão

Opção **(b)**: a exclusão real da conta (`DELETE /api/v1/privacy/account`) roda por **uma única função** `app.privacy_delete_my_account()`, `SECURITY DEFINER`, cujo dono é um papel dedicado sem login. O `hub_app` só pode **executar** essa função; continua sem `DELETE` em qualquer tabela.

Opção (a) rejeitada: a API precisaria ter, em tempo de execução, a credencial do `hub_migrator` (ou do dono), que tem DDL. Isso contraria o P8 (credencial de migração nunca guardada) e, na fase Android, deixaria uma credencial de DDL no servidor hospedado.

## Desenho

- Papel `hub_privacy_owner`: `NOLOGIN`, sem DDL, com `DELETE` (e o `SELECT` necessário) **só** nas tabelas do schema `app`. É o dono da função; criado pela migração.
- Função **sem parâmetros**: o alvo é `current_setting('app.user_id', false)::uuid`, já definido pelo Go via `SET LOCAL` a partir do JWT validado. Nenhum `user_id` vem de fora da sessão; se a configuração estiver ausente ou vazia, a função falha.
- `SET search_path = pg_catalog, app` na definição; nomes qualificados com schema no corpo.
- `REVOKE ALL ON FUNCTION ... FROM PUBLIC`; `GRANT EXECUTE ... TO hub_app` e a mais ninguém (`anon` e `authenticated` sem acesso).
- Apaga filhas → pais numa só transação (ordem fixa, respeitando as FKs compostas do P7); retorna só as contagens por tabela.
- Precondições na API, antes de chamar: sessão `aal2` recente (MFA feito há ≤ 5 min) e confirmação explícita no corpo (ex.: digitar "EXCLUIR").
- Log: só o evento, horário e as contagens; sem e-mail, `user_id` em claro ou dados financeiros.

## Fora do escopo da função

- **Usuário do Supabase Auth (`auth.users`):** a função não o apaga. Isso exigiria a chave `service_role`, que nunca fica no PC. Na Fase 1, a tela orienta a remover o usuário pelo painel do Supabase. Na fase com API hospedada, a API chama a Admin API com a `service_role` guardada no gerenciador de segredos do host.
- **Backups do provedor:** cópias automáticas do Supabase retêm os dados até expirar (plano grátis: ~7 dias). Documentar isso na tela e no README como limite da exclusão.

## Testes de aceite

- `hub_app` recebe `permission denied` em `DELETE` direto em qualquer tabela de `app`.
- A função apaga todas as linhas do usuário da sessão e nenhuma linha de outro usuário (fixture com 2 usuários).
- Sem `app.user_id` → erro; `anon`/`authenticated` → `permission denied` no `EXECUTE`.
- `search_path` malicioso na sessão não muda o comportamento.
- Rodar duas vezes é idempotente (contagens zero).
