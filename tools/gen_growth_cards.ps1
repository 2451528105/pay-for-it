# One-click: growth_cards_low/medium/high.xlsx -> json
$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
Set-Location $Root

Write-Host "Generating growth card JSON..." -ForegroundColor Cyan
py tools\xlsx_to_growth_cards.py --all
if ($LASTEXITCODE -ne 0) {
	Write-Host "FAILED, exit=$LASTEXITCODE" -ForegroundColor Red
	exit $LASTEXITCODE
}
Write-Host "DONE" -ForegroundColor Green
