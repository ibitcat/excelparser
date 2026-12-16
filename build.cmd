@echo off
setlocal enabledelayedexpansion

:: 设置变量
set PROJECT_NAME=excelparser
set OUTPUT_DIR=bin
set OUTPUT_EXE=%PROJECT_NAME%.exe
set OUTPUT_CLI=%PROJECT_NAME%_cli.exe

:: 创建输出目录
echo [1/6] Creating output directory...
if not exist %OUTPUT_DIR% mkdir %OUTPUT_DIR%

:: Check Go environment
echo [2/6] Checking Go environment...
go version
if %errorlevel% neq 0 (
    echo Error: Go environment is not properly configured
    pause
    exit /b 1
)

:: Download dependencies (if needed)
echo [3/6] Downloading dependencies...
go mod download
if %errorlevel% neq 0 (
    echo Warning: There may be issues downloading dependencies, but continuing compilation...
)

:: Build Viva GUI application
echo [4/6] Building Viva GUI application...
go build -trimpath -ldflags "-w -s -H windowsgui" -o %OUTPUT_DIR%\%OUTPUT_EXE% .
if %errorlevel% equ 0 (
    echo GUI build succeeded!
) else (
    echo Error: GUI build failed, please check the Go output for details
    pause
    exit /b 1
)

:: Build console (CLI) application
echo [5/6] Building CLI application...
go build -tags cli -trimpath -ldflags "-w -s" -o %OUTPUT_DIR%\%OUTPUT_CLI% .
if %errorlevel% equ 0 (
    echo CLI build succeeded!
) else (
    echo Error: CLI build failed, please check the Go output for details
    pause
    exit /b 1
)

:: Use UPX to compress executable files (optional)
echo [6/6] Using UPX to compress executable files (optional)...
upx --best --lzma %OUTPUT_DIR%\%OUTPUT_CLI% >nul 2>&1
if %errorlevel% equ 0 (
    echo UPX compression succeeded!
) else (
    echo UPX compression skipped (UPX not installed or failed)
)

:: Display file information
echo.
echo ========================================
echo Build succeeded!
echo ========================================
echo Executable files:
for %%I in (%OUTPUT_DIR%\%OUTPUT_EXE%) do echo   %%~fI  (%%~zI bytes)
for %%I in (%OUTPUT_DIR%\%OUTPUT_CLI%) do echo   %%~fI  (%%~zI bytes)
echo.

:: Run the GUI application
echo Starting the application...
echo ========================================
start "" "%OUTPUT_DIR%\%OUTPUT_EXE%"
pause
