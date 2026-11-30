param([string]$BuildRoot = (Join-Path ([IO.Path]::GetTempPath()) ('GullixRelease-' + [guid]::NewGuid().ToString('N'))), [string]$Flutter = 'flutter', [string]$WintunArchive = '', [switch]$Offline)
$ErrorActionPreference = 'Stop'
$workspace = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..\..'))
$BuildRoot = [IO.Path]::GetFullPath($BuildRoot)
if (-not (Get-Command $Flutter -ErrorAction SilentlyContinue)) { throw 'Flutter SDK not found; pass -Flutter with flutter.bat path.' }
if ($BuildRoot -match '[^\x00-\x7F]' -or $BuildRoot.TrimEnd('\') -eq [IO.Path]::GetPathRoot($BuildRoot).TrimEnd('\')) { throw 'Choose a dedicated ASCII build directory, not a drive root.' }
$sourcePrefix = $workspace.TrimEnd('\') + '\'
$buildPrefix = $BuildRoot.TrimEnd('\') + '\'
if ($buildPrefix.StartsWith($sourcePrefix, [StringComparison]::OrdinalIgnoreCase) -or $sourcePrefix.StartsWith($buildPrefix, [StringComparison]::OrdinalIgnoreCase)) {
  throw 'BuildRoot must be outside the source workspace and must not contain it.'
}
New-Item -ItemType Directory -Path $BuildRoot -Force | Out-Null
foreach ($relative in @('gullix-windows', 'gullix-source\Gullix-core-main')) {
  $source = Join-Path $workspace $relative
  $destination = Join-Path $BuildRoot $relative
  # Copy source only. Never mirror/delete the original workspace.
  & robocopy $source $destination /E /XJ /XD build dist runtime data ephemeral .dart_tool .git .idea /XF *.pem *.key *.db *.log *.exe *.dll /NJH /NJS /NP /NFL /NDL
  if ($LASTEXITCODE -ge 8) { throw "Source staging failed: $relative" }
}
$core = Join-Path $workspace 'gullix-source\Gullix-core-main'
$stagedCore = Join-Path $BuildRoot 'gullix-source\Gullix-core-main'
if (Test-Path -LiteralPath (Join-Path $core 'wintun.dll')) { Copy-Item -LiteralPath (Join-Path $core 'wintun.dll') -Destination $stagedCore -Force }
& (Join-Path $BuildRoot 'gullix-windows\scripts\build-windows.ps1') -Flutter $Flutter -WintunArchive $WintunArchive -Offline:$Offline
$output = Join-Path $workspace 'gullix-windows\dist'
New-Item -ItemType Directory -Path $output -Force | Out-Null
Copy-Item -Path (Join-Path $BuildRoot 'gullix-windows\dist\*') -Destination $output -Force
Write-Output $output
