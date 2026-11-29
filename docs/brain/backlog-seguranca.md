# Backlog de segurança

Itens abertos por Cibersegurança que ainda não têm tarefa. Cada um vira tarefa
ou ADR antes de ser considerado resolvido. **Não são opcionais.**

## Aberto

### SEG-1 · Exclusão LGPD precisa de caminho dedicado

**Origem:** revisão do B01-local · **Vale antes de:** B02/B13 (quando a rotina de privacidade existir)

O `DELETE /api/v1/privacy/account` está no contrato (B04a), mas `hub_app` **não tem `DELETE`** — por decisão deliberada do B01-local: exclusão normal é soft delete por `UPDATE`, e tirar `DELETE` impede que um bug apague histórico.

A exclusão real de LGPD é a exceção: ela **precisa** apagar. Isso não pode virar permissão geral.

Opções, a decidir com o CTO:

1. **Transação como dono ou como `hub_migrator`**, aberta só pela rotina de privacidade, com escopo mínimo (apagar as linhas daquele `user_id`).
2. **Grant `DELETE` isolado**, concedido apenas para a rotina (função `SECURITY DEFINER` com `search_path` fixo), nunca para `hub_app` em geral.

Regra que vale em qualquer opção: o `DELETE` nunca fica disponível para o `hub_app` em geral, e a rotina não aceita `user_id` de fora da sessão.

### SEG-2 · A DSN por `--dsn-env` é transitória da Fase 1

**Origem:** revisão do B01-local · **Vale antes de:** B02

`hubctl migrate --dsn-env NOME` lê a connection string de variável de ambiente. Isso é aceitável **só na Fase 1**, porque variável de ambiente pode aparecer em diagnóstico de processo e em dump de ambiente.

No B02, migra para prompt interativo com a credencial cifrada por DPAPI, no mesmo caminho que `hubctl config` já vai usar. O argumento de linha de comando continua proibido em qualquer fase — isso já está implementado e testado.

## Resolvido

| Item | Como foi resolvido |
|---|---|
| Nenhuma senha de papel no repositório | Papéis criados sem senha; teste varre o repositório (B01-local) |
| Erro de conexão sem vazar segredo | `sanitizeText` cobre DSN, `user=`, `database=` e host:porta (B01-local) |
