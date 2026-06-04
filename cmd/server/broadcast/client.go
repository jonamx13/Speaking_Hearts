package broadcast

import (
	"encoding/binary"
	"log"
	"math"
	"speaking_hearts/models"
	"time"

	"github.com/gorilla/websocket"
)

// Client represents a connected user or hardware interface in the system.
type Client struct {
	ID            string
	Conn          *websocket.Conn
	Type          string
	PreferredLang string
	Muted         bool
	LastSeen      time.Time
	// Send is a buffered channel of outbound messages.
	Send chan []byte
}

// ReadPump pumps messages from the websocket connection to the hub.
// For clients with the 'broadcaster' role, it processes incoming binary PCM audio.
func (c *Client) ReadPump(manager *Manager) {
	defer func() {
		manager.Unregister <- c
		c.Conn.Close()
	}()

	// Configure WebSocket limits and handlers
	c.Conn.SetReadLimit(512 * 1024) // 512KB limit for audio frames
	c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		messageType, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("ReadPump Error: %v", err)
			}
			break
		}

		// Handle binary audio data from broadcaster clients
		if c.Type == "broadcaster" && messageType == websocket.BinaryMessage {
			// Expected format: 16-bit Signed Integer PCM (Little Endian)
			// Convert bytes to float32 for processing in the STT layer
			samplesCount := len(message) / 2
			floatSamples := make([]float32, samplesCount)

			for i := 0; i < samplesCount; i++ {
				// Read Int16 sample
				sampleInt16 := int16(binary.LittleEndian.Uint16(message[i*2 : (i+1)*2]))
				// Normalize to [-1.0, 1.0]
				floatSamples[i] = float32(sampleInt16) / float32(math.MaxInt16)
			}

			// Encapsulate into an AudioChunk and send to the Manager's AudioInput channel
			manager.AudioInput <- models.AudioChunk{
				ID:         c.ID + "_" + time.Now().Format("150405.000"),
				Source:     c.ID,
				Timestamp:  time.Now(),
				Data:       floatSamples,
				SampleRate: 16000,
				LangIn:     c.PreferredLang,
			}
		}
	}
}

// WritePump pumps messages from the hub to the websocket connection.
// A goroutine running WritePump is started for each connection. The
// application ensures that there is at most one writer to a connection by
// executing all writes from this goroutine.
func (c *Client) WritePump() {
	defer func() {
		c.Conn.Close()
	}()

	for {
		message, ok := <-c.Send
		if !ok {
			// The hub closed the channel.
			c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
			return
		}

		err := c.Conn.WriteMessage(websocket.TextMessage, message)
		if err != nil {
			return
		}
	}
}
