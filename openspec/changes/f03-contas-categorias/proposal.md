# Proposta: F03 — Contas e categorias

## Por que

Contas e categorias são a base para as transações (F04). A tela precisa listar, criar, editar e excluir contas e categorias usando a API real de `/api/v1` (B05), exibindo o saldo calculado pela API.

## O que muda

- Hooks TanStack Query em `web/src/features/accounts/api.ts` para `listAccounts`, `createAccount`, `updateAccount`, `deleteAccount`, `listCategories`, `createCategory`, `updateCategory`, `deleteCategory`, usando os tipos de `schema.gen.ts`.
- Paginação por cursor com "Carregar mais" (limite 200 da API, 50 por página no app).
- Contas: `includeArchived` (padrão: só não arquivadas) e arquivar pelo formulário de edição.
- Categorias: pai opcional (nunca ela mesma), natureza fixa/variável, cor `#RRGGBB` opcional.
- Valores em BRL convertidos para centavos inteiros com `parseBRL` (`B03`); saldo exibido com `MoneyValue`, respeitando o modo discreto.
- Erros: erros por campo vindos da API aparecem no campo; `404`, `cursor_invalido`, `401`/`403`, `5xx` e falha de rede têm mensagem em pt-BR própria. `error.message` cru nunca é exibido.
- Exclusão sempre com confirmação explícita.

## Fora de escopo

- Transações, recorrências, cartões e faturas (F04 em diante).
- Filtro de categoria por tipo na tela (a API suporta; fica para F04).
- Alteração de `api/openapi.yaml` e de regras do backend.
- Teste E2E contra o backend real (Auditor/QA valida ao vivo na revisão; F10 cobre E2E).

## Capabilities

- `contas-categorias`: cadastro de contas e categorias com paginação por cursor, arquivamento, exclusão com confirmação, erros por campo e mensagens seguras.

## Riscos

- Sem o backend rodando, os testes usam o cliente da API mockado; o contrato real só é comprovado na revisão do Auditor/QA.
- Retentativa automática em `5xx` (até 2 vezes) pode atrasar a mensagem de erro em até alguns segundos.
