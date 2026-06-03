#!/bin/bash

echo "============================================================"
echo "Speaking Hearts - Project Cleanup Utility (Linux/Mac)"
echo "============================================================"
echo

read -p "Delete compiled Go binaries (speaking_server)? [y/N]: " CLEAN_BIN
if [[ $CLEAN_BIN =~ ^[Yy]$ ]]; then
    if [ -f speaking_server ]; then
        rm speaking_server
        echo "[+] Deleted speaking_server"
    else
        echo "[-] speaking_server not found."
    fi
fi

read -p "Delete downloaded AI models (ai_models/voices/*)? [y/N]: " CLEAN_MODELS
if [[ $CLEAN_MODELS =~ ^[Yy]$ ]]; then
    if [ -d ai_models/voices ]; then
        rm -rf ai_models/voices/*
        echo "[+] Deleted files in ai_models/voices/"
    else
        echo "[-] ai_models/voices/ not found."
    fi
fi

read -p "Delete Python virtual environment (venv/)? [y/N]: " CLEAN_VENV
if [[ $CLEAN_VENV =~ ^[Yy]$ ]]; then
    if [ -d venv ]; then
        rm -rf venv
        echo "[+] Deleted venv/ directory."
    else
        echo "[-] venv/ not found."
    fi
fi

echo
echo "Cleanup process complete."
