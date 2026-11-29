-- 00007_import_idempotency.sql
--
-- Idempotência da importação do HTML antigo (B13) e das operações repetíveis.
--
-- Cada item importado recebe um hash do seu conteúdo. A restrição única por
-- (user_id, origem, hash) faz importar duas vezes criar zero: o segundo insert
-- colide e é ignorado. Item alterado no HTML gera hash diferente, então vira
-- divergência, não duplicata nem sobrescrita.
--
-- Também registra a chave de idempotência das operações do contrato
-- (`Idempotency-Key`), para que repetir a chamada não repita o efeito.

-- +goose Up
-- +goose StatementBegin

create table app.imported_items (
  id           uuid        not null default gen_random_uuid(),
  user_id      uuid        not null,
  -- Origem no HTML: salary, fixos, geral, inter, mp, fuel, market, naofixos.
  origem       text        not null check (origem in
                 ('salary','fixos','geral','inter','mp','fuel','market','naofixos')),
  -- Hash estável do conteúdo importado (sem depender de ordem de arquivo).
  item_hash    text        not null check (length(item_hash) between 16 and 128),
  transaction_id uuid,
  created_at   timestamptz not null default now(),
  primary key (id),
  unique (id, user_id),
  -- A regra da idempotência: o mesmo item, da mesma origem, para o mesmo
  -- usuário, existe uma vez só.
  unique (user_id, origem, item_hash),
  constraint imported_items_transaction_same_user
    foreign key (transaction_id, user_id) references app.transactions (id, user_id)
);

create index imported_items_user_idx on app.imported_items (user_id);

create table app.idempotency_keys (
  id           uuid        not null default gen_random_uuid(),
  user_id      uuid        not null,
  -- Valor do cabeçalho Idempotency-Key.
  chave        text        not null check (length(chave) between 16 and 128),
  operacao     text        not null check (length(operacao) between 1 and 80),
  -- Resposta guardada, para devolver a mesma coisa na repetição.
  resposta     jsonb,
  concluida_em timestamptz,
  created_at   timestamptz not null default now(),
  primary key (id),
  unique (id, user_id),
  unique (user_id, operacao, chave)
);

create index idempotency_user_idx on app.idempotency_keys (user_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table if exists app.idempotency_keys;
drop table if exists app.imported_items;
-- +goose StatementEnd
