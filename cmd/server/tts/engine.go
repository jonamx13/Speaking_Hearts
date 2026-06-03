package tts

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

// Engine defines the interface for text-to-speech generation.
type Engine interface {
	GenerateSpeech(text string, lang string) ([]byte, error)
}

// PiperEngine connects to a Python-based Piper TTS microservice.
type PiperEngine struct {
	BaseURL string
	Client  *http.Client
}

// NewPiperEngine creates a new instance of the PiperEngine.
func NewPiperEngine(baseURL string) *PiperEngine {
	return &PiperEngine{
		BaseURL: baseURL,
		Client: &http.Client{
			Timeout: 15 * time.Second, // TTS can take longer than translation
		},
	}
}

type ttsRequest struct {
	Text       string `json:"text"`
	TargetLang string `json:"target_lang"`
}

// GenerateSpeech synthesizes speech by performing an HTTP POST request to the Piper TTS microservice.
func (e *PiperEngine) GenerateSpeech(text string, lang string) ([]byte, error) {
	log.Printf("PiperEngine: Initiating speech synthesis for language '%s'", lang)

	payload, err := json.Marshal(ttsRequest{
		Text:       text,
		TargetLang: lang,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal TTS request payload: %w", err)
	}

	// Construct the request with a context derived from the client's timeout
	req, err := http.NewRequest(http.MethodPost, e.BaseURL+"/tts", bytes.NewBuffer(payload))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := e.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request to TTS service failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		errorBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("TTS service returned unexpected status %d: %s", resp.StatusCode, string(errorBody))
	}

	// Retrieve the raw WAV audio data from the response body
	audioContent, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read synthesized audio data from response: %w", err)
	}

	log.Printf("PiperEngine: Successfully synthesized %d bytes of audio data", len(audioContent))
	return audioContent, nil
}
