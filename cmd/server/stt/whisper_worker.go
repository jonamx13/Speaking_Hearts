package stt

import (
	"fmt"
	"io"
	"log"
	"speaking_hearts/models"
	"strings"
	"sync"
	"time"

	"github.com/ggerganov/whisper.cpp/bindings/go/pkg/whisper"
)

// NativeSTT implements the STTEngine interface using native CGO bindings for whisper.cpp.
// It uses a mutex to ensure thread-safety since the underlying whisper context is not concurrent-safe.
type NativeSTT struct {
	model whisper.Model
	ctx   whisper.Context
	mu    sync.Mutex
}

// NewNativeSTT initializes a new whisper engine by loading the model from the specified path.
func NewNativeSTT(modelPath string) (*NativeSTT, error) {
	model, err := whisper.New(modelPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load whisper model from %s: %w", modelPath, err)
	}

	ctx, err := model.NewContext()
	if err != nil {
		_ = model.Close()
		return nil, fmt.Errorf("failed to create whisper context: %w", err)
	}

	return &NativeSTT{
		model: model,
		ctx:   ctx,
	}, nil
}

// Process transcribes the incoming AudioChunk into text segments.
// It returns a ProcessedText struct containing the full transcribed text.
func (n *NativeSTT) Process(chunk models.AudioChunk) (models.ProcessedText, error) {
	if len(chunk.Data) == 0 {
		return models.ProcessedText{
			OriginalChunkID: chunk.ID,
			SpeakerID:       "NativeSTT",
			OriginalLang:    chunk.LangIn,
			OriginalText:    "",
			Translations:    make(map[string]models.Translation),
			Timestamp:       time.Now(),
		}, nil
	}

n.mu.Lock()
	defer n.mu.Unlock()

	// Dynamic Linguistic Injection: Enforce Whisper context to listen for the specific input stream language
	if err := n.ctx.SetLanguage(chunk.LangIn); err != nil {
		log.Printf("NativeSTT Warning: Failed to set runtime processing language context to '%s': %v", chunk.LangIn, err)
	}

	// Run the transcription process
	// Parameters: samples, encoderBeginCallback, newSegmentCallback, progressCallback
	if err := n.ctx.Process(chunk.Data, nil, nil, nil); err != nil {
		return models.ProcessedText{}, fmt.Errorf("whisper processing error: %w", err)
	}

	var transcribedText strings.Builder
	for {
		segment, err := n.ctx.NextSegment()
		if err != nil {
			if err == io.EOF {
				break
			}
			return models.ProcessedText{}, fmt.Errorf("error retrieving segment: %w", err)
		}
		transcribedText.WriteString(segment.Text)
	}

	return models.ProcessedText{
		OriginalChunkID: chunk.ID,
		SpeakerID:       "NativeSTT",
		OriginalLang:    chunk.LangIn,
		OriginalText:    strings.TrimSpace(transcribedText.String()),
		Translations:    make(map[string]models.Translation),
		Timestamp:       time.Now(),
	}, nil
}

// Close releases the underlying C resources for the whisper model and context.
func (n *NativeSTT) Close() error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.model != nil {
		return n.model.Close()
	}
	return nil
}
