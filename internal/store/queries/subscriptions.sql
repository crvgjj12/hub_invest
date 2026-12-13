-- Assinaturas (HX10-02).
--
-- O filtro por usuario NAO aparece aqui: quem filtra e a politica de RLS, a
-- partir de `app.user_id`. user_id so entra no upsert, porque a coluna e NOT
-- NULL e nao tem default.

-- name: ListarCobrancasParaAssinatura :many
-- A1: so despesa posted, fora da lixeira, com descricao, sem parcelamento
-- (plano preenchido ou descricao terminando em parcela k/n) e sem
-- transferencia. O estorno posted e nao apagado abate a cobranca pelo
-- refund_of_id; cobranca zerada some.
select t.id,
       t.occurred_on,
       t.description,
       (t.amount - coalesce(r.estornado, 0))::bigint as valor
from app.transactions t
left join (
  select refund_of_id, sum(amount) as estornado
  from app.transactions
  where kind = 'refund'
    and status = 'posted'
    and deleted_at is null
  group by refund_of_id
) r on r.refund_of_id = t.id
where t.kind = 'expense'
  and t.status = 'posted'
  and t.deleted_at is null
  and t.description is not null
  and t.installment_plan_id is null
  and t.transfer_account_id is null
  and t.occurred_on >= sqlc.arg('de')::date
  and t.occurred_on <= sqlc.arg('ate')::date
  and t.description !~ '[[:space:]]\(?[0-9]{1,2}/[0-9]{1,2}\)?$'
  and (t.amount - coalesce(r.estornado, 0)) > 0
order by t.occurred_on, t.id;

-- name: ListarMarcasAssinatura :many
select pattern_norm, status, updated_at
from app.subscription_marks
order by pattern_norm;

-- name: GravarMarcaAssinatura :one
-- Upsert por (usuario, chave). O banco recusa status fora dos tres da aula.
insert into app.subscription_marks (user_id, pattern_norm, status)
values (sqlc.arg('user_id'), sqlc.arg('pattern_norm'), sqlc.arg('status'))
on conflict (user_id, pattern_norm) do update
set status = excluded.status,
    updated_at = now()
returning pattern_norm, status, updated_at;
