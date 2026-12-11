-- Recorrências (B07).
--
-- O filtro por usuário é do RLS (app.recurrences e app.transactions). As
-- queries de ocorrência escrevem `user_id` explícito porque o insert precisa
-- dele para o índice único (user_id, recurrence_id, competencia).

-- name: CriarRecorrencia :one
insert into app.recurrences
  (user_id, account_id, card_id, category_id, kind, amount, description,
   day_of_month, start_comp, end_comp)
values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
returning id, user_id, account_id, card_id, category_id, kind, amount, description,
          day_of_month, start_comp, end_comp, active, created_at, updated_at, deleted_at,
       late_fee_bp, interest_month_bp;

-- name: ObterRecorrencia :one
select id, user_id, account_id, card_id, category_id, kind, amount, description,
       day_of_month, start_comp, end_comp, active, created_at, updated_at, deleted_at,
       late_fee_bp, interest_month_bp
from app.recurrences
where id = $1 and deleted_at is null;

-- name: ObterRecorrenciaParaAtualizar :one
-- Trava a recorrência até o fim da transação. A geração e a edição passam por
-- aqui: sem a trava, duas gerações simultâneas leem o mesmo "última competência"
-- e tentam criar as mesmas ocorrências (o índice único barra, mas o erro subiria
-- como 500 em vez de idempotência).
select id, user_id, account_id, card_id, category_id, kind, amount, description,
       day_of_month, start_comp, end_comp, active, created_at, updated_at, deleted_at,
       late_fee_bp, interest_month_bp
from app.recurrences
where id = $1 and deleted_at is null
for update;

-- name: ListarRecorrencias :many
-- Paginação por cursor com ordem estável: (created_at desc, id desc). O id
-- desempata recorrências criadas no mesmo instante.
select id, user_id, account_id, card_id, category_id, kind, amount, description,
       day_of_month, start_comp, end_comp, active, created_at, updated_at, deleted_at,
       late_fee_bp, interest_month_bp
from app.recurrences
where deleted_at is null
  and (
    sqlc.narg('cursor_criada')::timestamptz is null
    or (created_at, id) < (sqlc.narg('cursor_criada')::timestamptz, sqlc.narg('cursor_id')::uuid)
  )
order by created_at desc, id desc
limit sqlc.arg('limite');

-- name: AtualizarRecorrencia :one
update app.recurrences
set active = coalesce(sqlc.narg('active')::boolean, active),
    amount = coalesce(sqlc.narg('amount')::bigint, amount),
    day_of_month = coalesce(sqlc.narg('day_of_month')::int, day_of_month),
    description = coalesce(sqlc.narg('description')::text, description),
    category_id = coalesce(sqlc.narg('category_id')::uuid, category_id),
    end_comp = coalesce(sqlc.narg('end_comp')::text, end_comp),
    updated_at = now()
where id = sqlc.arg('id') and deleted_at is null
returning id, user_id, account_id, card_id, category_id, kind, amount, description,
          day_of_month, start_comp, end_comp, active, created_at, updated_at, deleted_at,
       late_fee_bp, interest_month_bp;

-- name: ExcluirRecorrencia :execrows
update app.recurrences
set deleted_at = now(), active = false, updated_at = now()
where id = $1 and deleted_at is null;

-- name: ExcluirOcorrenciasPlanejadasFuturas :execrows
-- Exclusão da recorrência: as `planned` a partir da competência informada somem
-- do saldo projetado. As `posted` ficam, porque já aconteceram.
update app.transactions
set deleted_at = now(), updated_at = now()
where recurrence_id = $1
  and status = 'planned'
  and competencia >= $2
  and deleted_at is null;

-- name: AtualizarOcorrenciasPlanejadas :execrows
-- Edição da regra: só altera `planned`. Ocorrência `posted` é histórico.
update app.transactions
set amount = coalesce(sqlc.narg('amount')::bigint, amount),
    description = coalesce(sqlc.narg('description')::text, description),
    category_id = coalesce(sqlc.narg('category_id')::uuid, category_id),
    updated_at = now()
where recurrence_id = sqlc.arg('recurrence_id')
  and status = 'planned'
  and deleted_at is null;

-- name: AjustarDiaOcorrenciasPlanejadas :execrows
-- Dia do mês novo: recalcula a data das `planned`. Dia 31 cai no último dia do
-- mês da competência (28/29 em fevereiro, 30 em abril).
update app.transactions t
set occurred_on = make_date(
      substring(t.competencia, 1, 4)::int,
      substring(t.competencia, 6, 2)::int,
      least(
        sqlc.arg('dia')::int,
        extract(day from (make_date(substring(t.competencia, 1, 4)::int,
                                    substring(t.competencia, 6, 2)::int, 1)
                          + interval '1 month' - interval '1 day'))::int
      )),
    updated_at = now()
where t.recurrence_id = sqlc.arg('recurrence_id')
  and t.status = 'planned'
  and t.deleted_at is null;

-- name: InserirOcorrencia :execrows
-- Geração idempotente: o índice único (user_id, recurrence_id, competencia)
-- é o alvo. Competência que já existe, mesmo excluída, é ignorada em silêncio.
insert into app.transactions
  (user_id, account_id, card_id, category_id, recurrence_id,
   kind, status, amount, description, occurred_on, competencia,
   late_fee_bp, interest_month_bp)
values ($1, $2, $3, $4, $5, $6, 'planned', $7, $8, $9, $10, $11, $12)
on conflict (user_id, recurrence_id, competencia) where recurrence_id is not null
do nothing;

-- name: ResumoOcorrencias :one
-- Conta TODAS as ocorrências, inclusive as excluídas: a competência excluída
-- continua ocupando o teto da série e não pode ser recriada.
select count(*)::int as total,
       coalesce(max(competencia), '')::text as ultima
from app.transactions
where recurrence_id = $1;

-- name: ConfirmarOcorrencia :one
-- planned -> posted. Se a linha já estiver posted, o UPDATE não casa e a
-- consulta devolve zero linhas; quem chama então lê a mesma transação com
-- ObterOcorrenciaPorCompetencia. Isso faz duas confirmações simultâneas
-- devolverem a mesma transação, sem erro.
update app.transactions
set status = 'posted', updated_at = now()
where recurrence_id = $1
  and competencia = $2
  and status = 'planned'
  and deleted_at is null
returning id, user_id, account_id, card_id, category_id, transfer_account_id,
          invoice_id, refund_of_id, recurrence_id, installment_plan_id,
          kind, status, amount, description, occurred_on, competencia,
          created_at, updated_at;

-- name: ObterOcorrenciaPorCompetencia :one
select id, user_id, account_id, card_id, category_id, transfer_account_id,
       invoice_id, refund_of_id, recurrence_id, installment_plan_id,
       kind, status, amount, description, occurred_on, competencia,
       created_at, updated_at
from app.transactions
where recurrence_id = $1
  and competencia = $2
  and deleted_at is null;
