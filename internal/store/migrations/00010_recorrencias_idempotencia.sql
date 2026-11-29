-- 00010_recorrencias_idempotencia.sql
--
-- B07: garante no BANCO que a geração de ocorrências é idempotente.
--
-- Sem este índice, a idempotência dependeria só da aplicação: duas chamadas
-- simultâneas (duas abas, um retry de rede) criariam duas linhas para a mesma
-- recorrência na mesma competência. O `ON CONFLICT DO NOTHING` da geração só
-- funciona se houver um índice único para servir de alvo — é este.
--
-- EXCEÇÃO CONSCIENTE AO PADRÃO DA CASA: todo índice de `app.transactions` nas
-- migrations anteriores é parcial com `where deleted_at is null`. Este NÃO
-- filtra `deleted_at`, e isso é intencional: exclusão lógica não pode liberar a
-- competência para ser gerada de novo. Se filtrasse, excluir uma ocorrência
-- permitiria que a geração seguinte recriasse a mesma competência — a
-- ocorrência "ressuscitaria", que é exatamente o que a B07 proíbe (task 5.7).
-- Efeito colateral aceito: uma linha com `deleted_at` continua ocupando a
-- competência, e a geração a ignora em silêncio (ON CONFLICT DO NOTHING).

-- +goose Up
-- +goose StatementBegin

-- Pré-checagem: falhar alto e com mensagem acionável se o banco já tiver
-- duplicata. Criar o índice sem isso daria "could not create unique index" e
-- deixaria quem opera sem saber QUAL recorrência/competência está duplicada.
--
-- ARMADILHA (encontrada em teste): quem aplica a migration é o hub_migrator,
-- que NÃO tem política em `app.transactions`. Com FORCE ROW LEVEL SECURITY, a
-- consulta abaixo enxerga ZERO linhas e a pré-checagem passaria batida — o
-- erro viria depois, do CREATE INDEX, sem nomear nada. Por isso o RLS é
-- desligado só para esta consulta, dentro da transação da migration. O
-- `alter table` exige ser dono da tabela, e o hub_migrator é (é ele que faz DDL).
alter table app.transactions no force row level security;
alter table app.transactions disable row level security;

do $$
declare
  v_dups text;
begin
  select string_agg(
           format('recorrencia=%s competencia=%s (%s linha(s))',
                  recurrence_id, competencia, n),
           '; ' order by recurrence_id, competencia)
    into v_dups
    from (
      select recurrence_id, competencia, count(*) as n
        from app.transactions
       where recurrence_id is not null
       group by recurrence_id, competencia
      having count(*) > 1
    ) d;

  if v_dups is not null then
    raise exception
      'B07: nao e possivel criar o indice unico de ocorrencia; ha duplicatas de '
      '(user_id, recurrence_id, competencia): %. Corrija ou remova as linhas '
      'duplicadas antes de aplicar a 00010.', v_dups
      using errcode = '23505';
  end if;
end
$$;

-- Religa o RLS antes de seguir: o índice tem que ser criado com a tabela na
-- regra normal, e nada pode ficar sem RLS se a migration falhar depois.
alter table app.transactions enable row level security;
alter table app.transactions force row level security;

-- O alvo do ON CONFLICT da geração.
create unique index if not exists transactions_recorrencia_competencia_uq
  on app.transactions (user_id, recurrence_id, competencia)
  where recurrence_id is not null;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Só o índice: a migration não cria coluna nem tabela. IF EXISTS para o Down
-- funcionar mesmo se o Up falhou depois da pré-checagem.
drop index if exists app.transactions_recorrencia_competencia_uq;
-- +goose StatementEnd
