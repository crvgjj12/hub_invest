# Design: B06 — API de transações

## Contexto

A regra de dinheiro já existe e é testada (B03). O erro fácil aqui é criar uma segunda validação no handler ou no serviço, que diverge da que calcula saldo. A decisão deste item é usar **a mesma** regra.

## Decisões

- **`domain.Transaction` valida a entrada.** Não uma cópia: a struct do domínio. Conta ou cartão, transferência com contas distintas e status válido vivem num lugar só.
- **Estorno conferido contra a soma existente.** `SomaEstornos` conta o que já foi estornado; o novo valor não pode passar do original. Sem isso, dois estornos de 60% cada inflam o saldo em 120%.
- **Ordem do cursor leva três campos.** `(data desc, criada desc, id desc)`. A importação cria muitas transações no mesmo instante; sem `id`, duas transações idênticas em data e criação ficariam em ordem indefinida e a paginação pularia uma.
- **Competência derivada da data.** O cliente não precisa saber a regra; se ele informar, vale a dele.
- **`ErrRegraDeNegocio` separado de `ErrCampoInvalido`.** Formato errado e regra violada têm códigos diferentes, para o front poder mostrar mensagem distinta. Ambos são 400.
- **Soft delete.** Transação excluída some do saldo e da leitura, mas as consolidadas continuam intactas — o mesmo critério do histórico de conta.

## Trade-off

Duas chamadas ao banco na criação com estorno (ler o original, contar estornos, inserir), em vez de uma constraint no banco. Uma constraint exigiria trigger ou `CHECK` com subconsulta, que o Postgres não aceita. A janela de corrida existe: dois estornos simultâneos poderiam passar do original. Aceitável para app de um usuário local; a fase hospedada precisa de `SELECT ... FOR UPDATE` no original.

## Riscos

- A janela de corrida é real e está registrada acima.
- `SomaEstornos` filtra por `refund_of_id` sem índice dedicado; com volume alto, vira varredura. Índice entra quando houver dado.
- Erro de regra não mapeado já aconteceu no B05: o teste de sentinelas agora cobre esta rota.
