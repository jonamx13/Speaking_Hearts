import logging
import os
import io
import wave
from fastapi import FastAPI, HTTPException
from fastapi.responses import Response
from pydantic import BaseModel
import ctranslate2
import transformers
from piper.voice import PiperVoice

# Initialize logging configuration
logging.basicConfig(level=logging.INFO, format='%(asctime)s - %(name)s - %(levelname)s - %(message)s')
logger = logging.getLogger("TranslatorApp")

app = FastAPI(title="NLLB-200 & Piper TTS Service")

# Model configuration for translation
NLLB_MODEL_PATH = os.getenv("NLLB_MODEL_PATH", "models/nllb/distilled-600M")
DEVICE = os.getenv("DEVICE", "cpu")

# Piper TTS configuration
PIPER_MODELS_DIR = os.getenv("PIPER_MODELS_DIR", "ai_models/voices")
VOICE_MAPPING = {
    "en": "en_US-lessac-medium.onnx",
    "es": "es_ES-carlfm-x_low.onnx",
    "de": "de_DE-kerstin-low.onnx",
    "ru": "ru_RU-dmitri-medium.onnx",
    "fr": "fr_FR-upmc-medium.onnx"
}

# Cache for initialized Piper voice models
voice_cache = {}

# Initialize the NLLB tokenizer and translator
logger.info(f"Loading NLLB model from '{NLLB_MODEL_PATH}' on device '{DEVICE}'...")
try:
    tokenizer = transformers.AutoTokenizer.from_pretrained("facebook/nllb-200-distilled-600M")
    translator = ctranslate2.Translator(NLLB_MODEL_PATH, device=DEVICE)
    logger.info("NLLB model loaded successfully.")
except Exception as e:
    logger.error(f"Failed to load NLLB model: {e}")
    # Proceed without translator to allow TTS-only operation
    translator = None

class TranslationRequest(BaseModel):
    text: str
    source_lang: str
    target_lang: str

class TranslationResponse(BaseModel):
    translated_text: str

class TTSRequest(BaseModel):
    text: str
    target_lang: str
    voice_id: str = None

@app.post("/translate", response_model=TranslationResponse)
async def translate_text(request: TranslationRequest):
    if translator is None:
        raise HTTPException(status_code=503, detail="Translation service unavailable")
    
    logger.info(f"Received translation request: {request.source_lang} -> {request.target_lang}")
    
    if not request.text.strip():
        return TranslationResponse(translated_text="")

    try:
        tokenizer.src_lang = request.source_lang
        source = tokenizer.convert_ids_to_tokens(tokenizer.encode(request.text))
        results = translator.translate_batch([source], target_prefix=[[request.target_lang]])
        target_tokens = results[0].hypotheses[0]
        
        if target_tokens and target_tokens[0] == request.target_lang:
            target_tokens = target_tokens[1:]
            
        translated_text = tokenizer.decode(tokenizer.convert_tokens_to_ids(target_tokens))
        return TranslationResponse(translated_text=translated_text)
    except Exception as e:
        logger.error(f"Translation error: {e}")
        raise HTTPException(status_code=500, detail=str(e))

@app.post("/tts")
async def text_to_speech(request: TTSRequest):
    logger.info(f"Received text-to-speech request for language: {request.target_lang}")
    
    # Select the appropriate voice model
    model_name = request.voice_id or VOICE_MAPPING.get(request.target_lang)
    if not model_name:
        if not request.voice_id:
            logger.warning(f"No default voice mapping for language '{request.target_lang}'; falling back to English.")
            model_name = VOICE_MAPPING["en"]
        else:
            raise HTTPException(status_code=400, detail=f"Voice ID '{request.voice_id}' not found.")

    model_path = os.path.join(PIPER_MODELS_DIR, model_name)
    config_path = f"{model_path}.json"

    if not os.path.exists(model_path):
        logger.error(f"Piper model file not found: {model_path}")
        raise HTTPException(status_code=404, detail=f"Model file '{model_name}' not found in '{PIPER_MODELS_DIR}'.")

    try:
        # Load the voice model from cache or initialize from disk
        if model_path not in voice_cache:
            logger.info(f"Initializing Piper voice: {model_name}")
            voice_cache[model_path] = PiperVoice.load(model_path, config_path)
        
        voice = voice_cache[model_path]
        
        # Synthesize audio to an in-memory buffer
        buffer = io.BytesIO()
        with wave.open(buffer, "wb") as wav_file:
            # Piper generates 16-bit, mono audio at the model's native sample rate.
            # We must explicitly set these parameters for the wave module.
            wav_file.setnchannels(1)
            wav_file.setsampwidth(2) 
            wav_file.setframerate(voice.config.sample_rate)
            voice.synthesize(request.text, wav_file)
            
        return Response(content=buffer.getvalue(), media_type="audio/wav")
    
    except Exception as e:
        logger.error(f"Text-to-speech synthesis failed: {e}")
        raise HTTPException(status_code=500, detail="An error occurred during text-to-speech synthesis.")

if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=5000)
