# One-click: data/*.xlsx -> client/data/*.json and server/data/*.json
$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
Set-Location $Root

Write-Host "Generating client growth card JSON..." -ForegroundColor Cyan
py client\tools\xlsx_to_growth_cards.py --all
if ($LASTEXITCODE -ne 0) {
	Write-Host "FAILED, exit=$LASTEXITCODE" -ForegroundColor Red
	exit $LASTEXITCODE
}

Write-Host "Generating server growth card JSON..." -ForegroundColor Cyan
py server\data\xlsx_to_growth_cards.py --all
if ($LASTEXITCODE -ne 0) {
	Write-Host "FAILED, exit=$LASTEXITCODE" -ForegroundColor Red
	exit $LASTEXITCODE
}

Write-Host "DONE" -ForegroundColor Green
