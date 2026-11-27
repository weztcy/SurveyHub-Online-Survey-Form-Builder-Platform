$pidPath = Join-Path $PSScriptRoot '.runtime/pids.json'
if (Test-Path -LiteralPath $pidPath) {
    $ownedIds = Get-Content -Raw -LiteralPath $pidPath | ConvertFrom-Json
    foreach ($ownedId in $ownedIds) {
        $process = Get-Process -Id $ownedId -ErrorAction SilentlyContinue
        $details = Get-CimInstance Win32_Process -Filter "ProcessId = $ownedId" -ErrorAction SilentlyContinue
        $command = if ($details.CommandLine) { $details.CommandLine.Replace('\\','\') } else { '' }
        $belongsToProject = $details -and $command.IndexOf($PSScriptRoot,[StringComparison]::OrdinalIgnoreCase) -ge 0
        if ($process -and $belongsToProject -and ($process.ProcessName -eq 'node' -or $process.ProcessName -like 'surveyhub*')) {
            Stop-Process -Id $ownedId -ErrorAction SilentlyContinue
        }
    }
    Remove-Item -LiteralPath $pidPath
}
Write-Host 'Proses SurveyHub yang dijalankan start.ps1 telah dihentikan.'
