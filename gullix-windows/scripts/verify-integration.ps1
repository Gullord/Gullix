param([string]$Go = 'go')
$ErrorActionPreference = 'Stop'
$projectRoot = Split-Path $PSScriptRoot -Parent
& (Join-Path $PSScriptRoot 'build-core.ps1') -Go $Go
Push-Location (Join-Path $projectRoot '..\gullix-source\Gullix-core-main')
$previousBinary = $env:GULLIX_TEST_BINARY
try {
  $env:GULLIX_TEST_BINARY = Join-Path $projectRoot 'runtime\gullix-core.exe'
  & $Go test ./integration -v -count=1 -timeout=90s
  if ($LASTEXITCODE -ne 0) { throw 'Integration test failed' }
} finally { $env:GULLIX_TEST_BINARY = $previousBinary; Pop-Location }
