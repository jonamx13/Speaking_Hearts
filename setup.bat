@echo off
setlocal EnableDelayedExpansion

echo ============================================================
echo Speaking Hearts - Automated Setup (Windows)
echo ============================================================
echo.

:: 1. Create and initialize Python virtual environment
echo [*] Initializing Python virtual environment...
if not exist venv (
    python -m venv venv
    echo [+] Created virtual environment in venv/
) else (
    echo [!] Virtual environment already exists.
)

:: 2. Activate venv and install dependencies
echo [*] Installing Python dependencies...
call venv\Scripts\activate
python -m pip install --upgrade pip
pip install -r cmd/translator/requirements.txt
if %ERRORLEVEL% neq 0 (
    echo [!] Error: Failed to install Python dependencies.
    exit /b %ERRORLEVEL%
)

:: 3. Run voice model setup
echo [*] Downloading Piper TTS voice cartridges...
python download_models.py
if %ERRORLEVEL% neq 0 (
    echo [!] Error: Voice model setup failed.
    exit /b %ERRORLEVEL%
)

:: 4. Compile Go binary via CGO
echo [*] Compiling Go orchestrator via CGO...
echo [!] Ensure TDM-GCC or MinGW-w64 is in your PATH.
set CGO_ENABLED=1
go build -o speaking_server.exe cmd/server/main.go
if %ERRORLEVEL% neq 0 (
    echo [!] Error: Go compilation failed.
    exit /b %ERRORLEVEL%
)

echo.
echo ============================================================
echo Setup Complete Successfully!
echo ============================================================
echo.
echo To start the system:
echo 1. In terminal A: call venv\Scripts\activate ^&^& python cmd/translator/app.py
echo 2. In terminal B: ./speaking_server.exe
echo.
pause
