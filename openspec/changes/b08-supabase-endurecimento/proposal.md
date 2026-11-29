# Proposta: B08 — Endurecimento do Supabase

## Por que

O `fase-1-mvp` tem tarefas abertas que já foram cobertas por changes concluídas. Três itens não foram cobertos, porque o b01 e o b02 rodaram contra Postgres local e não contra o Supabase. Este change fecha esses três itens.

## O que muda

- **Teste de não-vazamento da connection string (DPAPI).** Usa uma connection string sentinela com senha fictícia rastreável. Força erro de conexão, erro de banco e falha de logging. Prova por teste automatizado que a sentinela nunca aparece em: logs (`slog`), log de requisição (`requestlog`), respostas HTTP de erro, `/healthz`, stdout e stderr do `hubctl`, e arquivos de configuração gerados.
- **Teste do PostgREST (bloqueado).** Lista os schemas expostos por `GET /rest/v1/` com a anon key e falha se `app` aparecer.
- **Supabase Auth (bloqueado).** Confirmação de e-mail obrigatória e rate limit de cadastro e login. Login sem e-mail confirmado devolve 401.

## Fora de escopo

- Arquivar o `fase-1-mvp`: só depois que 2.1 a 2.4 e 3.1 estiverem marcados com a change que os cobre, e o b08 estiver criado. O arquivamento promove `protecao-de-dados-locais` para `openspec/specs/`.
- Ondas 2 a 5 (B08 a B14, F03 a F10): cada uma nasce como change própria.

## Capabilities

- `vazamento-de-credencial`: a connection string não aparece em nenhuma saída do sistema.

## Riscos

- **Falso verde:** um teste que só lê o log da aplicação deixa passar vazamento em stderr ou em erro HTTP. Por isso a sentinela é checada em cada canal listado acima.
- **Sentinela real por engano:** a sentinela é fictícia e não existe em nenhum projeto Supabase.
- **Dependência do projeto Supabase:** 1.2 e 1.3 não rodam até o CEO criar o projeto (S0 v3). O teste de vazamento roda já, contra o Postgres local.

## Prioridade (PO)

| Item | MoSCoW | Justificativa |
|---|---|---|
| Teste de vazamento DPAPI | Must | Credencial vazada dá acesso ao banco; roda sem esperar o Supabase. |
| PostgREST não expõe `app` | Must | Expor o schema pelo PostgREST quebra o isolamento por RLS. Bloqueado pelo projeto. |
| Confirmação de e-mail e rate limit | Must | Mexe em login: exige Agente 2FA. Bloqueado pelo projeto. |
| Arquivar fase-1-mvp | Should | Limpeza de backlog; só depois dos itens acima. |
