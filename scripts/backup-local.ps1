#Requires -Version 5.1
<#
Backup LOCAL do PostgreSQL do hub_invest (schema app + public.goose_db_version).

Uso:
  $env:HUB_BACKUP_DSN = "postgres://usuario:senha@127.0.0.1:5432/hub_app?sslmode=verify-full"
  $env:HUB_DB_CA_FILE = "C:\certs\ca.pem"
  .\scripts\backup-local.ps1 -OutDir C:\backups\hub

Regras: nunca salvar dentro de repo Git; DSN só por variável de ambiente
(nunca por argumento nem em log); exigir sslmode=verify-full e CA existente.
Somente ambiente local/teste.
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)][string]$OutDir,
    [string]$EnvVar = "HUB_BACKUP_DSN",
    [string]$CaFile = $env:HUB_DB_CA_FILE,
    [string]$PostgresImage = "postgres:17-alpine"
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

# --- guarda (a): fora de qualquer repo Git ---------------------------------
if (-not (Test-Path -Path $OutDir)) {
    New-Item -ItemType Directory -Force -Path $OutDir | Out-Null
}
$OutDir = (Resolve-Path -Path $OutDir).Path

$dentroGit = $false
try {
    $saida = & git -C $OutDir rev-parse --is-inside-work-tree 2>$null
    if ($LASTEXITCODE -eq 0 -and "$saida".Trim() -eq "true") { $dentroGit = $true }
} catch {
    # sem git no PATH: cai na varredura de pastas abaixo
}
if (-not $dentroGit) {
    $pasta = $OutDir
    while ($pasta) {
        if (Test-Path -Path (Join-Path $pasta ".git")) { $dentroGit = $true; break }
        $pasta = Split-Path -Path $pasta -Parent
    }
}
if ($dentroGit) {
    throw "Recusado: '$OutDir' esta dentro de um repositorio Git. Escolha uma pasta fora do repo."
}

# --- guarda (b): DSN só pela variável de ambiente --------------------------
$dsn = [Environment]::GetEnvironmentVariable($EnvVar)
if ([string]::IsNullOrWhiteSpace($dsn)) {
    throw "Variavel de ambiente $EnvVar vazia. Defina a DSN antes de rodar (valor nunca vai para arg/log)."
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
# Mantem `host` na DSN (o certificado e' emitido para ele, verify-full) e
# aponta `hostaddr` para o gateway do host, que alcanca a porta publicada.
$hostBanco = ""
$m = [regex]::Match($dsn, '@([^/:?]+)')
if ($m.Success) { $hostBanco = $m.Groups[1].Value.ToLowerInvariant() }
$dsnContainer = $dsn
if (@("127.0.0.1", "localhost", "[::1]") -contains $hostBanco) {
    $linha = (& docker run --rm --add-host=host.docker.internal:host-gateway $PostgresImage sh -c 'getent ahostsv4 host.docker.internal') 2>$null
    $ipGateway = ($linha | ForEach-Object { ($_ -split '\s+')[0] } | Where-Object { $_ -match '^\d+\.\d+\.\d+\.\d+$' } | Select-Object -First 1)
    if ([string]::IsNullOrWhiteSpace($ipGateway)) {
        throw "Nao consegui resolver host.docker.internal (gateway do Docker). Backup nao feito."
    }
    $sep = if ($dsn -match '\?') { '&' } else { '?' }
    $dsnContainer = $dsn + $sep + 'hostaddr=' + $ipGateway
}

# --- dump ------------------------------------------------------------------
$stamp = Get-Date -Format "yyyyMMdd-HHmmss"
$nome = "hub-$stamp.dump"
$arquivo = Join-Path $OutDir $nome
$comando = 'pg_dump -Fc -f /backup/' + $nome + ' "$DUMP_DSN"'

$env:DUMP_DSN = $dsnContainer
try {
    & docker run --rm `
        -v "${OutDir}:/backup" `
        -v "${CaFile}:/certs/ca.pem:ro" `
        --env DUMP_DSN `
        --env PGSSLMODE=verify-full `
        --env PGSSLROOTCERT=/certs/ca.pem `
        $PostgresImage sh -c $comando
    if ($LASTEXITCODE -ne 0) {
        Remove-Item -Path $arquivo -Force -ErrorAction SilentlyContinue
        throw "pg_dump falhou (codigo $LASTEXITCODE). Dump parcial apagado; confira a DSN e a CA."
    }
} finally {
    Remove-Item Env:DUMP_DSN -ErrorAction SilentlyContinue
}

# --- valida o dump antes de entregar ---------------------------------------
$lista = & docker run --rm -v "${OutDir}:/backup:ro" $PostgresImage pg_restore --list "/backup/$nome" 2>&1
if ($LASTEXITCODE -ne 0) {
    Remove-Item -Path $arquivo -Force -ErrorAction SilentlyContinue
    throw "pg_restore --list recusou o dump gerado. Arquivo apagado."
}
$texto = ($lista | Out-String)
foreach ($exigido in @("TABLE app transactions", "TABLE public goose_db_version")) {
    if ($texto -notmatch [regex]::Escape($exigido)) {
        Remove-Item -Path $arquivo -Force -ErrorAction SilentlyContinue
        throw "Dump sem '$exigido'. Arquivo apagado."
    }
}

# --- SHA-256 ---------------------------------------------------------------
$hash = (Get-FileHash -Algorithm SHA256 -Path $arquivo).Hash.ToLowerInvariant()
"$hash  $nome" | Set-Content -Path "$arquivo.sha256" -Encoding ASCII

Write-Output "OK: $arquivo"
Write-Output "OK: $arquivo.sha256"
