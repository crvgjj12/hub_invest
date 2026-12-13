-- Dashboard (B10): leituras agregadas do mês.
--
-- Toda consulta aqui já agrega no banco. O serviço nunca busca uma linha por
-- conta, cartão ou categoria: o custo não cresce com o volume de dados.

-- name: DashboardSaldoPorConta :many
-- Saldo de cada conta numa consulta só: inicial mais o efeito das transações
-- efetivadas. Mesma regra de domain.AccountBalance (transferência sai da
-- origem e entra no destino).
select a.id as account_id, a.name,
       (a.opening_balance + coalesce(sum(
         case
           when t.kind = 'income'  then t.amount
           when t.kind = 'refund'  then t.amount
           when t.kind = 'expense' then -t.amount
           when t.kind = 'transfer' and t.account_id = a.id then -t.amount
           when t.kind = 'transfer' and t.transfer_account_id = a.id then t.amount
           else 0
         end
       ), 0))::bigint as saldo
from app.accounts a
left join app.transactions t on t.deleted_at is null
  and t.status = 'posted'
  and (t.account_id = a.id or t.transfer_account_id = a.id)
where a.deleted_at is null
group by a.id, a.name, a.opening_balance
order by a.name, a.id;

-- name: DashboardCategorias :many
-- Total de despesas por categoria no mês, com nome e cor para a tela.
-- Despesa dividida (app.transaction_splits) conta pela parte de cada
-- categoria, na mesma regra de SumByCategoryCompetencia (H-BUG/H09).
select u.category_id, c.name, c.color, coalesce(sum(u.amount), 0)::bigint as total
from (
  select t.user_id, t.category_id, t.amount
  from app.transactions t
  where t.deleted_at is null
    and t.competencia = $1
    and t.status = $2
    and t.kind = 'expense'
    and t.category_id is not null
  union all
  select t.user_id, s.category_id, s.amount
  from app.transactions t
  join app.transaction_splits s
    on s.transaction_id = t.id and s.user_id = t.user_id
  where t.deleted_at is null
    and t.competencia = $1
    and t.status = $2
    and t.kind = 'expense'
) u
join app.categories c on c.id = u.category_id and c.user_id = u.user_id
group by u.category_id, c.name, c.color
order by total desc, u.category_id;

-- name: DashboardCartoes :many
select id, parent_card_id, name, credit_limit, closing_day, due_day
from app.cards
where deleted_at is null
order by name, id;

-- name: DashboardFaturas :many
-- Faturas da competência dos titulares. A linha nasce sob demanda (B08);
-- aqui só se lê o que já existe. Adicional não tem fatura própria (R6).
select i.id, i.user_id, i.card_id, i.competencia, i.status, i.closing_date, i.due_date, i.created_at, i.updated_at
from app.invoices i
join app.cards c on c.id = i.card_id
where i.competencia = $1
  and c.deleted_at is null
  and c.parent_card_id is null
order by i.due_date, i.id;
