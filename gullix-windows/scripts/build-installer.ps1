param([string]$Compiler = '', [string]$Version = '0.2.0')
$ErrorActionPreference = 'Stop'
$projectRoot = Split-Path $PSScriptRoot -Parent
$bundle = Join-Path $projectRoot 'build\windows\x64\runner\Release'
foreach ($required in @('gullix_desktop.exe','flutter_windows.dll','data\icudtl.dat','runtime\gullix-core.exe','runtime\gullix-init.exe')) {
  if (-not (Test-Path -LiteralPath (Join-Path $bundle $required))) { throw "Release bundle incomplete: $required. Run build-windows.ps1 first." }
}
if (-not $Compiler) {
  $command = Get-Command 'ISCC.exe' -ErrorAction SilentlyContinue
  if ($command) { $Compiler = $command.Source }
  else {
    foreach ($candidate in @("${env:ProgramFiles(x86)}\Inno Setup 6\ISCC.exe", "$env:LOCALAPPDATA\Programs\Inno Setup 6\ISCC.exe")) {
      if (Test-Path -LiteralPath $candidate) { $Compiler = $candidate; break }
    }
  }
}
if (-not $Compiler) { throw 'Inno Setup 6 compiler is required to produce the EXE installer; supply -Compiler with its ISCC.exe path.' }
$output = Join-Path $projectRoot 'dist'
New-Item -ItemType Directory -Path $output -Force | Out-Null
& $Compiler "/DAppVersion=$Version" "/DReleaseRoot=$bundle" "/DOutputRoot=$output" (Join-Path $projectRoot 'installer\Gullix.iss')
if ($LASTEXITCODE -ne 0) { throw 'Installer compilation failed' }
$installer = Join-Path $output 'Gullix-Windows-Setup.exe'
if (-not (Test-Path -LiteralPath $installer)) { throw 'Installer output missing' }
Get-FileHash -LiteralPath $installer -Algorithm SHA256 | Format-List
Write-Output $installer
