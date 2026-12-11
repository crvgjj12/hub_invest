-- Metas, cofrinhos e reserva de emergencia (HX6).
--
-- Como nas outras consultas, o filtro por usuario NAO aparece aqui: quem filtra
-- e a politica de RLS, a partir de `app.user_id`. Valores em centavos.

-- name: CreateGoal :one
insert into app.goals
       (user_id, account_id, kind, name, target_amount, deadline, emergency_months, rounding_step_cents)
values (sqlc.arg('user_id'),
        sqlc.narg('account_id')::uuid,
        sqlc.arg('kind'),
        sqlc.arg('name'),
        sqlc.arg('target_amount'),
        sqlc.narg('deadline')::date,
        sqlc.narg('emergency_months')::int,
        sqlc.arg('rounding_step_cents'))
returning id, user_id, account_id, kind, name, target_amount, current_amount, deadline,
          emergency_months, rounding_step_cents, created_at, updated_at;

-- name: ListGoals :many
-- Metas ativas. O calculo de progresso e do dominio (R7), nao do banco.
select id, user_id, account_id, kind, name, target_amount, current_amount, deadline,
       emergency_months, rounding_step_cents, created_at, updated_at
from app.goals
where deleted_at is null
order by created_at, id;

-- name: GetGoal :one
select id, user_id, account_id, kind, name, target_amount, current_amount, deadline,
       emergency_months, rounding_step_cents, created_at, updated_at
from app.goals
where id = $1 and deleted_at is null;

-- name: GetActiveEmergencyFund :one
-- R1: no maximo uma reserva ativa (indice unico parcial).
select id, user_id, account_id, kind, name, target_amount, current_amount, deadline,
       emergency_months, rounding_step_cents, created_at, updated_at
from app.goals
where kind = 'emergency_fund' and deleted_at is null;

-- name: UpdateGoal :one
-- PATCH: narg nulo preserva o campo. account_id e deadline tambem (limpar
-- continua pelo delete logico).
update app.goals
set name                = coalesce(sqlc.narg('name'), name),
    target_amount       = coalesce(sqlc.narg('target_amount'), target_amount),
    deadline            = coalesce(sqlc.narg('deadline')::date, deadline),
    emergency_months    = coalesce(sqlc.narg('emergency_months')::int, emergency_months),
    rounding_step_cents = coalesce(sqlc.narg('rounding_step_cents')::int, rounding_step_cents),
    account_id          = coalesce(sqlc.narg('account_id')::uuid, account_id),
    updated_at          = now()
where id = sqlc.arg('id') and deleted_at is null
returning id, user_id, account_id, kind, name, target_amount, current_amount, deadline,
          emergency_months, rounding_step_cents, created_at, updated_at;

-- name: SoftDeleteGoal :execrows
update app.goals
set deleted_at = now(), updated_at = now()
where id = $1 and deleted_at is null;

-- name: LockGoal :one
-- R4: o aporte bloqueia a meta para ler e somar current_amount sem corrida.
select id, user_id, kind, name, target_amount, current_amount, deadline,
       emergency_months, rounding_step_cents
from app.goals
where id = $1 and deleted_at is null
for update;

-- name: AddGoalAmount :execrows
-- R4: delta positivo = aporte, negativo = resgate. O BETWEEN barra saldo
-- negativo e estouro do teto no proprio banco.
update app.goals
set current_amount = current_amount + sqlc.arg('delta')::bigint,
    updated_at = now()
where id = sqlc.arg('id')
  and deleted_at is null
  and current_amount + sqlc.arg('delta')::bigint between 0 and 9007199254740991;

-- name: InsertGoalContribution :one
insert into app.goal_contributions (user_id, goal_id, kind, amount, occurred_on, note)
values (sqlc.arg('user_id'), sqlc.arg('goal_id'), sqlc.arg('kind'),
        sqlc.arg('amount'), sqlc.arg('occurred_on'), sqlc.narg('note'))
returning id, user_id, goal_id, kind, amount, occurred_on, note, created_at;

-- name: ListGoalContributions :many
select id, user_id, goal_id, kind, amount, occurred_on, note, created_at
from app.goal_contributions
where goal_id = $1
order by occurred_on desc, created_at desc, id;

-- name: DespesasPostadasPorMes :many
-- R3: so `expense` `posted` (conta ou cartao), sem transferencia nem estorno.
-- Uma linha por mes com dado; a service conta as linhas para monthsWithData.
select competencia, coalesce(sum(amount), 0)::bigint as total
from app.transactions
where kind = 'expense'
  and status = 'posted'
  and deleted_at is null
  and competencia between sqlc.arg('de')::text and sqlc.arg('ate')::text
group by competencia
order by competencia;

-- name: DespesasPostadasDaCompetencia :many
-- R5: os valores soltos da competencia para o troco virtual no dominio.
select amount
from app.transactions
where kind = 'expense'
  and status = 'posted'
  and deleted_at is null
  and competencia = $1
order by occurred_on, id;

-- name: SaldoDaCompetencia :one
-- R6: receitas `posted` menos despesas `posted`. Transferencia e estorno
-- ficam de fora; o piso 0 e aplicado na service.
select coalesce(sum(case kind when 'income' then amount
                            when 'expense' then -amount
                            else 0 end), 0)::bigint as saldo
from app.transactions
where kind in ('income', 'expense')
  and status = 'posted'
  and deleted_at is null
  and competencia = $1;
