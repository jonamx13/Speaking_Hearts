# ADR 008: Polyglot AI Architecture - Go Orchestrator and Python Inference

## Status
Accepted

## Context
Integrating state-of-the-art AI models for translation (NLLB-200) and text-to-speech (Piper) directly into the Go-based "Speaking Hearts" engine presented significant technical hurdles. While Speech-to-Text (STT) via `whisper.cpp` was successfully integrated using CGO, the libraries required for NLLB-200 (CTranslate2) and Piper TTS involve complex tensor-processing dependencies. Attempting to bind these natively in Go resulted in extremely large binaries, broken portability, and severe compatibility issues on Windows systems.

## Decision
We implemented a **local polyglot microservice architecture**. 
*   **Go Engine:** Serves as the primary orchestrator, managing high-concurrency audio acquisition, WebSocket distribution, Fragmented Recording, and STT (via CGO/Whisper).
*   **Python Inference Service:** A lightweight FastAPI-based service handles the heavy lifting for NLLB-200 translation and Piper TTS synthesis.
*   **Inter-Process Communication:** The two layers communicate over local loopback (HTTP) using structured JSON for requests and raw byte streams (WAV) for synthesized audio responses.

## Rationale
*   **Dependency Isolation:** By moving NLLB and Piper to Python, we isolate their massive C++ and tensor-based dependencies (e.g., ONNX Runtime, CTranslate2) from the Go build pipeline. This keeps the Go binary manageable and ensures it remains portable across Windows and Linux.
*   **Ecosystem Alignment:** Python remains the industry standard for AI inference. Leveraging libraries like `ctranslate2` and `piper-tts` in their native Python environment is significantly more stable than attempting to manage their complex memory structures via CGO.
*   **Concurrency Management:** This architecture solves Python's Global Interpreter Lock (GIL) limitations by offloading all IO-bound orchestration (WebSockets, storage) to Go's goroutines, while the Python service focuses purely on compute-intensive inference.
*   **Model Hot-Swapping:** Decoupling the AI inference into a separate service allows us to update or swap translation and TTS models without recompiling or restarting the primary Go engine.

## Consequences
*   **Environment Management:** Developers must maintain two separate execution environments (Go 1.24+ and Python 3.10+). This increases the setup complexity, which is mitigated by the `setup_voices.py` script and the project `Makefile`.
*   **Network Overhead:** Communication over local HTTP introduces a marginal latency overhead compared to native CGO calls. However, given that translation and TTS are already high-latency operations, this overhead is negligible in the context of real-time ceremonial processing.
*   **Memory Footprint:** Running a Python interpreter alongside the Go engine increases the total RAM requirements of the system, a trade-off accepted to ensure Windows compatibility and architectural stability.
