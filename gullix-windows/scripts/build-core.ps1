param([string]$Go = 'go', [ValidateSet('amd64','arm64')][string]$Architecture = 'amd64')
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
$projectRoot = Split-Path $PSScriptRoot -Parent
$coreRoot = [IO.Path]::GetFullPath((Join-Path $projectRoot '..\gullix-source\Gullix-core-main'))
if (-not (Test-Path -LiteralPath (Join-Path $coreRoot 'go.mod'))) { throw "Core source not found: $coreRoot" }
New-Item -ItemType Directory -Path (Join-Path $projectRoot 'runtime') -Force | Out-Null
Push-Location $coreRoot
$previousOS = $env:GOOS; $previousArch = $env:GOARCH; $previousCGO = $env:CGO_ENABLED
try {
  & $Go test ./...
  if ($LASTEXITCODE -ne 0) { throw 'Core tests failed' }
  $env:GOOS = 'windows'; $env:GOARCH = $Architecture; $env:CGO_ENABLED = '0'
  & $Go build -trimpath -o (Join-Path $projectRoot 'runtime\gullix-core.exe') .
  if ($LASTEXITCODE -ne 0) { throw 'Core build failed' }
  & $Go build -trimpath -o (Join-Path $projectRoot 'runtime\gullix-init.exe') ./cmd/init
  if ($LASTEXITCODE -ne 0) { throw 'Initializer build failed' }
} finally {
  $env:GOOS = $previousOS; $env:GOARCH = $previousArch; $env:CGO_ENABLED = $previousCGO
  Pop-Location
}
