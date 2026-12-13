#Requires -Version 5.1
<#
.SYNOPSIS
    Gera o pacote de release local do hub_invest (H27).

.DESCRIPTION
    Monta dist-release/hub_invest-<versao>-windows-amd64.zip com o binario do
    app, o hubctl, .env.example, README.md e as tools da planilha, grava o
    SHA256SUMS.txt, confere a whitelist do zip e roda 4 smokes no binario
    extraido: versao, bloqueio fora do loopback, boot em 127.0.0.1 e
    headers/rotas.

    Sem git tag, sem push, sem deploy. dist-release/ fica no .gitignore.
#>
[CmdletBinding()]
param(
    [string]$Version = "dev"
)

$ErrorActionPreference = "Stop"

if ($Version -notmatch '^[A-Za-z0-9._-]+$') {
    throw "versao invalida: use apenas letras, numeros, ponto, hifen e underscore"
}

$raiz = Split-Path -Parent $PSScriptRoot
Set-Location $raiz

$dist = Join-Path $raiz "internal/webui/dist"
$bin = Join-Path $raiz "bin"
$release = Join-Path $raiz "dist-release"
$nomeZip = "hub_invest-$Version-windows-amd64.zip"
$caminhoZip = Join-Path $release $nomeZip

function Falhar([string]$mensagem) {
    throw "empacotar-release: $mensagem"
}

function Limpar-Dist {
    if (-not (Test-Path $dist)) {
        Falhar "pasta $dist nao existe"
    }
    Get-ChildItem -Path $dist -Force |
        Where-Object { $_.Name -ne ".gitignore" } |
        Remove-Item -Recurse -Force
}

function PortaLivre {
    $listener = New-Object System.Net.Sockets.TcpListener([System.Net.IPAddress]::Loopback, 0)
    $listener.Start()
    $porta = $listener.LocalEndpoint.Port
    $listener.Stop()
    return $porta
}

# --- 1. front limpo e compilado -------------------------------------------
Limpar-Dist

if (-not (Test-Path (Join-Path $raiz "web/node_modules"))) {
    pnpm --dir web install --frozen-lockfile
    if ($LASTEXITCODE -ne 0) { Falhar "pnpm install falhou" }
}

pnpm --dir web build
if ($LASTEXITCODE -ne 0) { Falhar "pnpm build falhou" }
if (-not (Test-Path (Join-Path $dist "index.html"))) {
    Falhar "internal/webui/dist/index.html nao foi gerado"
}

# --- 2. binarios com a versao embutida ------------------------------------
New-Item -ItemType Directory -Force -Path $bin | Out-Null
go build -trimpath -ldflags "-s -w -X main.version=$Version" -o bin/hub_invest.exe ./cmd/hub_invest
if ($LASTEXITCODE -ne 0) { Falhar "build do hub_invest falhou" }
go build -trimpath -ldflags "-s -w -X main.version=$Version" -o bin/hubctl.exe ./cmd/hubctl
if ($LASTEXITCODE -ne 0) { Falhar "build do hubctl falhou" }

