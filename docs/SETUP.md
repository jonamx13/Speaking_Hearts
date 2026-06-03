# Setup Instructions

This guide provides the necessary steps to set up the **Speaking Hearts** development environment. The system utilizes a polyglot architecture requiring both Go and Python environments.

## System Requirements

Before beginning the installation, ensure your machine meets the following requirements:

1.  **Go 1.21+**: Required for the core orchestrator and STT engine.
2.  **Python 3.10+**: Required for the NLLB-200 and Piper TTS inference service.
3.  **C++ Compiler**: Necessary for compiling `whisper.cpp` via CGO.
    *   **Windows**: [TDM-GCC](https://jmeubank.github.io/tdm-gcc/) or [MinGW-w64](https://www.mingw-w64.org/) is recommended.
    *   **Linux**: `build-essential` (Ubuntu/Debian) or `base-devel` (Arch).
    *   **macOS**: Xcode Command Line Tools (`xcode-select --install`).

---

## Automated Installation

The project includes setup scripts to automate dependency installation and model downloads. These scripts will create a **Python virtual environment** (`venv/`) to isolate dependencies.

### Windows
Run the following command:
```batch
setup.bat
```

### Linux / macOS
Ensure the script is executable and run it:
```bash
chmod +x setup.sh
./setup.sh
```

**What these scripts do:**
*   **Virtual Environment:** Create a `venv/` directory and install dependencies from `cmd/translator/requirements.txt` (including `sentencepiece` and `ctranslate2`).
*   **AI Models:** Run `setup_voices.py` to download the required `.onnx` voice cartridges for Piper TTS.
*   **Compilation:** Compile the Go server binary (`speaking_server`) using **CGO**. This requires a working C++ compiler (GCC) in your system `PATH`.

---

## Cleaning the Workspace

If you need to reset the environment or remove heavy artifacts, use the interactive cleaning scripts:

*   **Windows:** `clean.bat`
*   **Linux/Mac:** `clean.sh`

These scripts will ask for confirmation before deleting:
*   Compiled binaries (`speaking_server`).
*   Downloaded AI models in `ai_models/voices/`.
*   The Python virtual environment (`venv/`).

---

## Running the System

Due to the polyglot architecture, the system requires two active terminal sessions.

### 1. Start the AI Inference Service
In the first terminal, activate the virtual environment and start the Python microservice:

**Windows:**
```batch
call venv\Scripts\activate
python cmd/translator/app.py
```

**Linux/Mac:**
```bash
source venv/bin/activate
python3 cmd/translator/app.py
```

### 2. Start the Go Orchestrator
In the second terminal, run the compiled binary:

**Windows:**
```batch
./speaking_server.exe
```

**Linux/Mac:**
```bash
./speaking_server
```

---

## Verification

Once both services are running:
1.  Open your browser and navigate to `http://localhost:8080/dashboard.html`.
2.  The dashboard should indicate that it is connected to the backend.
3.  The Python service logs should show successful loading of the NLLB and Piper models.

---

## Troubleshooting

*   **CGO Compilation Errors**: Ensure your C++ compiler (e.g., GCC) is in your system `PATH`.
*   **Python Dependency Issues**: On some systems, you may need to install `portaudio` development headers (e.g., `sudo apt install libasound2-dev`).
*   **Model Download Failures**: If the automated script fails to download models, you can manually run `python setup_voices.py`.
