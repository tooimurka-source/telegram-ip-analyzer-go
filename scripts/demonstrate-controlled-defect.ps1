$ErrorActionPreference = "Stop"
$projectRoot = Split-Path -Parent $PSScriptRoot
$target = Join-Path $projectRoot "internal\iputil\ip.go"
$backup = "$target.lab10-backup"
$resultPath = Join-Path $projectRoot "results\controlled-defect.txt"

Set-Location $projectRoot
New-Item -ItemType Directory -Force -Path results | Out-Null
Copy-Item -LiteralPath $target -Destination $backup -Force

try {
  "Baseline test:" | Set-Content -Path $resultPath -Encoding utf8
  $baseline = go test ./internal/iputil -run '^TestClassify$' 2>&1
  $baseline | Out-File -FilePath $resultPath -Append -Encoding utf8
  $baseline
  if ($LASTEXITCODE -ne 0) { throw "Baseline test must pass." }

  $source = Get-Content -Raw -LiteralPath $target
  $changed = $source.Replace('addr.IsPrivate() || addr.IsLoopback()', 'addr.IsPrivate()')
  if ($changed -eq $source) { throw "Controlled-defect target was not found." }
  Set-Content -LiteralPath $target -Value $changed -NoNewline

  "`nDefect introduced: loopback addresses are no longer rejected." | Add-Content -Path $resultPath -Encoding utf8
  $failedRun = go test ./internal/iputil -run '^TestClassify$' 2>&1
  $failedRun | Out-File -FilePath $resultPath -Append -Encoding utf8
  $failedRun
  if ($LASTEXITCODE -eq 0) { throw "The test did not detect the controlled defect." }
} finally {
  Copy-Item -LiteralPath $backup -Destination $target -Force
  Remove-Item -LiteralPath $backup -Force
}

"`nAfter restoration:" | Add-Content -Path $resultPath -Encoding utf8
$restoredRun = go test ./internal/iputil -run '^TestClassify$' 2>&1
$restoredRun | Out-File -FilePath $resultPath -Append -Encoding utf8
$restoredRun
if ($LASTEXITCODE -ne 0) { throw "Restored code must pass the test." }
