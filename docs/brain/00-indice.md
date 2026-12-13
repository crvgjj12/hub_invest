# hub_invest — memória do projeto (Vault)

Vault Obsidian em Markdown puro, versionado no Git. Qualquer agente consulta antes de começar e atualiza ao terminar.

**Fonte única da verdade:** `openspec/changes/fase-1-mvp/` para requisitos e `api/openapi.yaml` para contratos. Este Vault resume e liga; não copia spec.

## Comece por aqui

| Nota | Para quê |
|---|---|
| [[01-visao-geral]] | o que o produto é e o que não é |
| [[02-arquitetura-v3]] | peças, fluxo de dados e onde mora cada segredo |
| [[status-fases]] | onde estamos e o que está bloqueado |
| [[tarefas]] | mapa das tarefas B/F e dependências |
| [[seguranca]] | regras de segurança e portões (S0 v3) |
| [[decisoes/_indice]] | decisões D1–D8 e propostas P1–P8 |
| [[dominio]] | regras de dinheiro, parcelas, fatura e saldo |
| [[contrato-api]] | contrato OpenAPI, convenções e estado de cada rota |
| [[banco-de-dados]] | RLS, papéis, migrations, TLS e como migrar |
| [[autenticacao]] | JWT, MFA, cofre DPAPI e defesas de borda |
| [[backlog-seguranca]] | itens abertos pela Cibersegurança, com prazo |
| [[backup-restore-local]] | backup e restauração do banco local, com prova em Docker |
| [[como-sincronizar]] | quando e como atualizar este Vault |

## Regra de ouro

Item que muda arquitetura, decisão, segurança, tarefa ou status atualiza este Vault **na mesma branch** da mudança.
