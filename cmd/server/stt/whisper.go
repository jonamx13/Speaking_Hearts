package stt

import (
	"speaking_hearts/models"
)

// STTEngine defines the interface for speech-to-text processing.
type STTEngine interface {
	Process(chunk models.AudioChunk) (models.ProcessedText, error)
}
