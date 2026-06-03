@echo off
setlocal EnableDelayedExpansion

echo ============================================================
echo Speaking Hearts - Project Cleanup Utility (Windows)
echo ============================================================
echo.

set /p CLEAN_BIN="Delete compiled Go binaries (speaking_server.exe)? [y/N]: "
if /i "!CLEAN_BIN!"=="y" (
    if exist speaking_server.exe (
        del speaking_server.exe
        echo [+] Deleted speaking_server.exe
    ) else (
        echo [-] speaking_server.exe not found.
    )
)

set /p CLEAN_MODELS="Delete downloaded AI models (ai_models/voices/*)? [y/N]: "
if /i "!CLEAN_MODELS!"=="y" (
    if exist ai_models\voices (
        del /q ai_models\voices\*
        echo [+] Deleted files in ai_models\voices\
    ) else (
        echo [-] ai_models\voices\ not found.
    )
)

set /p CLEAN_VENV="Delete Python virtual environment (venv/)? [y/N]: "
if /i "!CLEAN_VENV!"=="y" (
    if exist venv (
        rmdir /s /q venv
        echo [+] Deleted venv/ directory.
    ) else (
        echo [-] venv/ not found.
    )
)

echo.
echo Cleanup process complete.
pause
