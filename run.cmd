@echo off
setlocal
chcp 65001 >nul
pushd "%~dp0" || (
    echo Не удалось открыть папку скрипта.
    pause
    exit /b 1
)
if not exist ".\main.exe" (
    echo Поместите run-main.cmd рядом с main.exe.
    goto failed
)
if not exist "data\FDM_PLAplus_213_raw (1).csv" (
    echo Не найден файл "data\FDM_PLAplus_213_raw (1).csv"
    goto failed
)
".\main.exe"
if not "%errorlevel%"=="0" (
    echo Ошибка при выполнении main.exe. Код %errorlevel%
    goto failed
)
if not exist "results\pareto_front.png" (
    echo График не найден.
    goto failed
)
echo График сохранён в "%CD%\results\pareto_front.png"
start "" "results\pareto_front.png"
if errorlevel 1 goto failed
popd
pause
exit /b 0

:failed
popd
pause
exit /b 1
