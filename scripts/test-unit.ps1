$ErrorActionPreference = "Stop"
$projectRoot = Split-Path -Parent $PSScriptRoot
Set-Location $projectRoot
New-Item -ItemType Directory -Force -Path results | Out-Null

go test -json ./internal/iputil ./internal/store ./internal/bot 2>&1 | Tee-Object -FilePath results/unit.jsonl
exit $LASTEXITCODE
