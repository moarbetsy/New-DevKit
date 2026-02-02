param(
  [string]$Prefix = "$HOME\.local\bin"
)

$ErrorActionPreference = "Stop"
New-Item -ItemType Directory -Force -Path $Prefix | Out-Null

$Root = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
Push-Location $Root
try {
  go build -o devkit.exe .\cmd\devkit
  Copy-Item -Force .\devkit.exe (Join-Path $Prefix "devkit.exe")
  Write-Host "Installed: $(Join-Path $Prefix 'devkit.exe')"
  Write-Host "Make sure $Prefix is on your PATH."
} finally {
  Pop-Location
}
