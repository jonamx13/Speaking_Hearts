package translate

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

// Translator defines the interface for text translation services.
type Translator interface {
	Translate(text string, sourceLang string, targetLang string) (string, error)
}

// TranslatorService is a wrapper for the NLLB-200 translation engine.
// It connects to a Python-based microservice over HTTP.
type TranslatorService struct {
	BaseURL string
	Client  *http.Client
}

// NewTranslatorService creates a new instance of the TranslatorService.
func NewTranslatorService(baseURL string) *TranslatorService {
	return &TranslatorService{
		BaseURL: baseURL,
		Client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// langMap translates short language codes to NLLB long-form tokens.
var langMap = map[string]string{
	"en": "eng_Latn",
	"es": "spa_Latn",
	"de": "deu_Latn",
	"fr": "fra_Latn",
	"it": "ita_Latn",
	"pt": "por_Latn",
	"ru": "rus_Cyrl",
	"zh": "zho_Hans",
	"ja": "jpn_Jpan",
}

// mapLang returns the NLLB token for a given short code, or the code itself if not found.
func mapLang(lang string) string {
	if full, ok := langMap[lang]; ok {
		return full
	}
	return lang
}

type translationRequest struct {
	Text       string `json:"text"`
	SourceLang string `json:"source_lang"`
	TargetLang string `json:"target_lang"`
}

type translationResponse struct {
	TranslatedText string `json:"translated_text"`
}

// Translate calls the Python NLLB-200 microservice to perform the translation.
func (s *TranslatorService) Translate(text string, sourceLang string, targetLang string) (string, error) {
	// If source and target are the same, return original
	if sourceLang == targetLang {
		return text, nil
	}

	src := mapLang(sourceLang)
	tgt := mapLang(targetLang)

	log.Printf("Translator: Requesting translation [%s -> %s]", src, tgt)

	reqBody, err := json.Marshal(translationRequest{
		Text:       text,
		SourceLang: src,
		TargetLang: tgt,
	})
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := s.Client.Post(s.BaseURL+"/translate", "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return "", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var result translationResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	log.Printf("Translator: Successfully translated text (%d chars)", len(result.TranslatedText))
	return result.TranslatedText, nil
}
