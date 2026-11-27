param([switch]$NoSeed)
$ErrorActionPreference = 'Stop'
$projectDir = $PSScriptRoot
$backendDir = Join-Path $projectDir 'backend'
$frontendDir = Join-Path $projectDir 'frontend'
$runtimeDir = Join-Path $projectDir '.runtime'
New-Item -ItemType Directory -Force -Path $runtimeDir | Out-Null
$nodeExe = (Get-Command node -ErrorAction Stop).Source
if (-not (Test-Path -LiteralPath (Join-Path $frontendDir 'node_modules/vite/bin/vite.js'))) {
    Push-Location $frontendDir
    try { & npm.cmd ci; if ($LASTEXITCODE -ne 0) { throw 'npm ci gagal.' } } finally { Pop-Location }
}
$binaryPath = Join-Path $backendDir 'bin/surveyhub.exe'
if (-not (Test-Path -LiteralPath $binaryPath)) {
    $goCmd = Get-Command go -ErrorAction SilentlyContinue
    if (-not $goCmd) { throw 'Install Go 1.25+ atau gunakan binary Windows yang disertakan. Lihat README.' }
    Push-Location $backendDir
    try { & $goCmd.Source build -o $binaryPath ./cmd/server; if ($LASTEXITCODE -ne 0) { throw 'Build backend gagal.' } } finally { Pop-Location }
}
function Test-Url([string]$Url) { try { return (Invoke-WebRequest -Uri $Url -TimeoutSec 3).StatusCode -eq 200 } catch { return $false } }
$started = @()
if (-not (Test-Url 'http://localhost:8080/api/v1/health')) {
    $backendParams = @{ FilePath=$binaryPath; WorkingDirectory=$backendDir; WindowStyle='Hidden'; PassThru=$true; RedirectStandardOutput=(Join-Path $runtimeDir 'backend.out.log'); RedirectStandardError=(Join-Path $runtimeDir 'backend.err.log') }
    if (-not $NoSeed) { $backendParams.ArgumentList = '-seed' }
    $process = Start-Process @backendParams
    $started += $process.Id
}
if (-not (Test-Url 'http://localhost:5173')) {
    $vitePath = Join-Path $frontendDir 'node_modules/vite/bin/vite.js'
    $process = Start-Process -FilePath $nodeExe -ArgumentList @(('"' + $vitePath + '"'),'--host','127.0.0.1','--port','5173','--strictPort') -WorkingDirectory $frontendDir -WindowStyle Hidden -PassThru -RedirectStandardOutput (Join-Path $runtimeDir 'frontend.out.log') -RedirectStandardError (Join-Path $runtimeDir 'frontend.err.log')
    $started += $process.Id
}
foreach ($servicePort in @(8080,5173)) {
    $listeners = Get-NetTCPConnection -LocalPort $servicePort -State Listen -ErrorAction SilentlyContinue
    foreach ($listener in $listeners) {
        $details = Get-CimInstance Win32_Process -Filter "ProcessId = $($listener.OwningProcess)" -ErrorAction SilentlyContinue
        $command = if ($details.CommandLine) { $details.CommandLine.Replace('\\','\') } else { '' }
        if ($command.IndexOf($projectDir,[StringComparison]::OrdinalIgnoreCase) -ge 0 -and $started -notcontains $listener.OwningProcess) {
            $started += $listener.OwningProcess
        }
    }
}
if ($started.Count) { ConvertTo-Json -InputObject @($started) | Set-Content -LiteralPath (Join-Path $runtimeDir 'pids.json') }
$ready = $false
for ($attempt=0; $attempt -lt 40; $attempt++) {
    if ((Test-Url 'http://localhost:8080/api/v1/health') -and (Test-Url 'http://localhost:5173')) { $ready=$true; break }
    Start-Sleep -Milliseconds 500
}
if (-not $ready) { throw 'Server belum siap. Periksa .runtime/*.log. Pastikan port 5173 dan 8080 tersedia.' }
Write-Host "SurveyHub siap: http://localhost:5173" -ForegroundColor Green
Write-Host "Demo: dimas@surveyhub.demo / SurveyHub2026!"
Write-Host "Stop: jalankan .\stop.ps1"
