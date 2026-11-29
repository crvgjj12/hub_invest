# Design: B05 — API de contas

## Contexto

Primeira rota de dados que sai do 501. A camada `app` nasce aqui e define o padrão das próximas: handler traduz, `app` decide, `store` executa sob RLS.

## Decisões

- **Camada `app` separada.** O handler não conhece SQL nem `pgxpool`. Isso permite testar a regra com dublê (rápido, sempre roda) e a integração com Postgres real (lento, prova o RLS).
- **Interface `ServicoDeContas` no handler.** O handler depende do contrato, não do tipo concreto: o teste injeta dublê e o `main` injeta o serviço real.
- **Serviço nil → 501.** Mesma regra do B02 para auth: falta de configuração não vira sucesso fictício. Lista vazia seria mentira mais convincente que erro.
- **`user_id` sempre do contexto.** O DTO de entrada nem tem o campo. Campo desconhecido no corpo é 400, então mass assignment não passa por duas vias.
- **Saldo derivado em SQL.** `AccountBalance` soma no banco com `CASE` por tipo, considerando `transfer` nas duas pontas. Não traz 10 mil linhas para somar em Go.
- **Soft delete com `execrows`.** O retorno de linhas afetadas distingue "excluí" de "não existia", sem uma consulta extra.
- **Validação duplicada de propósito.** Serviço valida para dar mensagem boa; banco valida como última defesa. Um bug no serviço não grava lixo.

## Trade-off

`ListarContas` ignora cursor e limite nesta etapa: a lista cabe numa página. O contrato já publica os parâmetros, e a paginação real entra quando houver volume — mas o risco é esquecer que ela não está feita. Ficou registrado na proposta.

## Riscos

- `AccountBalance` com `transfer` é fácil de errar (somar nas duas pontas ao mesmo tempo): coberto por teste de saldo com transferência.
- Soft delete que esquece o filtro `deleted_at is null` faz conta excluída reaparecer: o teste de "some da lista" cobre.
- Handler com regra própria diverge do `app`: por isso o handler não tem `if` de negócio, só conversão.
