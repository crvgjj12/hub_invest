#Requires -Version 5.1
<#
Restore LOCAL de um dump gerado por scripts\backup-local.ps1.

Uso:
  $env:HUB_RESTORE_DSN = "postgres://usuario:senha@127.0.0.1:5432/hub_app?sslmode=verify-full"
  $env:HUB_DB_CA_FILE = "C:\certs\ca.pem"
  .\scripts\restore-local.ps1 -DumpFile C:\backups\hub\hub-20261212-120000.dump -ConfirmarSobrescrita

Regras: exige -ConfirmarSobrescrita; recusa host remoto; DSN só por variável
de ambiente; sslmode=verify-full e CA; confere o .sha256 quando existir.
Somente ambiente local/teste. Restauração em produção exige ordem do CEO.
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)][string]$DumpFile,
    [string]$EnvVar = "HUB_RESTORE_DSN",
    [string]$CaFile = $env:HUB_DB_CA_FILE,
    [switch]$ConfirmarSobrescrita,
    [string]$PostgresImage = "postgres:17-alpine"
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

# --- guarda (a): sobrescrita explícita -------------------------------------
if (-not $ConfirmarSobrescrita.IsPresent) {
    throw "Restore sobrescreve dados. Repita com -ConfirmarSobrescrita."
}

if (-not (Test-Path -Path $DumpFile)) {
    throw "Dump nao encontrado: $DumpFile"
}
$DumpFile = (Resolve-Path -Path $DumpFile).Path
$dir = Split-Path -Path $DumpFile -Parent
$nome = Split-Path -Path $DumpFile -Leaf

# --- guarda (b): DSN pela variável e host local ----------------------------
$dsn = [Environment]::GetEnvironmentVariable($EnvVar)
if ([string]::IsNullOrWhiteSpace($dsn)) {
    throw "Variavel de ambiente $EnvVar vazia. Defina a DSN antes de rodar."
}

$hostBanco = ""
$m = [regex]::Match($dsn, '@([^/:?]+)')
if ($m.Success) { $hostBanco = $m.Groups[1].Value.ToLowerInvariant() }
$remotos = @("supabase.co", "supabase.com", "neon.tech", "render.com", "amazonaws.com")
# Confere a DSN INTEIRA: `?host=xxx.supabase.co` tambem e' remoto.
$dsnMin = $dsn.ToLowerInvariant()
foreach ($remoto in $remotos) {
    if ($dsnMin.Contains($remoto)) {
        throw "Recusado: a DSN aponta para host remoto ($remoto). Estes scripts sao apenas para local/teste."
    }
}

# --- guarda (c): TLS estrito com CA existente ------------------------------
if ($dsn -notmatch 'sslmode=verify-full') {
    throw "A DSN precisa de sslmode=verify-full."
}
if ([string]::IsNullOrWhiteSpace($CaFile) -or -not (Test-Path -Path $CaFile)) {
    throw "CA ausente: defina HUB_DB_CA_FILE ou passe -CaFile com um arquivo PEM existente."
}
$CaFile = (Resolve-Path -Path $CaFile).Path

# --- rede: de dentro do container, 127.0.0.1 e' o proprio container --------
# Mantem `host` (o certificado e' dele, verify-full) e usa `hostaddr` para o
# gateway do Docker, que alcanca a porta publicada no host.
$dsnContainer = $dsn
if (@("127.0.0.1", "localhost", "[::1]") -contains $hostBanco) {
    $linha = (& docker run --rm --add-host=host.docker.internal:host-gateway $PostgresImage sh -c 'getent ahostsv4 host.docker.internal') 2>$null
    $ipGateway = ($linha | ForEach-Object { ($_ -split '\s+')[0] } | Where-Object { $_ -match '^\d+\.\d+\.\d+\.\d+$' } | Select-Object -First 1)
    if ([string]::IsNullOrWhiteSpace($ipGateway)) {
        throw "Nao consegui resolver host.docker.internal (gateway do Docker). Restore nao feito."
    }
    $sep = if ($dsn -match '\?') { '&' } else { '?' }
    $dsnContainer = $dsn + $sep + 'hostaddr=' + $ipGateway
}

# --- guarda (d): hash quando existir ---------------------------------------
$arquivoHash = "$DumpFile.sha256"
if (Test-Path -Path $arquivoHash) {
    $esperado = ((Get-Content -Path $arquivoHash -TotalCount 1) -split '\s+')[0].ToLowerInvariant()
    $atual = (Get-FileHash -Algorithm SHA256 -Path $DumpFile).Hash.ToLowerInvariant()
    if ($esperado -ne $atual) {
        throw "SHA-256 nao confere: o dump pode estar corrompido ou ter sido trocado."
    }
}

# --- restore ---------------------------------------------------------------
$comando = 'pg_restore --clean --if-exists --no-owner --single-transaction -d "$DUMP_DSN" /backup/' + $nome

$env:DUMP_DSN = $dsnContainer
try {
    & docker run --rm `
        -v "${dir}:/backup:ro" `
        -v "${CaFile}:/certs/ca.pem:ro" `
        --env DUMP_DSN `
        --env PGSSLMODE=verify-full `
        --env PGSSLROOTCERT=/certs/ca.pem `
        $PostgresImage sh -c $comando
    if ($LASTEXITCODE -ne 0) {
        throw "pg_restore falhou (codigo $LASTEXITCODE). Nenhuma transacao foi aplicada (--single-transaction)."
    }
} finally {
    Remove-Item Env:DUMP_DSN -ErrorAction SilentlyContinue
}

# O pg_restore recria o schema public e perde o ACL do initdb (PUBLIC sem USAGE).
# Sem isto o hub_app/hub_migrator não enxergam goose_db_version nem pgcrypto.
# SQL vai por arquivo montado: as aspas internas nao sobrevivem ao PowerShell.
$grantFile = Join-Path ([IO.Path]::GetTempPath()) ("h26-grant-" + [guid]::NewGuid().ToString("N") + ".sql")
Set-Content -Path $grantFile -Value "grant usage on schema public to public;" -Encoding ASCII
$env:DUMP_DSN = $dsnContainer
try {
    & docker run --rm `
        -v "${CaFile}:/certs/ca.pem:ro" `
        -v "${grantFile}:/grant.sql:ro" `
        --env DUMP_DSN `
        --env PGSSLMODE=verify-full `
        --env PGSSLROOTCERT=/certs/ca.pem `
        $PostgresImage sh -c 'psql -d "$DUMP_DSN" -v ON_ERROR_STOP=1 -f /grant.sql'
    if ($LASTEXITCODE -ne 0) {
        throw "Restore aplicado, mas o GRANT de USAGE em public falhou (codigo $LASTEXITCODE)."
    }
} finally {
    Remove-Item Env:DUMP_DSN -ErrorAction SilentlyContinue
    Remove-Item -Path $grantFile -Force -ErrorAction SilentlyContinue
}

Write-Output "OK: $nome restaurado."
