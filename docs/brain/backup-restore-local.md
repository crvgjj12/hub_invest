# Backup e restore local do banco (H26)

> **Estes scripts são apenas para ambiente local/teste. Restauração em
> produção exige ordem expressa do CEO.**

## Pré-requisitos

- Docker ligado (`docker info --format "{{.ServerVersion}}"`) com a imagem
  `postgres:17-alpine` disponível.
- `psql`/`pg_dump` não precisam estar no Windows: o container executa as
  ferramentas.
- DSN com `sslmode=verify-full` e o PEM da CA em `HUB_DB_CA_FILE`.
- Credencial só por variável de ambiente (`HUB_BACKUP_DSN`, `HUB_RESTORE_DSN`).

## Backup

```powershell
$env:HUB_BACKUP_DSN = "postgres://usuario@127.0.0.1:5432/hub_app?password=senha&sslmode=verify-full"
$env:HUB_DB_CA_FILE = "C:\certs\ca.pem"
.\scripts\backup-local.ps1 -OutDir C:\backups\hub
```

Guarda: recusa pasta dentro de repositório Git (nem `git -C` nem `.git` pai).
Grava `hub-YYYYMMDD-HHmmss.dump` (schemas `app` e `public`) e o `.sha256`
correspondente. Antes de entregar, roda `pg_restore --list` e exige
`TABLE app transactions` e `TABLE public goose_db_version`; faltou, apaga o
dump e falha.

## Restore

```powershell
$env:HUB_RESTORE_DSN = "postgres://usuario@127.0.0.1:5432/hub_app?password=senha&sslmode=verify-full"
$env:HUB_DB_CA_FILE = "C:\certs\ca.pem"
.\scripts\restore-local.ps1 -DumpFile C:\backups\hub\hub-20261212-120000.dump -ConfirmarSobrescrita
```

Guarda: exige `-ConfirmarSobrescrita`; recusa host remoto
(`supabase.co`, `supabase.com`, `neon.tech`, `render.com`, `amazonaws.com`);
exige `sslmode=verify-full` e CA; confere o `.sha256` quando existir.
Usa `pg_restore --clean --if-exists --no-owner --single-transaction`.
Depois do restore, reaplica `grant usage on schema public to public` (o
`pg_restore` recria o schema e perde o ACL do initdb).

## Prova automática

```powershell
$env:DOCKER_HOST = "npipe:////./pipe/dockerDesktopLinuxEngine"  # Docker Desktop
$env:HUB_EXIGIR_DOCKER = "1"
go test ./internal/store -run TestBackupERestoreLocalPreservaDadosERLS -v -count=1
```

O teste sobe `postgres:17-alpine`, aplica as migrations, grava dados fictícios
de dois usuários, faz `pg_dump`/`pg_restore` no mesmo caminho dos scripts e
confere: contagens idênticas, RLS isolando os dois usuários pelo papel
`hub_app` e `goose_db_version` restaurado (0 pendentes).
