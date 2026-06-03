import os
import urllib.request

# Catalogue voices starter pack ("The onnx cartridges")
voices = {
    "es": "es/es_ES/carlfm/x_low/es_ES-carlfm-x_low",
    "en": "en/en_US/lessac/medium/en_US-lessac-medium",
    "de": "de/de_DE/kerstin/low/de_DE-kerstin-low",
    "ru": "ru/ru_RU/dmitri/medium/ru_RU-dmitri-medium",
    "fr": "fr/fr_FR/upmc/medium/fr_FR-upmc-medium"
}

# We use 1.0.0, the stable release
base_url = "https://huggingface.co/rhasspy/piper-voices/resolve/v1.0.0/"
os.makedirs("ai_models/voices", exist_ok=True)

print("Starting cartridges download...")
for lang, path in voices.items():
    file_name = path.split("/")[-1]
    for ext in [".onnx", ".onnx.json"]:
        url = f"{base_url}{path}{ext}"
        dest = f"ai_models/voices/{file_name}{ext}"
        if not os.path.exists(dest):
            print(f"Downloading {file_name}{ext}...")
            urllib.request.urlretrieve(url, dest)
        else:
            print(f"{file_name}{ext} Already existing. Omitting.")
            
print("\n¡Everything packed on ai_models/voices/!")