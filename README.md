# Speaking Hearts

**Speaking Hearts** is a real-time speech-to-speech translation system designed for use in ceremonial and offline environments. It leverages high-performance concurrency and state-of-the-art AI models to provide low-latency translations and synthetic speech.

## Core Architecture

The project utilizes a **Polyglot AI Architecture** to balance performance, portability, and Windows compatibility as well:

*   **Go Orchestrator:** The central "brain" of the system, written in Go. It manages high-concurrency audio acquisition, WebSocket distribution, and Fragmented Recording. It integrates `whisper.cpp` natively via CGO for real-time Speech-to-Text (STT).
*   **Python Inference Service:** A lightweight FastAPI-based microservice that handles heavy tensor-based inference for NLLB-200 translation and Piper TTS synthesis.
*   **Inter-Process Communication:** The Go engine and Python service communicate over local loopback using structured JSON and raw audio streams (WAV).

For a detailed breakdown of architectural decisions, see the [ADR documentation](docs/architecture/decisions/).

## Getting Started

To set up the development environment and run the system, please refer to the [Setup Guide](docs/SETUP.md).

## Project Structure

*   `cmd/server`: The primary Go backend server.
*   `cmd/translator`: The Python AI inference microservice.
*   `ai_models`: Local storage for ONNX models and Whisper weights.
*   `web`: Vanilla JS dashboard and subtitle display.
*   `models`: Shared data structures and definitions.