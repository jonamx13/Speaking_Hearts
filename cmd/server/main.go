package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"speaking_hearts/cmd/server/broadcast"
	"speaking_hearts/cmd/server/buttons"
	"speaking_hearts/cmd/server/config"
	"speaking_hearts/cmd/server/storage"
	"speaking_hearts/cmd/server/stt"
	"speaking_hearts/cmd/server/translate"
	"speaking_hearts/cmd/server/tts"
	"speaking_hearts/models"
	"speaking_hearts/test/mock"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for local simulation
	},
}

func serveWs(manager *broadcast.Manager, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	// Extract client metadata from query params
	clientID := r.URL.Query().Get("client_id")
	if clientID == "" {
		clientID = uuid.New().String()
	}

	role := r.URL.Query().Get("role")
	if role == "" {
		role = "listener"
	}

	lang := r.URL.Query().Get("lang")
	if lang == "" {
		lang = "en"
	}

	client := &broadcast.Client{
		ID:            clientID,
		Conn:          conn,
		Type:          role,
		PreferredLang: lang,
		LastSeen:      time.Now(),
		Send:          make(chan []byte, 256),
	}

	manager.Register <- client

	// Start the reader and writer loops in separate goroutines
	go client.WritePump()
	go client.ReadPump(manager)
}

func main() {
	// Ensure storage directories exist
	dirs := []string{"./storage/primary", "./storage/backup"}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0755); err != nil {
			log.Fatalf("Critical: Could not initialize storage directory %s: %v", d, err)
		}
	}

	manager := broadcast.NewManager()
	go manager.Run()

	// Initialize channels for the processing pipeline (Fan-Out Pattern)
	micChan := make(chan models.AudioChunk, 100)
	
	// Bridge WebSocket audio input to the primary mic channel
	go func() {
		log.Println("WebSocket Audio Bridge started")
		for chunk := range manager.AudioInput {
			micChan <- chunk
		}
	}()
	sttChan := make(chan models.AudioChunk, 100)
	storageChan := make(chan models.AudioChunk, 100)
	textChan := make(chan models.ProcessedText, 100)
	ttsChan := make(chan models.ProcessedText, 100)
	recorderTextChan := make(chan models.ProcessedText, 100)
	broadcastChan := make(chan models.ProcessedText, 100)

	// Start Mock Microphone (Acquisition Layer)
	mockMic := mock.NewMockMic(micChan)
	// mockMic.Start()

	// Audio Fan-Out: Distribute the microphone stream
	go func() {
		for chunk := range micChan {
			select {
			case sttChan <- chunk:
			default:
			}
			select {
			case storageChan <- chunk:
			default:
			}
		}
	}()

	// Text Fan-Out: Distribute fully processed data to Broadcast and Recording
	go func() {
		for msg := range broadcastChan {
			// Send to WebSocket Manager
			manager.Broadcast <- msg
			// Send to Recorder
			select {
			case recorderTextChan <- msg:
			default:
			}
		}
	}()

	// Initialize the Storage Layer (Recorder)
	dualWriter := &storage.DualWriter{
		PrimaryPath:   "./storage/primary",
		SecondaryPath: "./storage/backup",
	}
	recorder := storage.NewFragmentRecorder(dualWriter, 30*time.Second)
	go recorder.Run(storageChan, recorderTextChan)

	// Start the STT Worker Pool (Processing Layer)
	sttPool, err := stt.NewWorkerPool(3, sttChan, textChan, "./ai_models/ggml-base.bin")
	if err != nil {
		log.Fatalf("Critical: Failed to initialize STT Worker Pool: %v", err)
	}
	sttPool.Start()

	// Initialize the Translation Service and Router (Processing Layer)
	nllb := translate.NewTranslatorService("http://localhost:5000")
	
	// Load routing rules from configuration
	rules := config.GetDefaultRoutingRules()
	router := translate.NewLanguageRouter(nllb, rules)

	// Initialize Button Manager (Hardware Layer)
	buttonMgr := buttons.NewButtonManager(router)
	go buttonMgr.Run()

	// Wire the STT output to the Translation Router
	go func() {
		log.Println("Translation Router started")
		for processedText := range textChan {
			// Apply translation rules
			router.RouteProcess(&processedText)
			// Forward to TTS pipeline
			ttsChan <- processedText
		}
	}()

	// Initialize the TTS Engine and Worker Pool (Processing Layer)
	ttsEngine := tts.NewPiperEngine("http://localhost:5000")
	ttsPool := tts.NewWorkerPool(2, ttsChan, broadcastChan, ttsEngine)
	ttsPool.Start()

	// Hardware Simulation API (PTT Buttons)
	http.HandleFunc("/api/button", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var event models.ButtonEvent
		if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}

		// Synchronize Mock Mic language with the button press
		if event.Action == "press" {
			mockMic.SetLang(event.LangRequested)
		}

		buttonMgr.EventChan <- event
		w.WriteHeader(http.StatusAccepted)
	})

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		serveWs(manager, w, r)
	})

	fs := http.FileServer(http.Dir("./web"))
	http.Handle("/", fs)

	log.Println("Server starting on :8080...")
	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}
