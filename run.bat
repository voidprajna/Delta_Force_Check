@echo off
chcp 65001 >nul
cd /d "%~dp0"

echo 正在启动 DeltaForceCheck...
go run -tags production .
if errorlevel 1 (
    echo.
    echo 启动失败，请检查上方错误信息。
    pause
)
