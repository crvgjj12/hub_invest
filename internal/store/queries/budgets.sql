-- Orcamento mensal por categoria (HX3-03).
--
-- Como nas outras consultas, o filtro por usuario NAO aparece aqui: quem filtra
-- e a politica de RLS, a partir de `app.user_id`. Valores em centavos.

-- name: UpsertBudget :one
-- Um orcamento por (usuario, categoria, competencia) vivo (R2). Regravar o mes
-- troca valor e rollover e preserva o `alerted_threshold` ja avisado.
insert into app.budgets (user_id, category_id, competencia, amount, rollover)
values ($1, $2, $3, $4, $5)
on conflict (user_id, category_id, competencia) where deleted_at is null
do update set amount = excluded.amount,
              rollover = excluded.rollover,
              updated_at = now()
returning id, user_id, category_id, competencia, amount, rollover, alerted_threshold,
          created_at, updated_at;

-- name: SoftDeleteBudget :execrows
-- Exclusao logica (R8): hub_app nao tem DELETE.
update app.budgets
set deleted_at = now(), updated_at = now()
where category_id = $1 and competencia = $2 and deleted_at is null;

-- name: ListBudgetsRange :many
-- Orcamentos vivos entre duas competencias (inclusive), com o nome da categoria.
-- Texto YYYY-MM ordena igual ao calendario.
select b.id, b.category_id, c.name as category_name, b.competencia, b.amount,
       b.rollover, b.alerted_threshold
from app.budgets b
join app.categories c on c.id = b.category_id and c.user_id = b.user_id
where b.deleted_at is null
  and b.competencia between sqlc.arg('de')::text and sqlc.arg('ate')::text
order by b.competencia, c.name, b.id;

-- name: GastoPorCategoria :many
-- R1: gasto = despesas (`expense`) menos estornos (`refund`) lancados (`posted`),
-- nao excluidos, da competencia, na categoria orcada OU em filha direta dela.
-- Transferencia e pagamento de fatura (kind `transfer`) nao entram. O piso 0 e
-- aplicado no Go. So devolve pares (categoria orcada, competencia) com orcamento.
select b.category_id, t.competencia,
       coalesce(sum(case t.kind when 'expense' then coalesce(s.amount, t.amount)
                                when 'refund' then -coalesce(s.amount, t.amount)
                                else 0 end), 0)::bigint as gasto
from app.budgets b
join app.categories c
  on c.user_id = b.user_id
 and (c.id = b.category_id or c.parent_id = b.category_id)
join app.transactions t
  on t.user_id = b.user_id
 and t.competencia = b.competencia
left join app.transaction_splits s
  on s.transaction_id = t.id
 and s.user_id = t.user_id
where b.deleted_at is null
  and b.competencia between sqlc.arg('de')::text and sqlc.arg('ate')::text
  and t.deleted_at is null
  and t.status = 'posted'
  and t.kind in ('expense', 'refund')
  and coalesce(s.category_id, t.category_id) = c.id
group by b.category_id, t.competencia;

-- name: GastoAnoPorCategoria :many
-- Gasto por categoria e competencia no ano, com ou sem orcamento no mes (visao
-- anual). Mesma conta da R1: despesas menos estornos, so lancadas.
select u.category_id, c.name as category_name, u.competencia,
       coalesce(sum(case u.kind when 'expense' then u.amount
                                when 'refund' then -u.amount
                                else 0 end), 0)::bigint as gasto
from (
  select t.user_id, t.category_id, t.amount, t.kind, t.status, t.deleted_at, t.competencia
  from app.transactions t
  where t.deleted_at is null
    and t.status = 'posted'
    and t.kind in ('expense', 'refund')
    and t.category_id is not null
    and t.competencia between sqlc.arg('de')::text and sqlc.arg('ate')::text
  union all
  select t.user_id, s.category_id, s.amount, t.kind, t.status, t.deleted_at, t.competencia
  from app.transactions t
  join app.transaction_splits s
    on s.transaction_id = t.id and s.user_id = t.user_id
  where t.deleted_at is null
    and t.status = 'posted'
    and t.kind in ('expense', 'refund')
    and t.competencia between sqlc.arg('de')::text and sqlc.arg('ate')::text
) u
join app.categories c on c.id = u.category_id and c.user_id = u.user_id
group by u.category_id, c.name, u.competencia;

-- name: RendaDoMes :one
-- R5: renda = receitas (`income`) da competencia, realizadas ou previstas.
select coalesce(sum(amount), 0)::bigint as renda
from app.transactions
where kind = 'income'
  and status in ('posted', 'planned')
  and deleted_at is null
  and competencia = $1;

-- name: AckBudget :one
-- O limiar avisado so sobe: `greatest` ignora um valor menor que o gravado.
update app.budgets
set alerted_threshold = greatest(alerted_threshold, sqlc.arg('limiar')::int),
    updated_at = now()
where category_id = sqlc.arg('category_id') and competencia = sqlc.arg('competencia')
  and deleted_at is null
returning id, alerted_threshold;

-- name: SomaOrcadoPorNatureza :many
-- R6: orcado do mes por natureza da categoria (fixa/variavel) para o modelo
-- 50/30/20. So o orcado; gasto nao entra na sugestao.
select c.nature, coalesce(sum(b.amount), 0)::bigint as total
from app.budgets b
join app.categories c on c.id = b.category_id and c.user_id = b.user_id
where b.deleted_at is null
  and b.competencia = sqlc.arg('competencia')::text
group by c.nature;

-- name: ListSeasonalForMonth :many
-- R7: despesas sazonais cujo intervalo [inicio, vencimento] cobre o mes.
select id, name, category_id, amount, inicio, vencimento
from app.seasonal_expenses
where deleted_at is null
  and inicio <= sqlc.arg('competencia')::text
  and vencimento >= sqlc.arg('competencia')::text
order by name, id;
