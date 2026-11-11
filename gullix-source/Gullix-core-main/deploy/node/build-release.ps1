param([string]$Version = '0.5.0', [string]$Go = 'go')
$ErrorActionPreference = 'Stop'
$root = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '../..'))
$output = Join-Path $root 'dist/node'
New-Item -ItemType Directory -Force -Path $output | Out-Null
$previous = @{}
foreach ($key in @('GOOS','GOARCH','GOARM','CGO_ENABLED')) { $previous[$key] = [Environment]::GetEnvironmentVariable($key, 'Process') }
try {
  Push-Location $root
  $env:GOOS = 'linux'; $env:CGO_ENABLED = '0'
  foreach ($arch in @('amd64','arm64','armv7')) {
    $env:GOARCH = if ($arch -eq 'armv7') { 'arm' } else { $arch }
    $env:GOARM = if ($arch -eq 'armv7') { '7' } else { $null }
    $stage = Join-Path $output "Gullix-node-$Version-linux-$arch"
    New-Item -ItemType Directory -Force -Path $stage | Out-Null
    foreach ($target in @(@('gullix-core','.'), @('gullix-init','./cmd/init'), @('gullix-tui','./cmd'))) {
      & $Go build -trimpath -ldflags '-s -w' -o (Join-Path $stage $target[0]) $target[1]
      if ($LASTEXITCODE -ne 0) { throw "Build failed: $arch $($target[0])" }
    }
    Copy-Item (Join-Path $PSScriptRoot 'README.md') $stage
    Copy-Item (Join-Path $root '../../LICENSE') $stage
    if ($arch -eq 'armv7') {
      Copy-Item (Join-Path $PSScriptRoot 'install-v3s.sh') $stage
      Copy-Item (Join-Path $PSScriptRoot 'S95gullix') $stage
    }
    $archive = "$stage.tar.gz"
    & python (Join-Path $PSScriptRoot 'package.py') $stage $archive
    if ($LASTEXITCODE -ne 0) { throw "Archive failed: $arch" }
    Write-Output $archive
    if ($arch -eq 'armv7') {
      $ipk = Join-Path $output "gullix-v3s_${Version}_v3s_armv7_glibc.ipk"
      & python (Join-Path $PSScriptRoot 'package-v3s.py') $stage $ipk --version $Version
      if ($LASTEXITCODE -ne 0) { throw 'V3s opkg package failed' }
      Copy-Item $archive (Join-Path $output "Gullix-V3S-$Version-linux-armv7.tar.gz") -Force
    }
  }
} finally {
  Pop-Location
  foreach ($key in $previous.Keys) { [Environment]::SetEnvironmentVariable($key, $previous[$key], 'Process') }
}
