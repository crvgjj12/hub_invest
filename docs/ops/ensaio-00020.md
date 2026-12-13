# Ensaio da 00020 (D138) - backup e migration em Docker, sem producao

Data: 13/12/2026. Ficha: #2172 (hub_invest). Alvo do ensaio: Postgres 17 descartavel,
com TLS e CA propria, em `localhost:55432`, imagem `postgres:17-alpine`.

Objetivo: deixar a #2096 pronta para rodar em minutos e reconhecer o banco certo antes
de tocar nele. Nada foi aplicado em Supabase nem em banco de producao.

## Resultado

O roteiro roda inteiro numa base vazia. Dois pontos precisam de atencao antes da #2096:

1. **Papel `hub_privacy_owner`**: a 00009 falha se o papel nao existir. As migrations
   criam `hub_app` e `hub_migrator`, mas nao esse papel (ele e criado por administrador,
   de proposito). Na base do Supabase, rodar antes:
   `create role hub_privacy_owner nologin noinherit; grant hub_privacy_owner to hub_migrator;`
2. **Papeis nao viajam no dump**: `pg_dump` nao leva papeis. Restaurar num projeto novo
   exige o bootstrap dos papeis; o dump sozinho nao basta.

## Ambiente do ensaio

```
docker run -d --name hub-ensaio -e POSTGRES_PASSWORD=ficticia -e POSTGRES_DB=hub_teste \
  -p 55432:5432 postgres:17-alpine sh -c '<gera cert autoassinado com SAN localhost + ssl=on>'
```

DSN usada (so localhost; usuario e senha vem do proprio container descartavel):
`postgres://localhost:55432/hub_teste?sslmode=verify-full`
CA: `/tmp/server.crt` do proprio container, copiada para o host.

## Roteiro da #2096, medido

| Passo | Comando | Tempo | Resultado |
|---|---|---|---|
| 1. status inicial | `hubctl status` | 0,1 s | `pendentes: 1..20` |
| 2. migrate (1..8) | `hubctl migrate` | 0,4 s | para na 00009: falta `hub_privacy_owner` |
| 3. bootstrap do papel | `create role ... ; grant ...` | < 0,1 s | ok |
| 4. migrate (9..20) | `hubctl migrate` | 0,5 s | `migrations aplicadas em 360ms` |
| 5. volta para o estado pos-00019 | `alter table ... drop column kind_nome, fitid_nome` + `delete from goose_db_version where version_id=20` | < 0,1 s | `pendentes: 20` |
| 6. dados ficticios | 2 usuarios, 2 contas, 3 transacoes, 2 import_profiles | < 0,1 s | contagens abaixo |
| 7. backup | `pg_dump -Fc` | 0,2 s | 138.126 bytes; `pg_restore --list` = 341 objetos |
| 8. migrate 00020 | `hubctl migrate` | 0,38 s | `migrations aplicadas em 221ms`; `tudo aplicado` |
| 9. conferencia | contagens + colunas | < 0,1 s | `transactions=3 import_profiles=2 colunas_novas=2` |
| 10. restore em base vazia | `createdb hub_restore; pg_restore -Fc` | 0,6 s | `transactions=3 import_profiles=2 accounts=2`, `versao=19` |

Contagens antes e depois do restore batem; a base restaurada fica na versao 19 do dump,
e a 00020 e aplicada depois (como sera em producao).

## Reconhecer o banco antes de tocar: `scripts/ops/conferir-banco-hub.sql`

Somente leitura. Rodado em 3 bancos do ensaio:

| Banco | Estado | Saida |
|---|---|---|
| `hub_teste` | migrado ate a 20 | `schema_app=SIM papeis_hub=3 goose=SIM versao=20 tabelas_app=22` - **reconhecida** |
| `hub_vazio` | criado, nada aplicado | `schema_app=NAO goose=NAO versao=0 tabelas_app=0` - **vazia** |
| `hub_metade` | migrations 1..8 | `schema_app=SIM versao=8 tabelas_app=9` - **incompleta** |

Ressalva: papeis sao por cluster, nao por banco. Num projeto Supabase novo o script
mostra `papeis_hub=0` ate o bootstrap.

## Banco novo do zero (passos, nao executados)

1. Projeto Supabase vazio (`fiwlyenxwdwrnvbiklmz`), regiao `sa-east-1`.
2. Conectar como administrador e criar:
   `create role hub_privacy_owner nologin noinherit; grant hub_privacy_owner to hub_migrator;`
   (`hub_migrator` e `hub_app` sao criados pela 00001; se a 00001 ainda nao rodou, o
   GRANT acima falha: rodar a 00001 primeiro e repetir).
3. Rodar `hubctl migrate` com a DSN de `hub_migrator` e a CA do Supabase.
4. Conferir com `scripts/ops/conferir-banco-hub.sql`: esperar `versao=20` e veredito
   `reconhecida`.
5. So entao apontar a aplicacao (`hubctl config`) e liberar o uso.

## Limpeza

Container `hub-ensaio` removido no fim do ensaio; nenhum volume mantido.
