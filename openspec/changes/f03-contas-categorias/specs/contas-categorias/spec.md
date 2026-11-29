# Spec: contas-categorias (F03)

## ADDED Requirements

### Requirement: Listagem Paginada por Cursor
O frontend SHALL listar contas em `GET /api/v1/accounts` e categorias em `GET /api/v1/categories` usando o cursor opaco devolvido pela API (`page.nextCursor`) para carregar mais itens.
O frontend SHALL NOT calcular saldo: o saldo exibido vem do campo `balance` da API.

#### Scenario: Carregar mais itens
- **WHEN** a API devolve `page.nextCursor` na página atual
- **THEN** a tela oferece "Carregar mais" e acrescenta os itens da próxima página sem perder os anteriores

### Requirement: Arquivadas Fora da Lista Padrão
O frontend SHALL NOT incluir contas arquivadas na listagem padrão; ao marcar "Mostrar arquivadas", SHALL enviar `includeArchived=true`.

#### Scenario: Mostrar arquivadas
- **WHEN** o usuário marca "Mostrar arquivadas"
- **THEN** a listagem é refeita com `includeArchived=true` e as contas arquivadas aparecem com o rótulo "Arquivada"

### Requirement: Criar, Editar e Excluir com Confirmação
O frontend SHALL enviar apenas as chaves do contrato no corpo de criação e edição.
O frontend SHALL exigir confirmação explícita antes de excluir uma conta ou categoria.

#### Scenario: Exclusão confirmada
- **WHEN** o usuário clica em "Excluir" e depois em "Confirmar exclusão"
- **THEN** o frontend chama `DELETE` e atualiza a lista sem recarregar a página

### Requirement: Erros por Campo e Mensagens Seguras
O frontend SHALL exibir os erros por campo vindos de `error.fields` junto ao campo correspondente.
O frontend SHALL NOT exibir `error.message` cru da API nem detalhes internos; SHALL usar mensagens em pt-BR derivadas do status e do código.

#### Scenario: Erro 5xx sem detalhe interno
- **WHEN** a API responde `500` com uma mensagem interna
- **THEN** a tela mostra "O serviço está indisponível no momento. Tente novamente." e não mostra a mensagem interna

#### Scenario: Cursor inválido
- **WHEN** a API responde `400` com código `cursor_invalido`
- **THEN** a tela mostra "A lista expirou" e oferece recarregar a lista desde o início

#### Scenario: Item de outro usuário ou excluído
- **WHEN** a API responde `404` ao editar ou excluir
- **THEN** a tela informa que o item já não está disponível e atualiza a lista

### Requirement: Dados Financeiros Fora do Armazenamento Local
O frontend SHALL NOT gravar contas, categorias ou saldos em `localStorage`, `sessionStorage`, `IndexedDB` ou cookies; o cache fica só em memória.

#### Scenario: Nenhuma gravação local
- **WHEN** o usuário cria, edita ou exclui uma conta
- **THEN** nenhuma chave com dados de conta ou categoria aparece em `localStorage` ou `sessionStorage`
