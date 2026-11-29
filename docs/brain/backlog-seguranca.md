# Backlog de segurança

Itens abertos por Cibersegurança que ainda não têm tarefa. Cada um vira tarefa
ou ADR antes de ser considerado resolvido. **Não são opcionais.**

## Aberto

### SEG-1 · Exclusão LGPD por função `SECURITY DEFINER`

**Origem:** revisão do B01-local · **Decidido:** CTO, opção (b) · **Vale antes de:** B02/B13

**DECIDIDO — ver ADR `decisoes/SEG1-exclusao-lgpd.md`.** A exclusão real roda por `app.privacy_delete_my_account()`, `SECURITY DEFINER`, dono `hub_privacy_owner` (NOLOGIN). `hub_app` só recebe `EXECUTE`, nunca `DELETE`.

Ponto crítico descoberto na revisão: com `FORCE ROW LEVEL SECURITY` (00008) e políticas `TO hub_app`, o `DELETE` da função apagaria **zero linhas sem erro** — 204 falso, falha de LGPD silenciosa. O ADR exige política `privacy_owner_select` e `privacy_owner_delete` para `hub_privacy_owner` em cada tabela de `app`.

**Função ainda não implementada:** aguarda o Cibersegurança fechar a revisão do ADR.

### SEG-2 · A DSN por `--dsn-env` é transitória da Fase 1

**Origem:** revisão do B01-local · **Vale antes de:** B02

`hubctl migrate --dsn-env NOME` lê a connection string de variável de ambiente. Isso é aceitável **só na Fase 1**, porque variável de ambiente pode aparecer em diagnóstico de processo e em dump de ambiente.

No B02, migra para prompt interativo com a credencial cifrada por DPAPI, no mesmo caminho que `hubctl config` já vai usar. O argumento de linha de comando continua proibido em qualquer fase — isso já está implementado e testado.

### SEG-3 · Hash de importação sobre conteúdo canônico

**Origem:** revisão do B04b · **Vale antes de:** B12/B13

`imported_items.item_hash` só é idempotente se o hash for calculado sobre uma forma **canônica** do item. Se o importador serializar JSON com ordem de chaves variável, espaço diferente ou número formatado de outro jeito, o mesmo item gera hashes distintos — e a importação duplica em vez de reconhecer.

Regra para B12/B13:

- Hash sobre campos explícitos, em ordem fixa, com valor monetário já convertido para centavos inteiros.
- Texto normalizado (trim, NFC) antes de entrar no hash.
- Nada de serializar a struct inteira nem depender da ordem do arquivo de origem.
- Teste: o mesmo item em duas ordens de chave diferentes gera o mesmo hash.

O banco garante a unicidade (B04b); a estabilidade do hash é responsabilidade do importador.

### SEG-4 · Tabela sensível futura precisa de exceção explícita no laço da 00008

**Origem:** revisão do B04b · **Vale antes de:** qualquer tabela nova que não seja do usuário

A migration `00008` percorre **todo** o schema `app` e aplica `GRANT` e política por `user_id` em cada tabela. Isso é ótimo para tabela de dados do usuário, mas quebra para tabela que não tem `user_id` ou que precisa de outro regime:

- Tabela global (ex.: catálogo de bancos, taxa de juros) não tem `user_id` — o laço falharia ao criar a política.
- Tabela sensível de auditoria pode precisar de política restritiva diferente.

Regra: toda tabela nova que não seja "dados do usuário" precisa de uma exceção explícita e comentada na migration de RLS, e de um teste que prove o regime escolhido. Nunca deixar o laço aplicar política errada em silêncio.

### SEG-5 · A `00008` é a antiga `00006` renomeada

**Origem:** revisão do B04b · **Registro de histórico**

Durante o B04b, a migration de RLS geral foi criada como `00006_rls_novas_tabelas.sql`. Ela rodava **antes** da `00007` (idempotência), deixando `imported_items` e `idempotency_keys` sem RLS — o teste pegou. Foi renomeada para `00008_rls_todas_tabelas.sql` para rodar por último.

Consequência que vale registrar: em banco que já aplicou a `00006`, o goose tem a versão 6 registrada e vai ver a 8 como nova. Como a 8 é idempotente (`drop policy if exists` + `create policy`), reaplicar é seguro. Nenhum banco de produção existe ainda, então não há migração de dados a fazer — mas o histórico fica claro para quem ler depois.

## Resolvido

| Item | Como foi resolvido |
|---|---|
| Nenhuma senha de papel no repositório | Papéis criados sem senha; teste varre o repositório (B01-local) |
| Erro de conexão sem vazar segredo | `sanitizeText` cobre DSN, `user=`, `database=` e host:porta (B01-local) |
| Migration de RLS esquecia tabela nova | `00008` percorre todo o schema por laço (B04b) |
