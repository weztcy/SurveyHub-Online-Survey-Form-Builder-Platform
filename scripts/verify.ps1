$ErrorActionPreference='Stop'
$root=Split-Path $PSScriptRoot -Parent
$goCmd=Get-Command go -ErrorAction Stop
Push-Location (Join-Path $root 'backend')
try { & $goCmd.Source test ./... -count=1; if($LASTEXITCODE -ne 0){throw 'Backend tests failed'}; & $goCmd.Source vet ./...; if($LASTEXITCODE -ne 0){throw 'Go vet failed'} } finally { Pop-Location }
Push-Location (Join-Path $root 'frontend')
try { & npm.cmd run build; if($LASTEXITCODE -ne 0){throw 'Frontend build failed'} } finally { Pop-Location }
Write-Host 'Semua pemeriksaan berhasil.' -ForegroundColor Green
