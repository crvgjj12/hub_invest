-- Regras de categorizacao e correcoes sugeridas (HX2-02).
--
-- Como nas outras consultas, o filtro por usuario NAO aparece aqui: quem filtra
-- e a politica de RLS, a partir de `app.user_id`. user_id so entra no INSERT e
-- no upsert, porque a coluna e NOT NULL e nao tem default.

-- name: ListCategoryRules :many
select id, user_id, pattern_norm, category_id, created_at
from app.category_rules
order by pattern_norm;

-- name: CreateCategoryRule :one
insert into app.category_rules (user_id, pattern_norm, category_id)
values (sqlc.arg('user_id'), sqlc.arg('pattern_norm'), sqlc.arg('category_id'))
returning id, user_id, pattern_norm, category_id, created_at;

-- name: UpsertCategoryRule :one
-- HX12-06: aprender a regra na confirmacao da importacao. Se o padrao ja
-- existe para o usuario, a categoria nova passa a valer.
insert into app.category_rules (user_id, pattern_norm, category_id)
values (sqlc.arg('user_id'), sqlc.arg('pattern_norm'), sqlc.arg('category_id'))
on conflict (user_id, pattern_norm)
do update set category_id = excluded.category_id
returning id, user_id, pattern_norm, category_id, created_at;

-- name: UpdateCategoryRule :one
-- PATCH: narg nulo preserva o campo.
update app.category_rules
set pattern_norm = coalesce(sqlc.narg('pattern_norm'), pattern_norm),
    category_id  = coalesce(sqlc.narg('category_id')::uuid, category_id)
where id = sqlc.arg('id')
returning id, user_id, pattern_norm, category_id, created_at;

-- name: DeleteCategoryRule :execrows
delete from app.category_rules where id = $1;

-- name: UpsertCategoryCorrection :one
-- Cada correcao nova soma 1. Se a sugestao tinha sido dispensada, volta ativa.
insert into app.category_corrections (user_id, pattern_norm, to_category_id)
values (sqlc.arg('user_id'), sqlc.arg('pattern_norm'), sqlc.arg('to_category_id'))
on conflict (user_id, pattern_norm, to_category_id) do update
set count = app.category_corrections.count + 1,
    dismissed = false,
    updated_at = now()
returning user_id, pattern_norm, to_category_id, count, dismissed, updated_at;

-- name: ListPendingCategoryCorrections :many
-- So as que passaram do limiar (>= 3) e ainda nao foram dispensadas.
select user_id, pattern_norm, to_category_id, count, dismissed, updated_at
from app.category_corrections
where count >= 3 and not dismissed
order by count desc, pattern_norm;

-- name: DismissCategoryCorrection :execrows
update app.category_corrections
set dismissed = true, updated_at = now()
where pattern_norm = sqlc.arg('pattern_norm')
  and to_category_id = sqlc.arg('to_category_id');

-- name: ListCategoryRulesAtivas :many
-- R3: regras com a categoria, marcando a que foi apagada (arquivada).
select r.id, r.pattern_norm, r.category_id, r.created_at,
       (c.id is null or c.deleted_at is not null) as categoria_arquivada
from app.category_rules r
left join app.categories c on c.id = r.category_id
order by r.pattern_norm, r.id;
