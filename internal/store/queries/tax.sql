-- Marcas de Imposto de Renda (HX11-01).
--
-- Como nas outras consultas, o filtro por usuario NAO aparece aqui: quem filtra
-- e a politica de RLS, a partir de `app.user_id`. Valores em centavos.
--
-- Regras do epico (HX11-00): a pessoa marca; o app so junta e soma. Categoria
-- marcada entra, filha sem marca herda a da mae, `none` tira a filha. Lancamento
-- `expense` `posted` nao apagado conta pela data do gasto (`occurred_on`).
-- Estorno (`refund`) abate, negativo, na categoria e no ano dele. Dividido conta
-- so a parte que esta em categoria marcada.

-- name: ListarMarcasCategoriaIR :many
select category_id, tax_group, updated_at
from app.tax_category_marks
order by category_id;

-- name: GravarMarcaCategoriaIR :exec
insert into app.tax_category_marks (user_id, category_id, tax_group)
values ($1, $2, $3)
on conflict (user_id, category_id) do update
set tax_group = excluded.tax_group,
    updated_at = now();

-- name: ApagarMarcaCategoriaIR :execrows
-- `inherit` apaga a marca propria e volta a herdar da mae.
delete from app.tax_category_marks where category_id = $1;

-- name: LerDocumentoIR :one
select tax_year, updated_at
from app.tax_documents
where transaction_id = $1;

-- name: GravarDocumentoIR :exec
insert into app.tax_documents (user_id, transaction_id, tax_year)
values ($1, $2, $3)
on conflict (user_id, transaction_id) do update
set tax_year = excluded.tax_year,
    updated_at = now();

-- name: ApagarDocumentoIR :execrows
delete from app.tax_documents where transaction_id = $1;

-- name: LancamentosDedutiveis :many
-- I2 a I5: uma linha por parte (divisao ou lancamento inteiro), com o grupo
-- efetivo da categoria: a marca propria vence; sem marca, herda a da mae (a
-- cadeia sobe ate a raiz); `none` exclui a linha. `de` e `ate` sao inclusivos.
with recursive efetiva as (
  select c.id, c.parent_id, m.tax_group as grupo
  from app.categories c
  left join app.tax_category_marks m
    on m.category_id = c.id and m.user_id = c.user_id
  where c.parent_id is null
  union all
  select c.id, c.parent_id, coalesce(m.tax_group, e.grupo)
  from app.categories c
  join efetiva e on e.id = c.parent_id
  left join app.tax_category_marks m
    on m.category_id = c.id and m.user_id = c.user_id
)
select t.id as transaction_id,
       t.occurred_on,
       coalesce(t.description, '')::text as description,
       t.kind,
       c.id as category_id,
       c.name as category_name,
       e.grupo as tax_group,
       (case t.kind when 'refund' then -coalesce(s.amount, t.amount)
                    else coalesce(s.amount, t.amount) end)::bigint as amount
from app.transactions t
left join app.transaction_splits s
  on s.transaction_id = t.id and s.user_id = t.user_id
join efetiva e on e.id = coalesce(s.category_id, t.category_id)
join app.categories c on c.id = e.id and c.user_id = t.user_id
where t.kind in ('expense', 'refund')
  and t.status = 'posted'
  and t.deleted_at is null
  and t.occurred_on >= sqlc.arg('de')::date
  and t.occurred_on <= sqlc.arg('ate')::date
  and c.kind = 'expense'
  and e.grupo in ('health', 'education', 'other')
order by t.occurred_on, t.id, c.name;

-- name: DocumentosDoAno :many
-- Documentos de IR nao somam (I7); so listam. Apagado nao aparece.
select t.id as transaction_id,
       t.occurred_on,
       coalesce(t.description, '')::text as description,
       t.kind,
       t.amount::bigint as amount,
       d.tax_year
from app.tax_documents d
join app.transactions t on t.id = d.transaction_id and t.user_id = d.user_id
where d.tax_year = sqlc.arg('ano')::integer
  and t.deleted_at is null
order by t.occurred_on, t.id;

-- name: AnexosDeLancamentos :many
-- R7: metadado sem `content`; o binario so vem no download do anexo.
select a.id, a.transaction_id, a.mime, a.size_bytes
from app.transaction_attachments a
where a.transaction_id = any(sqlc.arg('transaction_ids')::uuid[])
order by a.transaction_id, a.created_at, a.id;
