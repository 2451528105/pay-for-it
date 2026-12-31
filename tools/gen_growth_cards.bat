@echo off
setlocal
cd /d "%~dp0.."
echo Generating client growth card JSON...
py client\tools\xlsx_to_growth_cards.py --all
if errorlevel 1 (
	echo FAILED
	exit /b 1
)
echo Generating server growth card JSON...
py server\data\xlsx_to_growth_cards.py --all
if errorlevel 1 (
	echo FAILED
	exit /b 1
)
echo DONE
