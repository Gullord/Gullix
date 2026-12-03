param(
  [Parameter(Mandatory)][string]$AndroidSdk,
  [string]$JavaHome = $env:JAVA_HOME,
  [string]$Flutter = 'flutter',
  [string]$Go = 'go',
  [switch]$Offline
)
$ErrorActionPreference = 'Stop'
$client = Split-Path $PSScriptRoot -Parent
$core = Join-Path (Split-Path $client -Parent) 'gullix-source/Gullix-core-main'
$AndroidSdk = (Resolve-Path -LiteralPath $AndroidSdk).Path
$JavaHome = (Resolve-Path -LiteralPath $JavaHome).Path
$windowsHost = [Environment]::OSVersion.Platform -eq [PlatformID]::Win32NT
$ndkHost = if ($windowsHost) { 'windows-x86_64' } elseif ($IsLinux) { 'linux-x86_64' } else { 'darwin-x86_64' }
$clangDirectory = Join-Path $AndroidSdk "ndk/28.2.13676358/toolchains/llvm/prebuilt/$ndkHost/bin"
$clangExtension = if ($windowsHost) { '.cmd' } else { '' }
$flutterCommand = (Get-Command $Flutter).Source
$goCommand = (Get-Command $Go).Source
$abis = @{ 'arm64-v8a' = @('arm64', 'aarch64-linux-android'); 'x86_64' = @('amd64', 'x86_64-linux-android') }
$executables = @{ 'core' = '.'; 'init' = './cmd/init' }
$variables = @('ANDROID_HOME', 'ANDROID_SDK_ROOT', 'JAVA_HOME', 'GOOS', 'GOARCH', 'CGO_ENABLED', 'CC')
$previous = @{}
foreach ($name in $variables) { $previous[$name] = [Environment]::GetEnvironmentVariable($name, 'Process') }
try {
  $env:ANDROID_HOME = $AndroidSdk
  $env:ANDROID_SDK_ROOT = $AndroidSdk
  $env:JAVA_HOME = $JavaHome
  $env:GOOS = 'android'
  $env:CGO_ENABLED = '1'
  Push-Location $core
  try {
    foreach ($abi in $abis.Keys) {
      $env:GOARCH, $target = $abis[$abi]
      $env:CC = Join-Path $clangDirectory "${target}24-clang$clangExtension"
      if (-not (Test-Path -LiteralPath $env:CC)) { throw "Android NDK compiler is missing: $env:CC" }
      $destination = Join-Path $client "android/app/src/main/jniLibs/$abi"
      New-Item -ItemType Directory -Path $destination -Force | Out-Null
      foreach ($name in $executables.Keys) {
        $binary = Join-Path $destination "libgullix_$name.so"
        # anet v0.0.5 requires its documented linker flag for Android interface discovery.
        & $goCommand build -trimpath '-ldflags=-s -w -checklinkname=0' -o $binary $executables[$name]
        if ($LASTEXITCODE -ne 0) { throw "Go Android build failed: $name ($abi)" }
      }
    }
  } finally { Pop-Location }
  foreach ($name in @('GOOS', 'GOARCH', 'CGO_ENABLED', 'CC')) { [Environment]::SetEnvironmentVariable($name, $previous[$name], 'Process') }
  Push-Location $client
  try {
    if ($Offline) { & $flutterCommand pub get --offline } else { & $flutterCommand pub get }
    if ($LASTEXITCODE -ne 0) { throw 'Flutter dependency resolution failed' }
    $version = ([regex]::Match((Get-Content pubspec.yaml -Raw), '(?m)^version:\s*([^+\s]+)')).Groups[1].Value
    if (-not $version) { throw 'Missing application version' }
    & $flutterCommand build apk --release --no-pub --target-platform android-arm64,android-x64 "--dart-define=GULLIX_VERSION=$version"
    if ($LASTEXITCODE -ne 0) { throw 'Android APK build failed' }
    $distribution = Join-Path $client 'dist'
    New-Item -ItemType Directory -Path $distribution -Force | Out-Null
    $apk = Join-Path $distribution "Gullix-$version-android-unsigned.apk"
    Copy-Item -LiteralPath 'build/app/outputs/flutter-apk/app-release.apk' -Destination $apk -Force
    Get-Item -LiteralPath $apk
  } finally { Pop-Location }
} finally {
  foreach ($name in $variables) { [Environment]::SetEnvironmentVariable($name, $previous[$name], 'Process') }
}
