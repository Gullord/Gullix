param([string]$Flutter = 'flutter')
$ErrorActionPreference = 'Stop'
Push-Location (Split-Path $PSScriptRoot -Parent)
try { & $Flutter run -d web-server --web-hostname 127.0.0.1 --web-port 4173 } finally { Pop-Location }