# --- 3. pasta de staging so com a whitelist -------------------------------
$permitidos = @("hub_invest.exe", "hubctl.exe", ".env.example", "README.md", "exportar-planilha.js", "LEIA-ME.md")
$staging = Join-Path $env:TEMP ("hub-release-" + [guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Force -Path $staging | Out-Null
Copy-Item (Join-Path $bin "hub_invest.exe") $staging
Copy-Item (Join-Path $bin "hubctl.exe") $staging
Copy-Item (Join-Path $raiz ".env.example") $staging
Copy-Item (Join-Path $raiz "README.md") $staging
Copy-Item (Join-Path $raiz "web/tools/exportar-planilha.js") $staging
Copy-Item (Join-Path $raiz "web/tools/LEIA-ME.md") $staging

# --- 4. zip + SHA256SUMS --------------------------------------------------
New-Item -ItemType Directory -Force -Path $release | Out-Null
if (Test-Path $caminhoZip) { Remove-Item $caminhoZip -Force }
Add-Type -AssemblyName System.IO.Compression.FileSystem
[System.IO.Compression.ZipFile]::CreateFromDirectory($staging, $caminhoZip)
$hash = (Get-FileHash -Algorithm SHA256 -Path $caminhoZip).Hash
"$hash  $nomeZip" | Set-Content (Join-Path $release "SHA256SUMS.txt") -Encoding ASCII

# --- 5. whitelist do zip: nada de .env, banco, chave ou planilha com dados -
$zip = [System.IO.Compression.ZipFile]::OpenRead($caminhoZip)
try {
    foreach ($entrada in $zip.Entries) {
        if ($permitidos -notcontains $entrada.Name) {
            Falhar ("arquivo fora da whitelist no zip: " + $entrada.FullName)
        }
        if ($entrada.Name -match '(\.env|\.db|\.dump|\.key|\.pem|\.sqlite|\.gz)$' -or $entrada.Name -match '^planilha-') {
            Falhar ("arquivo proibido no zip: " + $entrada.Name)
        }
    }
} finally {
    $zip.Dispose()
}

# --- 6. smokes no binario extraido ---------------------------------------
$smoke = Join-Path $env:TEMP ("hub-smoke-" + $PID)
$processo = $null
try {
    New-Item -ItemType Directory -Force -Path $smoke | Out-Null
    [System.IO.Compression.ZipFile]::ExtractToDirectory($caminhoZip, $smoke)
    $appExe = Join-Path $smoke "hub_invest.exe"
    $ctlExe = Join-Path $smoke "hubctl.exe"

    # Smoke 1: a versao embutida aparece nos dois binarios.
    $saidaApp = & $appExe -version
    if ($LASTEXITCODE -ne 0) { Falhar "smoke 1: hub_invest -version saiu com erro" }
    if (($saidaApp -join " ") -notmatch [regex]::Escape("hub_invest $Version")) {
        Falhar ("smoke 1: hub_invest -version = " + ($saidaApp -join " "))
    }
    $saidaCtl = & $ctlExe version
    if ($LASTEXITCODE -ne 0) { Falhar "smoke 1: hubctl version saiu com erro" }
    if (($saidaCtl -join " ") -notmatch [regex]::Escape("hubctl $Version")) {
        Falhar ("smoke 1: hubctl version = " + ($saidaCtl -join " "))
    }

    # Smoke 2: fora do loopback o app recusa subir.
    # Start-Process evita transformar o stderr em erro de PowerShell (5.1).
    $foraDoLoopback = Start-Process -FilePath $appExe -ArgumentList "-addr", "0.0.0.0:3333" -NoNewWindow -Wait -PassThru
    if ($foraDoLoopback.ExitCode -eq 0) { Falhar "smoke 2: subiu em 0.0.0.0" }

    # Smoke 3: sobe em 127.0.0.1 numa porta livre, sem DATABASE_URL/SUPABASE_*.
    $porta = PortaLivre
    $info = New-Object System.Diagnostics.ProcessStartInfo
    $info.FileName = $appExe
    $info.Arguments = "-addr 127.0.0.1:$porta"
    $info.UseShellExecute = $false
    $info.CreateNoWindow = $true
    foreach ($chave in @("DATABASE_URL", "SUPABASE_URL", "SUPABASE_ANON_KEY", "SUPABASE_SERVICE_ROLE_KEY", "SUPABASE_JWT_SECRET")) {
        [void]$info.EnvironmentVariables.Remove($chave)
    }
    $processo = [System.Diagnostics.Process]::Start($info)

    $base = "http://127.0.0.1:$porta"
    $pronto = $false
    for ($i = 0; $i -lt 40; $i++) {
        Start-Sleep -Milliseconds 250
        try {
            $health = Invoke-WebRequest -Uri "$base/api/health" -UseBasicParsing -TimeoutSec 2
            $pronto = $true
            break
        } catch {
            if ($processo.HasExited) { break }
        }
    }
    if (-not $pronto) {
        Falhar "smoke 3: o app nao respondeu em $base"
    }

    # Smoke 4: SPA + headers + health sem version + API sem token da 401.
    $paginaInicial = Invoke-WebRequest -Uri "$base/" -UseBasicParsing -TimeoutSec 5
    if ($paginaInicial.StatusCode -ne 200) { Falhar "smoke 4: GET / = $($paginaInicial.StatusCode)" }
    if ($paginaInicial.Content -notmatch '<div id="root"' -and $paginaInicial.Content -notmatch '<title>') {
        Falhar "smoke 4: GET / nao devolveu a SPA"
    }
    foreach ($cabecalho in @("Content-Security-Policy", "X-Frame-Options", "X-Content-Type-Options")) {
        if (-not $paginaInicial.Headers.ContainsKey($cabecalho)) {
            Falhar "smoke 4: falta o header $cabecalho"
        }
    }

    $respostaHealth = Invoke-WebRequest -Uri "$base/api/health" -UseBasicParsing -TimeoutSec 5
    if ($respostaHealth.StatusCode -ne 200) { Falhar "smoke 4: /api/health = $($respostaHealth.StatusCode)" }
    $corpoHealth = $respostaHealth.Content | ConvertFrom-Json
    if ($corpoHealth.status -ne "ok") { Falhar "smoke 4: /api/health nao disse ok" }
    if ($null -ne $corpoHealth.version) { Falhar "smoke 4: /api/health expoe version" }

    $semToken = $false
    try {
        Invoke-WebRequest -Uri "$base/api/v1/accounts" -UseBasicParsing -TimeoutSec 5 | Out-Null
    } catch {
        if ($_.Exception.Response -and [int]$_.Exception.Response.StatusCode -eq 401) {
            $semToken = $true
        }
    }
    if (-not $semToken) { Falhar "smoke 4: /api/v1/accounts sem token nao deu 401" }

    Write-Host "smokes: 1 versao, 2 loopback, 3 boot, 4 headers e rotas = PASS"
} finally {
    if ($processo -and -not $processo.HasExited) {
        Stop-Process -Id $processo.Id -Force -ErrorAction SilentlyContinue
        $processo.WaitForExit(5000) | Out-Null
    }
    Remove-Item -Recurse -Force $smoke -ErrorAction SilentlyContinue
    Remove-Item -Recurse -Force $staging -ErrorAction SilentlyContinue
}

Write-Host "pacote: $caminhoZip"
Write-Host "sha256: $hash"

