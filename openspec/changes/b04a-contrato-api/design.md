# Design: B04a — Contrato OpenAPI

## Contexto

O contrato é consumido por dois geradores e por três leitores humanos (Frontend, Cyber, QA). Precisa ser explícito o bastante para o gerador não inventar nada, e restrito o bastante para o cliente não conseguir forjar dono de dado.

## Decisões

- **`/api/v1` só para dados; `health` e `config/public` sem versão.** O F01 já consome as duas e elas não mudam com a versão do recurso.
- **`operationId` explícito em toda rota.** Sem ele o `openapi-typescript` inventa nome a partir do caminho e o cliente fica feio e instável.
- **`Cents` com `minimum`/`maximum` de 2^53-1.** O `int64` do Go é maior que o `Number` do JavaScript; sem limite, a API entregaria valor que o navegador arredonda em silêncio. O domínio já expõe `MaxSafeCents` e o teste confere que os dois números batem.
- **DTOs separados de Create/Update.** `AccountCreate` não tem `archived`; `AccountUpdate` não tem `kind` obrigatório. Nenhum dos dois declara campo de controle. O teste de reflexão percorre o struct gerado e falha se algum aparecer.
- **`additionalProperties: false` em todo schema de objeto.** Campo desconhecido não vira campo do struct; junto com `DisallowUnknownFields` no handler, o corpo estrito recusa.
- **`competencia` é derivada quando não vier.** Para cartão, é o mês de vencimento da fatura (D2); o cliente não precisa saber a regra.
- **Pagamento de fatura é `POST .../pay`, não `PATCH .../status`.** Deixa claro que é uma transferência com valor e data, não só uma etiqueta.
- **501 via `notImplemented`.** Todos os stubs de `/api/v1` chamam a mesma função; a cobertura mostra que o corpo real está em 100% e o que sobra são os stubs.

## Middleware

Ordem: `withOriginCheck(withAuth(mux))`. Host/Origin primeiro (defesa barata), depois autenticação. `/api/v1` sem token → 401. O `withAuth` atual é um bloqueio explícito até a B02; a B02 troca o corpo dele pela validação por JWKS, sem mudar o contrato.

## Trade-off

Publicar rota que responde 501 pode parecer entrega pela metade. A alternativa — só publicar o que existe — deixaria o Frontend sem contrato e sem como montar as telas de F02–F09. O 501 explícito é o meio honesto: o tipo existe, o comportamento não promete nada.

## Riscos

- Contrato grande diverge do real com o tempo: `check-gen` no pipeline impede commit com contrato alterado sem regerar.
- `oapi-codegen` 2.8.2 e OpenAPI 3.1: se algum recurso de 3.1 não for suportado, o CTO decide antes de cair para 3.0.3.
- Stub respondendo 501 pode mascarar handler esquecido: `AGENTS.md` e o Vault registram quais rotas são stubs, e a tarefa dona de cada uma remove o stub.
