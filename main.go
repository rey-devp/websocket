package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/websocket"
	"github.com/rs/cors"
)

var (
	upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			origin := r.Header.Get("Origin")
			return origin == "http://localhost:5173" || origin == "https://nyumbangin-sini.vercel.app"
		},
	}
	clients = make(map[*websocket.Conn]bool)
)

type HealthResponse struct {
	Status      string    `json:"status"`
	Clients     int       `json:"clients"`
	Timestamp   time.Time `json:"timestamp"`
}

type NotifyResponse struct {
	Success     bool      `json:"success"`
	ClientsCount int      `json:"clientsCount"`
	Timestamp   time.Time `json:"timestamp"`
}

func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Error upgrading connection: %v", err)
		return
	}
	defer conn.Close()

	clients[conn] = true
	log.Printf("Client connected: %s from origin: %s", conn.RemoteAddr(), r.Header.Get("Origin"))

	for {
		// Read message (required to detect disconnection)
		_, _, err := conn.ReadMessage()
		if err != nil {
			log.Printf("Client disconnected: %s reason: %v", conn.RemoteAddr(), err)
			delete(clients, conn)
			break
		}
	}
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	response := HealthResponse{
		Status:    "OK",
		Clients:   len(clients),
		Timestamp: time.Now(),
	}
	json.NewEncoder(w).Encode(response)
}

func handleNotify(w http.ResponseWriter, r *http.Request) {
	var notification map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&notification); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	log.Printf("📨 Received notification request: %v", notification)
	log.Printf("🔄 Broadcasting to %d connected clients", len(clients))

	// Broadcast to all connected clients
	for client := range clients {
		err := client.WriteJSON(map[string]interface{}{
			"type": "new-donation",
			"data": notification,
		})
		if err != nil {
			log.Printf("Error sending to client: %v", err)
			client.Close()
			delete(clients, client)
		}
	}

	response := NotifyResponse{
		Success:     true,
		ClientsCount: len(clients),
		Timestamp:   time.Now(),
	}
	json.NewEncoder(w).Encode(response)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/ws", handleWebSocket)
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/notify", handleNotify)

	// Configure CORS
	c := cors.New(cors.Options{
		AllowedOrigins: []string{
			"http://localhost:5173",
			"https://nyumbangin-sini.vercel.app",
		},
		AllowedMethods: []string{"GET", "POST"},
		AllowCredentials: true,
	})

	handler := c.Handler(mux)
	
	log.Printf("WebSocket server running on port %s", port)
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatal("Error starting server: ", err)
	}
}