#!/bin/bash

echo "============================================================"
echo "Speaking Hearts - Automated Setup (Linux/Mac)"
echo "============================================================"
echo

# 1. Create and initialize Python virtual environment
echo "[*] Initializing Python virtual environment..."
if [ ! -d "venv" ]; then
    python3 -m venv venv
    echo "[+] Created virtual environment in venv/"
else
    echo "[!] Virtual environment already exists."
fi

# 2. Activate venv and install dependencies
echo "[*] Installing Python dependencies..."
source venv/bin/activate
pip install --upgrade pip
pip install -r cmd/translator/requirements.txt
if [ $? -ne 0 ]; then
    echo "[!] Error: Failed to install Python dependencies."
    exit 1
fi

# 3. Run voice model setup
echo "[*] Downloading Piper TTS voice cartridges..."
python3 download_models.py
if [ $? -ne 0 ]; then
    echo "[!] Error: Voice model setup failed."
    exit 1
fi

# 4. Compile Go binary via CGO
echo "[*] Compiling Go orchestrator via CGO..."
echo "[!] Ensure build-essential or base-devel is installed."
export CGO_ENABLED=1
go build -o speaking_server cmd/server/main.go
if [ $? -ne 0 ]; then
    echo "[!] Error: Go compilation failed."
    exit 1
fi

echo
echo "============================================================"
echo "Setup Complete Successfully!"
echo "============================================================"
echo
echo "To start the system:"
echo "1. In terminal A: source venv/bin/activate && python3 cmd/translator/app.py"
echo "2. In terminal B: ./speaking_server"
echo
