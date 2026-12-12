# Backup e restore local do banco (H26)

> **Estes scripts são apenas para ambiente local/teste. Restauração em
> produção exige ordem expressa do CEO.**

## Pré-requisitos

- Docker ligado (`docker info --format "{{.ServerVersion}}"`), imagem
  `postgres:17-alpine`.
- DSN com `sslmode=verify-full` e o PEM da CA em `HUB_DB_CA_FILE`.
- Credencial só por variável de ambiente (`HUB_BACKUP_DSN`, `HUB_RESTORE_DSN`).

## Backup

```powershell
$env:HUB_BACKUP_DSN = "postgres://usuario@127.0.0.1:5432/hub_app?password=senha&sslmode=verify-full"
$env:HUB_DB_CA_FILE = "C:\certs\ca.pem"
.\scripts\backup-local.ps1 -OutDir C:\backups\hub
```

Recusa pasta dentro de repositório Git. Grava o banco inteiro (foco no schema
`app` + `public.goose_db_version`) com `.sha256`. Antes de entregar, exige no
`pg_restore --list` as tabelas `app transactions` e `public goose_db_version`;
faltou, apaga o dump e falha (dump parcial também é apagado).

Com DSN em `127.0.0.1`/`localhost`, o script descobre o gateway do Docker e
passa `hostaddr`: o container alcança a porta publicada no host e o
`verify-full` continua checando o nome do certificado.

## Restore

```powershell
$env:HUB_RESTORE_DSN = "postgres://usuario@127.0.0.1:5432/hub_app?password=senha&sslmode=verify-full"
$env:HUB_DB_CA_FILE = "C:\certs\ca.pem"
.\scripts\restore-local.ps1 -DumpFile C:\backups\hub\hub-20261212-120000.dump -ConfirmarSobrescrita
```

Exige `-ConfirmarSobrescrita`; recusa host remoto em QUALQUER parte da DSN
(inclusive `?host=`); exige `sslmode=verify-full` e CA; confere o `.sha256`.
Usa `pg_restore --clean --if-exists --no-owner --single-transaction` e, ao fim,
reaplica `grant usage on schema public to public` via arquivo SQL montado.

## Prova automática

```powershell
$env:DOCKER_HOST = "npipe:////./pipe/dockerDesktopLinuxEngine"
$env:HUB_EXIGIR_DOCKER = "1"
go test ./internal/store -run "Scripts|BackupERestore" -v -count=1
```

`TestBackupERestoreLocalPreservaDadosERLS` faz o ciclo pg_dump/pg_restore com
dados fictícios de dois usuários e confere contagens, RLS e migrations.
`TestScriptsBackupERestoreContraPostgresReal` executa os dois `.ps1` contra um
Postgres 17 com TLS; `TestScriptsLocaisRecusamEntradasPerigosas` prova as
guardas (pasta no repo e host remoto na query).
