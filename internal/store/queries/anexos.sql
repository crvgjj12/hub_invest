-- Anexos de comprovante (HX1-03). Anexo mora no Postgres por decisao D116.
--
-- O filtro por usuario NAO aparece aqui: quem filtra e a politica de RLS, a
-- partir de `app.user_id`.

-- name: ListarAnexos :many
-- R7: lista sem `content` de proposito; trazer o bytea aqui puxaria MBs por
-- linha a cada abertura de lançamento.
select id, user_id, transaction_id, mime, size_bytes, sha256, created_at
from app.transaction_attachments
where transaction_id = sqlc.arg('transaction_id')
order by created_at, id;

-- name: LerAnexo :one
-- R7: download so do dono; o `content` vem apenas quando alguem pede o arquivo.
select id, user_id, transaction_id, mime, size_bytes, sha256, content, created_at
from app.transaction_attachments
where id = sqlc.arg('id');

-- name: TravarAnexosDoUsuario :exec
-- Serializa os uploads do mesmo usuario ate o fim da transacao: sem isto, em
-- READ COMMITTED, uploads simultaneos contam antes uns dos outros gravarem e
-- furam o limite por lancamento e a cota.
select pg_advisory_xact_lock(hashtext('app.transaction_attachments'), hashtext(sqlc.arg('user_id')::text));

-- name: SomaBytesDoUsuario :one
-- Cota de 50 MB por usuario: o limite e checado no servico, a soma vem daqui.
-- Conta tudo que esta gravado; o upload purga antes os de lancamento excluido.
select coalesce(sum(size_bytes), 0)::bigint as total
from app.transaction_attachments;

-- name: PurgarAnexosDeExcluidos :execrows
-- Apaga os anexos (inacessiveis) de lancamento excluido do usuario.
delete from app.transaction_attachments a
using app.transactions t
where t.id = a.transaction_id and t.deleted_at is not null;

-- name: ContarAnexosDoLancamento :one
-- Maximo de 3 por lancamento: o limite e checado no servico.
select count(*)::bigint as total
from app.transaction_attachments
where transaction_id = sqlc.arg('transaction_id');

-- name: InserirAnexo :one
insert into app.transaction_attachments (user_id, transaction_id, mime, size_bytes, sha256, content)
values (sqlc.arg('user_id'), sqlc.arg('transaction_id'), sqlc.arg('mime'), sqlc.arg('size_bytes'), sqlc.arg('sha256'), sqlc.arg('content'))
returning id, user_id, transaction_id, mime, size_bytes, sha256, created_at;

-- name: ApagarAnexo :execrows
delete from app.transaction_attachments
where id = sqlc.arg('id') and transaction_id = sqlc.arg('transaction_id');
