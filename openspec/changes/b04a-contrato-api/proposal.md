# Proposta: B04a — Contrato OpenAPI da Fase 1

## Por que

O Frontend precisa gerar tipos e montar telas antes de o backend existir. Sem um contrato publicado, cada lado inventa o seu e a divergência aparece tarde, já com tela pronta. O `api/openapi.yaml` é a fonte da verdade: gera código Go e TypeScript, e é o que a Cyber audita.

## O que muda

- Contrato 3.1 com 37 rotas de dados em `/api/v1`: contas, categorias, transações, cartões, faturas, recorrências, parcelamentos, dashboard, importação do HTML antigo e privacidade (LGPD).
- `health` e `config/public` continuam sem versão: são de serviço e o F01 já consome.
- Erro único (`Error`) em toda rota, com `code`, `message`, `fields` e `requestId`.
- Paginação por cursor, com limite máximo de 200 itens.
- Dinheiro em centavos inteiros, limitado a `±9007199254740991` no contrato.
- DTOs de escrita explícitos, sem `id`, `userId`, `createdAt` ou `deletedAt`: mass assignment não passa.
- Toda rota `/api/v1` exige `Authorization: Bearer`; até a B02 existir, respondem 401.
- Rota sem implementação responde 501, em vez de fingir sucesso.
- Codegen Go (`oapi-codegen` 2.8.2) e TS (`openapi-typescript`), com `check-gen` provando que o gerado casa com o contrato.

## Fora de escopo

- Schema, SQL, `sqlc` e regra de negócio: ficam para B04b em diante.
- Handlers de verdade: aqui só o contrato e os stubs honestos.
- Login, MFA e validação de JWT: B02.
- Contrato de rotas de dev ou de diagnóstico: não entram no binário.

## Capabilities

- `contrato-api`: contrato publicado, geração de código e comportamento das rotas ainda não implementadas.

## Riscos

- `oapi-codegen` 2.8.2 tem suporte inicial a 3.1: se faltar recurso, o CTO precisa decidir antes de cair para 3.0.3.
- Contrato grande é fácil de deixar divergir do real: `check-gen` no CI impede commit com contrato alterado e código não regerado.
- Rota publicada sem implementação pode parecer pronta para o Frontend: o 501 explícito e o texto no `AGENTS.md` deixam claro o estado.
