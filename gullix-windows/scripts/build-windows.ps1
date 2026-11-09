param([string]$Flutter = 'flutter', [string]$Go = 'go', [string]$InstallerCompiler = '', [switch]$BundleOnly)
$ErrorActionPreference = 'Stop'
$projectRoot = Split-Path $PSScriptRoot -Parent
$flutterCommand = Get-Command $Flutter -ErrorAction SilentlyContinue
if (-not $flutterCommand) {
  $savedSDK = Join-Path $projectRoot '..\analysis-evidence\flutter-sdk-path.txt'
  if (Test-Path -LiteralPath $savedSDK) {
    $Flutter = Join-Path ((Get-Content -LiteralPath $savedSDK -Raw).Trim()) 'bin\flutter.bat'
    $flutterCommand = Get-Command $Flutter -ErrorAction SilentlyContinue
  }
}
if (-not $flutterCommand) { throw 'Flutter SDK not found; pass -Flutter with flutter.bat path.' }
$Flutter = $flutterCommand.Source
$dart = Join-Path (Split-Path $Flutter -Parent) 'cache\dart-sdk\bin\dart.exe'
if (-not (Test-Path -LiteralPath $dart)) { throw 'Dart SDK missing; run flutter doctor first.' }
$versionLine = Get-Content -LiteralPath (Join-Path $projectRoot 'pubspec.yaml') | Where-Object { $_ -match '^version:' } | Select-Object -First 1
$version = (($versionLine -replace '^version:\s*','') -split '\+')[0]
& (Join-Path $PSScriptRoot 'build-core.ps1') -Go $Go
Push-Location $projectRoot
try {
  & $Flutter pub get
  if ($LASTEXITCODE -ne 0) { throw 'Dependency resolution failed' }
  # Use Dart directly; flutter analyze's LSP transport fails with this SDK on this host.
  & $dart analyze --fatal-infos
  if ($LASTEXITCODE -ne 0) { throw 'Analysis failed' }
  & $Flutter test --no-pub
  if ($LASTEXITCODE -ne 0) { throw 'Flutter tests failed' }
  & $Flutter build windows --release --no-pub
  if ($LASTEXITCODE -ne 0) { throw 'Native Windows build failed; check flutter doctor -v and Visual Studio C++ workload' }
  $bundle = Join-Path $projectRoot 'build\windows\x64\runner\Release'
  $runtime = Join-Path $bundle 'runtime'
  New-Item -ItemType Directory -Path $runtime -Force | Out-Null
  foreach ($name in @('gullix-core.exe','gullix-init.exe')) {
    Copy-Item -LiteralPath (Join-Path $projectRoot "runtime\$name") -Destination (Join-Path $runtime $name) -Force
  }
  $wintun = Join-Path $projectRoot '..\gullix-source\Gullix-core-main\wintun.dll'
  if (Test-Path -LiteralPath $wintun) { Copy-Item -LiteralPath $wintun -Destination (Join-Path $runtime 'wintun.dll') -Force }
  foreach ($name in @('LICENSE','THIRD_PARTY_NOTICES.md')) { Copy-Item -LiteralPath (Join-Path $projectRoot $name) -Destination $bundle -Force }
  $distribution = Join-Path $projectRoot 'dist'
  New-Item -ItemType Directory -Path $distribution -Force | Out-Null
  Compress-Archive -Path (Join-Path $bundle '*') -DestinationPath (Join-Path $distribution "Gullix-$version-windows-x64.zip") -Force
  if (-not $BundleOnly) { & (Join-Path $PSScriptRoot 'build-installer.ps1') -Compiler $InstallerCompiler -Version $version }
  Write-Output (Join-Path $distribution "Gullix-$version-windows-x64.zip")
} finally { Pop-Location }
