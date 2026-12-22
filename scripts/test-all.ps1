$ErrorActionPreference = "Stop"
$projectRoot = Split-Path -Parent $PSScriptRoot
Set-Location $projectRoot
New-Item -ItemType Directory -Force -Path results | Out-Null

& "$PSScriptRoot\test-unit.ps1"
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

& "$PSScriptRoot\test-integration.ps1"
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

& "$PSScriptRoot\test-e2e.ps1"
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

go vet ./... 2>&1 | Tee-Object -FilePath results/vet.txt
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

go test -coverpkg=./internal/... -coverprofile results/coverage.out . ./internal/... 2>&1 | Tee-Object -FilePath results/test-all.txt
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

go tool cover -func results/coverage.out | Tee-Object -FilePath results/coverage.txt
exit $LASTEXITCODE
