@echo off
chcp 65001 >nul
cd /d "%~dp0"

echo 正在以开发模式启动（含前端热更新）...
wails dev
if errorlevel 1 (
    echo.
    echo 启动失败，请检查上方错误信息。
    pause
)
