$ErrorActionPreference = "Stop"
$projectRoot = Split-Path -Parent $PSScriptRoot
Set-Location $projectRoot
New-Item -ItemType Directory -Force -Path results | Out-Null

go test -race ./... 2>&1 | Tee-Object -FilePath results/race.txt
exit $LASTEXITCODE
