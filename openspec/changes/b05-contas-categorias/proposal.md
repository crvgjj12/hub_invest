# Proposta: B05 — API de contas e categorias

## Por que

Contas e categorias são a base de tudo: sem elas não há transação, fatura nem relatório. Até aqui, o contrato existe (B04a), o banco existe (B01-local/B04b) e a autenticação existe (B02-local), mas as rotas de conta respondem 501 — não há como o Frontend testar nada de verdade.

## O que muda

- Camada `internal/app`: casos de uso, onde vive a regra. O handler só traduz HTTP.
- Handlers de contas substituindo os stubs: listar, criar, obter, editar, excluir.
- Soft delete: excluída some das listas e o histórico de transações continua intacto.
- Saldo calculado das transações, nunca gravado em coluna.
- Validação no servidor antes do banco, com mensagem por campo.
- Corpo estrito: campo desconhecido é 400, fechando mass assignment.
- Serviço ligado ao pool quando há banco configurado; sem banco, 501 honesto.

## Fora de escopo nesta entrega

- **Categorias:** entram no mesmo item do plano, mas ficam para a etapa seguinte. A tabela existe (B04b) e o RLS está aplicado; falta o caso de uso e o handler. Registrado como pendência para não fingir entrega.
- Transações: B06.
- Paginação por cursor real: o contrato publica, a lista cabe numa página hoje.

## Capabilities

- `contas`: CRUD com isolamento por usuário e saldo derivado.

## Riscos

- Soft delete que não preserva histórico é pior que não excluir: coberto por teste que confere a transação viva após a exclusão.
- Handler que decide regra duplica a do `app` e elas divergem: aqui o handler só converte.
- `user_id` vindo do corpo é o furo mais comum: o DTO não tem o campo, e o teste tenta mandá-lo.
