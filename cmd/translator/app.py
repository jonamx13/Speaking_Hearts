import logging
import os
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel
import ctranslate2
import transformers

# Configure logging
logging.basicConfig(level=logging.INFO, format='%(asctime)s - %(name)s - %(levelname)s - %(message)s')
logger = logging.getLogger("TranslatorApp")

app = FastAPI(title="NLLB-200 Translation Service")

# Model configuration
MODEL_PATH = os.getenv("MODEL_PATH", "models/nllb/distilled-600M")
DEVICE = os.getenv("DEVICE", "cpu") # Use "cuda" if GPU is available

# Load tokenizer and translator
logger.info(f"Loading model from {MODEL_PATH} on {DEVICE}...")
try:
    # NLLB uses the same tokenizer as M2M100
    tokenizer = transformers.AutoTokenizer.from_pretrained("facebook/nllb-200-distilled-600M")
    translator = ctranslate2.Translator(MODEL_PATH, device=DEVICE)
    logger.info("Model loaded successfully.")
except Exception as e:
    logger.error(f"Failed to load model: {e}")
    raise e

class TranslationRequest(BaseModel):
    text: str
    source_lang: str
    target_lang: str

class TranslationResponse(BaseModel):
    translated_text: str

@app.post("/translate", response_model=TranslationResponse)
async def translate_text(request: TranslationRequest):
    logger.info(f"Received translation request: {request.source_lang} -> {request.target_lang}")
    
    if not request.text.strip():
        return TranslationResponse(translated_text="")

    try:
        # Prepare the source language token
        tokenizer.src_lang = request.source_lang
        
        # Tokenize the input text
        source = tokenizer.convert_ids_to_tokens(tokenizer.encode(request.text))
        
        # Translate
        # target_prefix must be provided for NLLB
        results = translator.translate_batch(
            [source],
            target_prefix=[[request.target_lang]]
        )
        
        # Extract and decode the translation
        target_tokens = results[0].hypotheses[0]
        
        # Clean up the target prefix from the output tokens if necessary
        # CTranslate2 often returns the target prefix as the first token
        if target_tokens and target_tokens[0] == request.target_lang:
            target_tokens = target_tokens[1:]
            
        translated_text = tokenizer.decode(tokenizer.convert_tokens_to_ids(target_tokens))
        
        logger.info("Translation successful.")
        return TranslationResponse(translated_text=translated_text)
    
    except Exception as e:
        logger.error(f"Translation error: {e}")
        raise HTTPException(status_code=500, detail=str(e))

if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=5000)
