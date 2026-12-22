$ErrorActionPreference = "Stop"
$projectRoot = Split-Path -Parent $PSScriptRoot
Set-Location $projectRoot
New-Item -ItemType Directory -Force -Path results | Out-Null

go test -json -run '^TestProcessUpdatesOnceE2E$' . 2>&1 | Tee-Object -FilePath results/e2e.jsonl
exit $LASTEXITCODE
