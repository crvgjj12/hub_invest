-- Relatórios (HX9): leituras agregadas para a projeção de caixa.
--
-- Quatro consultas fixas, nenhuma por conta, cartão ou recorrência. O filtro
-- por usuário é do RLS: nenhuma consulta abaixo recebe `user_id`.
-- A conta é feita no domínio (domain.ProjetarCaixa), não aqui.

-- name: RelatorioSaldoContas :one
-- R1: saldo `posted` somado das contas ativas. Mesma regra de
-- DashboardSaldoPorConta, somada numa linha só.
select coalesce(sum(a.opening_balance + coalesce(saldo.efeito, 0)), 0)::bigint as saldo
from app.accounts a
left join (
  select conta.id,
         sum(case
               when t.kind = 'income'  then t.amount
               when t.kind = 'refund'  then t.amount
               when t.kind = 'expense' then -t.amount
               when t.kind = 'transfer' and t.account_id = conta.id then -t.amount
               when t.kind = 'transfer' and t.transfer_account_id = conta.id then t.amount
               else 0
             end) as efeito
  from app.accounts conta
  join app.transactions t on t.deleted_at is null
    and t.status = 'posted'
    and (t.account_id = conta.id or t.transfer_account_id = conta.id)
  group by conta.id
) saldo on saldo.id = a.id
where a.deleted_at is null;

-- name: RelatorioPrevistosConta :many
-- R2: contas (sem cartão) ainda `planned`, por competência e tipo. Transferência
-- não é receita nem despesa (R5) e fica de fora.
select competencia, kind, sum(amount)::bigint as total
from app.transactions
where deleted_at is null
  and card_id is null
  and status = 'planned'
  and kind in ('income', 'expense')
group by competencia, kind;

-- name: RelatorioFaturas :many
-- R3: fatura por cartão consolidado (titular + adicionais) e competência do
-- vencimento. Entra compra `posted` e `planned`, estorno abate, e só desconta
-- pagamento já `posted`. O piso em zero é do serviço.
select coalesce(c.parent_card_id, c.id) as card_id,
       t.competencia,
       coalesce(sum(case when t.kind = 'expense' then t.amount
                         when t.kind = 'refund'  then -t.amount
                         else 0 end), 0)::bigint as total,
       coalesce(sum(case when t.kind = 'transfer' and t.status = 'posted'
                         then t.amount else 0 end), 0)::bigint as pago
from app.transactions t
join app.cards c on c.id = t.card_id
where t.deleted_at is null
  and t.card_id is not null
  and t.status in ('posted', 'planned')
  and t.kind in ('expense', 'refund', 'transfer')
group by 1, t.competencia;

-- name: RelatorioRecorrencias :many
-- R4: recorrências ativas com a última competência gerada e o total de
-- ocorrências (as excluídas contam para o teto, igual a ResumoOcorrencias).
select r.id, r.account_id, r.card_id, r.kind, r.amount, r.day_of_month,
       r.start_comp, r.end_comp,
       coalesce(o.total, 0)::int as geradas,
       coalesce(o.ultima, '')::text as ultima
from app.recurrences r
left join (
  select recurrence_id, count(*)::int as total, max(competencia)::text as ultima
  from app.transactions
  where recurrence_id is not null
  group by recurrence_id
) o on o.recurrence_id = r.id
where r.deleted_at is null
  and r.active;
