-- Histórico mensal (HX12-07).
--
-- O filtro por usuário é da RLS. Receita soma; despesa desconta estorno;
-- transferência entre contas não entra em nenhum dos dois. Só entra lançamento
-- aplicado (status = posted) e fora da lixeira (deleted_at is null).

-- name: HistoryMonthTotals :many
select t.competencia,
       coalesce(sum(case when t.kind = 'income' then t.amount else 0 end), 0)::bigint as receitas,
       coalesce(sum(case when t.kind = 'expense' then t.amount
                         when t.kind = 'refund' then -t.amount else 0 end), 0)::bigint as despesas
from app.transactions t
where t.deleted_at is null
  and t.status = 'posted'
  and t.competencia >= sqlc.arg('de')::text
  and t.competencia <= sqlc.arg('ate')::text
  and (sqlc.narg('account_id')::uuid is null or t.account_id = sqlc.narg('account_id')::uuid)
  and (sqlc.narg('card_id')::uuid is null or t.card_id = sqlc.narg('card_id')::uuid)
group by t.competencia
order by t.competencia;

-- name: HistoryCategoryTotals :many
-- Despesa por categoria e competência. A divisão (splits) manda no lugar da
-- categoria da transação, como no dashboard; despesa soma, estorno desconta.
select u.competencia, u.category_id, c.name, c.color,
       coalesce(sum(case when u.kind = 'refund' then -u.amount else u.amount end), 0)::bigint as total
from (
  select t.competencia, t.category_id, t.kind, t.amount
  from app.transactions t
  where t.deleted_at is null
    and t.status = 'posted'
    and t.competencia >= sqlc.arg('de')::text
    and t.competencia <= sqlc.arg('ate')::text
    and t.kind in ('expense', 'refund')
    and t.category_id is not null
    and (sqlc.narg('account_id')::uuid is null or t.account_id = sqlc.narg('account_id')::uuid)
    and (sqlc.narg('card_id')::uuid is null or t.card_id = sqlc.narg('card_id')::uuid)
  union all
  select t.competencia, s.category_id, t.kind, s.amount
  from app.transactions t
  join app.transaction_splits s
    on s.transaction_id = t.id and s.user_id = t.user_id
  where t.deleted_at is null
    and t.status = 'posted'
    and t.competencia >= sqlc.arg('de')::text
    and t.competencia <= sqlc.arg('ate')::text
    and t.kind in ('expense', 'refund')
    and (sqlc.narg('account_id')::uuid is null or t.account_id = sqlc.narg('account_id')::uuid)
    and (sqlc.narg('card_id')::uuid is null or t.card_id = sqlc.narg('card_id')::uuid)
) u
left join app.categories c on c.id = u.category_id
group by u.competencia, u.category_id, c.name, c.color
order by u.competencia, total desc;
