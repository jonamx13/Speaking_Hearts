"""
Speaking Hearts - Model Dependency Downloader
Automates the retrieval of heavy neural network models for offline STT and TTS processing.
All files are saved to localized directories ignored by version control.
"""

import os
import urllib.request
import sys

# Target directory structures
VOICE_DIR = "ai_models/voices"
WHISPER_DIR = "ai_models"

# Remote repository sources (Stable release versions)
PIPER_BASE_URL = "https://huggingface.co/rhasspy/piper-voices/resolve/v1.0.0/"
WHISPER_URL = "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-base.bin"

# Mapping for multilingual Piper TTS cartridges
VOICE_CARTRIDGES = {
    "es": "es/es_ES/carlfm/x_low/es_ES-carlfm-x_low",
    "en": "en/en_US/lessac/medium/en_US-lessac-medium",
    "de": "de/de_DE/kerstin/low/de_DE-kerstin-low",
    "ru": "ru/ru_RU/dmitri/medium/ru_RU-dmitri-medium",
    "fr": "fr/fr_FR/upmc/medium/fr_FR-upmc-medium"
}

def download_file(url: str, destination: str):
    """Downloads a file via HTTP payload streaming if it does not exist locally."""
    if os.path.exists(destination):
        print(f"[SKIP] Asset already exists locally: {destination}")
        return

    print(f"[FETCH] Downloading: {url} -> {destination}")
    try:
        def progress_callback(count, block_size, total_size):
            progress = int(count * block_size * 100 / total_size)
            sys.stdout.write(f"\rProgress: {min(100, progress)}%")
            sys.stdout.flush()

        urllib.request.urlretrieve(url, destination, reporthook=progress_callback)
        print("\n[SUCCESS] Download complete.")
    except Exception as e:
        print(f"\n[ERROR] Failed to fetch asset from remote source: {e}")
        sys.exit(1)

def main():
    print("=== Initializing Automated Asset Dependency Retrieval ===")
    
    os.makedirs(VOICE_DIR, exist_ok=True)
    os.makedirs(WHISPER_DIR, exist_ok=True)

    print("\nProcessing Speech-to-Text (STT) dependencies...")
    whisper_dest = os.path.join(WHISPER_DIR, "ggml-base.bin")
    download_file(WHISPER_URL, whisper_dest)

    print("\nProcessing Text-to-Speech (TTS) dependencies...")
    for lang, path in VOICE_CARTRIDGES.items():
        filename = path.split("/")[-1]
        for extension in [".onnx", ".onnx.json"]:
            target_file = f"{filename}{extension}"
            url = f"{PIPER_BASE_URL}{path}{extension}"
            destination = os.path.join(VOICE_DIR, target_file)
            download_file(url, destination)

    print("\n=== All Neural Model Dependencies Successfully Configured ===")

if __name__ == "__main__":
    main()