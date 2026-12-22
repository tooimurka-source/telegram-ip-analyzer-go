$ErrorActionPreference = "Stop"
$projectRoot = Split-Path -Parent $PSScriptRoot
Set-Location $projectRoot
New-Item -ItemType Directory -Force -Path results | Out-Null

for ($run = 1; $run -le 3; $run++) {
  go run ./cmd/loadtest -operations 120 -concurrency 10 -max-p95 1s -output "results/load-run-$run.json"
  if ($LASTEXITCODE -ne 0) {
    exit $LASTEXITCODE
  }
}
