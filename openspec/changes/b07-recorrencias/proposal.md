# Proposta: B07 — Recorrências

## Por que

Aluguel, assinatura e salário se repetem todo mês. Sem recorrência, o usuário digita o mesmo lançamento doze vezes por ano, e o saldo projetado (D4) não tem o que projetar. B06 já grava transações com regra única; B07 é o que faz a regra gerar lançamentos previstos sem duplicar nenhum.

O risco central não é a API, é a geração: duas chamadas simultâneas (duas abas, um retry de rede) não podem criar duas ocorrências da mesma recorrência na mesma competência.

## O que muda

- `RecorrenciasService` com criar, obter, listar, editar, excluir e confirmar.
- Regra validada em `internal/domain` (pura, sem `time.Now`), a mesma usada pelas transações: conta **ou** cartão, fim não anterior ao início, dia 1 a 31.
- Geração de ocorrências `planned` por competência, idempotente: uma linha por (recorrência, competência), garantida pelo banco e não só pela aplicação.
- Migration `00010` com índice único parcial em `app.transactions (user_id, recurrence_id, competencia)`. Hoje não existe essa garantia no esquema.
- Confirmação: `POST /api/v1/recurrences/{id}/confirm` muda a ocorrência de `planned` para `posted`, sem recriar a linha (D4).
- Edição e exclusão só tocam ocorrências ainda não efetivadas (`planned`). `posted` nunca muda.
- Handlers substituindo os stubs da B04a, com tradução de erro de regra para 400, referência inválida para 400 `campo_invalido` sem oráculo de existência.
- Paginação por cursor `(criada desc, id desc)`, teto de 200.

## Fora de escopo

- Parcelamento: B09.
- Fatura do cartão: B08. A ocorrência de cartão grava `card_id` e `competencia`; o vínculo com `invoice_id` fica para B08.
- Job agendado (cron) para gerar ocorrências: não entra nesta fase. A geração acontece quando a API é chamada.
- Projeção no dashboard: B10.
- Importação do HTML antigo: B11 a B13.
- Frontend da tela de recorrências: fila própria da F (a rota `/recorrencias` já existe vazia pela F01).

## Capabilities

- `recorrencias`: regra mensal, geração idempotente de ocorrências previstas e confirmação.

## Riscos

- **Duplicidade concorrente:** duas gerações simultâneas da mesma recorrência criam a mesma competência duas vezes. Mitigado por índice único no banco, `INSERT ... ON CONFLICT DO NOTHING` e trava da linha da recorrência. Coberto por teste de concorrência em Postgres real.
- **Geração sem fim:** recorrência com início em 2010 geraria 200+ linhas de uma vez. Mitigado por horizonte e teto por chamada (ver `design.md`).
- **Ocorrência apagada voltar:** se o índice único ignorasse linhas excluídas, uma exclusão lógica seria desfeita na próxima geração. O índice não filtra `deleted_at`, de propósito.
- **Hora dentro do domínio:** o domínio não pode ler o relógio, senão o teste de pureza quebra. A competência atual vem de fora.
- **Erro de regra sem mapeamento:** mesmo risco do B05 e B06. Coberto pela lista de sentinelas no teste.

## Prioridade (PO)

| Item | MoSCoW | Justificativa |
|---|---|---|
| Índice único + geração idempotente | Must | Sem isso, a recorrência duplica lançamento e o saldo projetado fica errado. |
| Confirmar planned → posted | Must | É o fluxo que D4 define; sem ele o `planned` nunca vira saldo real. |
| Isolamento entre usuários | Must | Mesma exigência de B06; recorrência é dado financeiro. |
| Editar e excluir | Must | Contrato B04a já publica as rotas. |
| Teto e horizonte da geração | Should | Evita geração sem limite; a regra exata pode ser ajustada depois com dado de uso. |
| Paginação por cursor | Should | Mesmo padrão de B06; sem ela a lista quebra com muitas regras. |
| Job agendado | Won't | Fora da fase; a geração sob demanda já é idempotente. |
