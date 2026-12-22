$ErrorActionPreference = "Stop"
$projectRoot = Split-Path -Parent $PSScriptRoot
Set-Location $projectRoot
New-Item -ItemType Directory -Force -Path results | Out-Null

go test -json ./internal/ipwhois ./internal/telegram 2>&1 | Tee-Object -FilePath results/integration.jsonl
exit $LASTEXITCODE
