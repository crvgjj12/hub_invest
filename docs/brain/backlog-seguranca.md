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

### SEG-6 · `hubctl` também tem que impor TLS verificado

**Origem:** revisão do README · **Resolvido no B02-local**

`hubctl migrate` e `hubctl status` abriam `database/sql` com `sql.Open` na DSN crua. Uma DSN com `sslmode=disable` aplicaria migration sem TLS — justamente na operação que muda o esquema, e sem o `parseConfig` que a API usa.

**Resolvido:** os dois passam por `parseConfig`; a DSN é reescrita para `verify-full`, a CA vai para arquivo temporário com permissão restrita, e a sessão é conferida em `pg_stat_ssl` antes de aplicar. Teste: `TestHubctlMigrateRecusaSSLModesFraco` e `TestHubctlMigrateExigeTLS`.

### SEG-7 · `task db-check` falhava sem `--ca-file`

**Origem:** revisão do README · **Resolvido no B02-local**

O Taskfile chamava `hubctl check` sem CA, e o comando falhava. Pior: como o doc mandava rodar `task migrate` sem CA, o caminho documentado estava quebrado.

**Resolvido:** `HUB_DB_CA_FILE` é repassada como `--ca-file` em `migrate`, `migrate-status` e `db-check`, e `docs/brain/banco-de-dados.md` documenta a variável como obrigatória.

### SEG-8 · A entropia do DPAPI é constante no código

**Origem:** revisão do B02-local · **Aceito com limite documentado**

O cofre usa DPAPI com entropia adicional fixa (`"hub_invest.v1"`), amarrando o blob a este app: outro programa do mesmo usuário não decifra só com DPAPI.

O limite: a entropia **não é segredo** — está no binário. Ela protege contra outro programa que roube o arquivo, não contra quem já tem o binário e a sessão do usuário. Se o atacante executa código como o usuário, DPAPI abre o cofre; isso é inerente a DPAPI de escopo de usuário.

Decisão: manter constante. Uma entropia aleatória por instalação exigiria guardá-la em algum lugar — e esse lugar teria o mesmo problema, com mais uma peça para dar errado. A proteção relevante (só o usuário lê) é a DACL e o escopo DPAPI.

### SEG-9 · Log de requisição não registra token, e-mail nem `user_id`

**Origem:** revisão do QA · **Resolvido no B02-local**

O logger de requisição registra método, caminho **sem query string**, status, tamanho e duração. Não registra token, e-mail, cookie, `user_id` nem corpo.

Motivo de omitir a query: `?email=...` ou `?access_token=...` transformaria o log em arquivo com dado pessoal. Motivo de omitir o `user_id`: correlacionar requisições pelo sujeito é conveniência, e conveniência não justifica identificador de pessoa em disco.

**Provado em teste:** `TestLogNaoVazaTokenNemEmail` captura a saída real do logger durante uma requisição autenticada e falha se aparecer token, payload do token, e-mail, cookie, `sub` ou query.

### SEG-10 · O dashboard não pode somar conta arquivada nem excluída

**Origem:** revisão do B05 · **Vale antes de:** B10 (dashboard mensal)

As consultas de agregado hoje somam todas as transações do usuário. No dashboard, isso somaria saldo de conta **arquivada** e de conta **excluída** — e o usuário veria um total que não corresponde a nada que ele usa.

Regra para B10:

- `saldo por conta`: só contas com `archived = false` e `deleted_at is null`.
- `total de receitas/despesas do mês`: só transações cuja conta (ou cartão) esteja ativa. Transação órfã de conta excluída fica fora do resumo.
- `limite por cartão`: cartão excluído não aparece; arquivado é decisão do CTO (cartão não tem `archived` no esquema).
- Teste: conta arquivada e conta excluída com transações não mudam o total do mês, e o saldo delas não entra na lista.

O histórico continua acessível: o filtro é do **dashboard**, não da transação. Uma transação de conta excluída ainda aparece se o usuário consultar o histórico daquela conta por id.

### SEG-11 · Estorno concorrente e referência cruzada (resolvido no B06)

**Origem:** revisão do Cibersegurança · **Resolvido no B06**

Dois pontos apontados na revisão do B06:

**1. Estorno concorrente.** A conferência lia a soma dos estornos e inseria depois, sem trava: dois estornos simultâneos liam o mesmo "já estornado = 0" e a soma passava do original. **Resolvido** com `GetTransactionForUpdate` (`SELECT ... FOR UPDATE`) na linha do original, dentro da mesma transação. A segunda tentativa espera o commit da primeira e lê o valor atualizado.
Prova: `TestEstornosConcorrentesNaoPassamDoOriginal` dispara 10 goroutines de 3.000 em original de 10.000 e confere que só 3 passam e que a soma no banco nunca passa do original.
**Na fase hospedada a trava continua obrigatória** — o custo é latência sob concorrência, e a alternativa (soma inflada) é pior.

**2. Referência a registro de outro usuário virava 500.** Transação apontando para conta, cartão ou categoria de outra pessoa violava a FK e caía no `default` do switch. **Resolvido** com `classificarErroBanco`: violação de FK (`23503`) vira `ErroDeReferencia` com o campo, que o handler traduz para 400 `campo_invalido`.
A mensagem **não** distingue "não existe" de "é de outro usuário", de propósito: dizer a diferença transformaria a API num oráculo de existência.

## Resolvido

| Item | Como foi resolvido |
|---|---|
| Nenhuma senha de papel no repositório | Papéis criados sem senha; teste varre o repositório (B01-local) |
| Erro de conexão sem vazar segredo | `sanitizeText` cobre DSN, `user=`, `database=` e host:porta (B01-local) |
| Migration de RLS esquecia tabela nova | `00008` percorre todo o schema por laço (B04b) |
| `hubctl` sem TLS verificado | Passa por `parseConfig` e confere `pg_stat_ssl` (B02-local, SEG-6) |
| `task db-check` sem CA | `HUB_DB_CA_FILE` repassada pelo Taskfile (B02-local, SEG-7) |
| Log podia vazar token | Logger registra só método, caminho sem query, status e duração (B02-local, SEG-9) |
