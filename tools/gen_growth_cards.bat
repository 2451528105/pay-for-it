@echo off
setlocal
cd /d "%~dp0.."
echo Generating growth card JSON...
py tools\xlsx_to_growth_cards.py --all
if errorlevel 1 (
	echo FAILED
	exit /b 1
)
echo DONE
