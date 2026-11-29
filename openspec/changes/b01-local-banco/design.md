# Design: B01-local — Banco de dados local

## Contexto

O banco é o ponto onde um bug deixa de ser bug e vira vazamento. Por isso as três defesas (privilégio mínimo, RLS forçado, FK composta) ficam no banco, não no Go: um filtro esquecido num handler não pode virar acesso indevido.

## Decisões

- **RLS antes do filtro.** As consultas do `sqlc` não têm `where user_id = ...`. Quem filtra é a política, a partir de `app.user_id`. Se o filtro estivesse só no SQL, cada consulta nova seria uma chance de esquecer. Com RLS, esquecer é seguro.
- **`FORCE ROW LEVEL SECURITY`.** Sem `FORCE`, o dono da tabela (o migrator) passa por cima da política. Com `FORCE`, até ele é filtrado — e um erro de configuração não abre o banco inteiro.
- **`set_config(..., true)` em vez de `SET LOCAL`.** Os dois valem só pela transação, mas `set_config` aceita parâmetro, o que evita concatenar o `user_id` no SQL. Concatenação aqui seria injeção.
- **FK composta `(id, user_id)`.** A checagem de FK **não** passa pelo RLS. Com FK simples, A gravaria `account_id` da conta de B e o banco aceitaria. A chave única `(id, user_id)` existe só para servir de alvo dessa FK.
- **`hub_app` sem `DELETE`.** Exclusão é soft delete por `UPDATE`. Sem `DELETE`, um bug de código não apaga histórico.
- **Papéis criados sem senha.** A senha vem do painel/CLI do Supabase em produção; no teste, uma senha fictícia é aplicada depois da migration. O repositório nunca tem senha.
- **TLS montado à mão.** `pgx` sozinho troca o `TLSConfig` ao aplicar `sslmode`; por isso o `parseConfig` reconstrói a config TLS com a CA e desliga `InsecureSkipVerify`. Teste cobre CA certa, ausente, errada e malformada.
- **Sanitização de erro com avanço garantido.** O primeiro rascunho do scrubber usava laço que podia não avançar e travava a aplicação — pior que vazar. A versão final percorre uma vez, com índice que sempre incrementa, e tem teste com entradas degeneradas.

## Trade-off

A credencial do migrator pedida a cada vez (P8) custa uma digitação por migração. A alternativa (guardar cifrado) põe mais um segredo no PC; a decisão foi reduzir segredo, não conveniência.

## Riscos

- Teste de integração depende de Docker: onde não houver, os testes são marcados como `skip`, e o revisor precisa saber que rodaram.
- O certificado de teste é autoassinado e gerado no start do container; um dia ele expira (1 dia) e o teste falha por motivo alheio ao código.
- `sqlc` precisa ser gerado de novo quando a migration mudar: o `Taskfile` amarra `gen` a isso.
