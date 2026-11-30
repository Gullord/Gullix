param([string]$Flutter = 'flutter', [string]$Go = 'go', [string]$InstallerCompiler = '', [string]$WintunArchive = '', [switch]$BundleOnly, [switch]$Offline, [ValidateSet('amd64','arm64')][string]$Architecture = 'amd64')
$ErrorActionPreference = 'Stop'
$projectRoot = Split-Path $PSScriptRoot -Parent
$flutterCommand = Get-Command $Flutter -ErrorAction SilentlyContinue
if (-not $flutterCommand) { throw 'Flutter SDK not found; pass -Flutter with flutter.bat path.' }
$Flutter = $flutterCommand.Source
$dart = Join-Path (Split-Path $Flutter -Parent) 'cache\dart-sdk\bin\dart.exe'
if (-not (Test-Path -LiteralPath $dart)) { throw 'Dart SDK missing; run flutter doctor first.' }
$versionLine = Get-Content -LiteralPath (Join-Path $projectRoot 'pubspec.yaml') | Where-Object { $_ -match '^version:' } | Select-Object -First 1
$version = (($versionLine -replace '^version:\s*','') -split '\+')[0]
$flutterArch = if ($Architecture -eq 'amd64') { 'x64' } else { 'arm64' }
$hostArchitecture = [System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString().ToLowerInvariant()
$expectedHost = if ($Architecture -eq 'amd64') { 'x64' } else { 'arm64' }
if ($hostArchitecture -ne $expectedHost) { throw "Flutter Windows release must run on a native $expectedHost host; current host is $hostArchitecture." }
& (Join-Path $PSScriptRoot 'build-core.ps1') -Go $Go -Architecture $Architecture
Push-Location $projectRoot
try {
  [string[]]$pubOptions = if ($Offline) { '--offline' } else { @() }
  & $Flutter pub get @pubOptions
  if ($LASTEXITCODE -ne 0) { throw 'Dependency resolution failed' }
  # Analyze through Dart directly to avoid depending on the Flutter LSP transport.
  & $dart analyze --fatal-infos
  if ($LASTEXITCODE -ne 0) { throw 'Analysis failed' }
  & $Flutter test --no-pub
  if ($LASTEXITCODE -ne 0) { throw 'Flutter tests failed' }
  & $Flutter build windows --release --no-pub "--dart-define=GULLIX_VERSION=$version"
  if ($LASTEXITCODE -ne 0) { throw 'Native Windows build failed; check flutter doctor -v and Visual Studio C++ workload' }
  $bundle = Join-Path $projectRoot "build\windows\$flutterArch\runner\Release"
  $runtime = Join-Path $bundle 'runtime'
  New-Item -ItemType Directory -Path $runtime -Force | Out-Null
  foreach ($name in @('gullix-core.exe','gullix-init.exe')) {
    Copy-Item -LiteralPath (Join-Path $projectRoot "runtime\$name") -Destination (Join-Path $runtime $name) -Force
  }
  # Official signed drivers, selected by CPU and verified before extraction.
  $driverStage = Join-Path $projectRoot 'build/wintun-0.14.1'
  New-Item -ItemType Directory -Path $driverStage -Force | Out-Null
  $driverZip = Join-Path $driverStage 'wintun.zip'
  if ($WintunArchive) {
    Copy-Item -LiteralPath $WintunArchive -Destination $driverZip -Force
  } else {
    Invoke-WebRequest -Uri 'https://www.wintun.net/builds/wintun-0.14.1.zip' -OutFile $driverZip
  }
  if ((Get-FileHash -LiteralPath $driverZip -Algorithm SHA256).Hash.ToLowerInvariant() -ne '07c256185d6ee3652e09fa55c0b673e2624b565e02c4b9091c79ca7d2f24ef51') {
    throw 'Wintun archive digest mismatch'
  }
  Expand-Archive -LiteralPath $driverZip -DestinationPath $driverStage -Force
  Copy-Item -LiteralPath (Join-Path $driverStage "wintun/bin/$Architecture/wintun.dll") -Destination (Join-Path $runtime 'wintun.dll') -Force
  Copy-Item -LiteralPath (Join-Path $driverStage 'wintun/LICENSE.txt') -Destination (Join-Path $bundle 'WINTUN-LICENSE.txt') -Force
  foreach ($name in @('LICENSE','THIRD_PARTY_NOTICES.md')) { Copy-Item -LiteralPath (Join-Path $projectRoot $name) -Destination $bundle -Force }
  # Refuse to ship a DLL or executable for another CPU architecture.
  $expectedMachine = if ($Architecture -eq 'arm64') { 0xAA64 } else { 0x8664 }
  foreach ($file in Get-ChildItem -LiteralPath $bundle -Recurse -File | Where-Object { $_.Extension -in @('.exe', '.dll') }) {
    $stream = [IO.File]::OpenRead($file.FullName)
    $reader = [IO.BinaryReader]::new($stream)
    try {
      $stream.Position = 0x3c
      $peOffset = $reader.ReadUInt32()
      $stream.Position = $peOffset
      if ($reader.ReadUInt32() -ne 0x00004550 -or $reader.ReadUInt16() -ne $expectedMachine) {
        throw "Wrong architecture in Windows $Architecture package: $($file.Name)"
      }
    } finally { $reader.Dispose(); $stream.Dispose() }
  }
  $distribution = Join-Path $projectRoot 'dist'
  New-Item -ItemType Directory -Path $distribution -Force | Out-Null
  Compress-Archive -Path (Join-Path $bundle '*') -DestinationPath (Join-Path $distribution "Gullix-$version-windows-$Architecture.zip") -Force
  if (-not $BundleOnly) {
    & (Join-Path $PSScriptRoot 'build-installer.ps1') -Compiler $InstallerCompiler -Version $version -Architecture $Architecture
    if ($Architecture -eq 'amd64') {
      Copy-Item (Join-Path $distribution 'Gullix-Windows-amd64-Setup.exe') (Join-Path $distribution 'Gullix-Windows-Setup.exe') -Force
    }
  }
  Write-Output (Join-Path $distribution "Gullix-$version-windows-$Architecture.zip")
} finally { Pop-Location }
