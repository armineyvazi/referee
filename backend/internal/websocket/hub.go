package websocket

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"referee-backend/internal/models"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		// Allow connections from any origin in development
		// In production, you should implement proper origin checking
		return true
	},
}

// Client represents a websocket client
type Client struct {
	hub  *Hub
	conn *websocket.Conn
	send chan []byte
}

// Hub maintains the set of active clients and broadcasts messages to the clients
type Hub struct {
	// Registered clients
	clients map[*Client]bool

	// Inbound messages from the clients
	broadcast chan []byte

	// Register requests from the clients
	register chan *Client

	// Unregister requests from clients
	unregister chan *Client

	// Mutex to protect concurrent access
	mutex sync.RWMutex
}

// NewHub creates a new WebSocket hub
func NewHub() *Hub {
	return &Hub{
		broadcast:  make(chan []byte),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		clients:    make(map[*Client]bool),
	}
}

// Run starts the WebSocket hub
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mutex.Lock()
			h.clients[client] = true
			h.mutex.Unlock()
			log.Printf("Client connected. Total clients: %d", len(h.clients))

		case client := <-h.unregister:
			h.mutex.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
			h.mutex.Unlock()
			log.Printf("Client disconnected. Total clients: %d", len(h.clients))

		case message := <-h.broadcast:
			h.mutex.RLock()
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
			h.mutex.RUnlock()
		}
	}
}

// BroadcastLapCompleted sends lap completion data to all connected clients
func (h *Hub) BroadcastLapCompleted(data models.LapCompletedData) {
	message := models.WebSocketMessage{
		Type: models.WSMessageTypeLapCompleted,
		Data: data,
	}

	h.broadcastMessage(message)
}

// BroadcastTournamentStarted sends tournament start notification to all connected clients
func (h *Hub) BroadcastTournamentStarted(tournament models.Tournament) {
	message := models.WebSocketMessage{
		Type: models.WSMessageTypeTournamentStarted,
		Data: tournament,
	}

	h.broadcastMessage(message)
}

// BroadcastTournamentFinished sends tournament finish notification to all connected clients
func (h *Hub) BroadcastTournamentFinished(tournament models.Tournament) {
	message := models.WebSocketMessage{
		Type: models.WSMessageTypeTournamentFinished,
		Data: tournament,
	}

	h.broadcastMessage(message)
}

// BroadcastPlayerStats sends updated player statistics to all connected clients
func (h *Hub) BroadcastPlayerStats(stats models.TournamentStats) {
	message := models.WebSocketMessage{
		Type: models.WSMessageTypePlayerStats,
		Data: stats,
	}

	h.broadcastMessage(message)
}

// BroadcastTournamentRankingResults sends tournament completion notification with rankings
func (h *Hub) BroadcastTournamentRankingResults(tournamentResults models.TournamentResults) {
	message := models.WebSocketMessage{
		Type: models.WSMessageTypeTournamentRankings,
		Data: tournamentResults,
	}

	h.broadcastMessage(message)
}

// BroadcastRaceFinished sends race completion notification to all connected clients
func (h *Hub) BroadcastRaceFinished(data models.RaceFinishedData) {
	message := models.WebSocketMessage{
		Type: models.WSMessageTypeRaceFinished,
		Data: data,
	}

	h.broadcastMessage(message)
}

// BroadcastLapRollback sends lap rollback notification to all connected clients
func (h *Hub) BroadcastLapRollback(data models.LapRollbackData) {
	message := models.WebSocketMessage{
		Type: models.WSMessageTypeLapRollback,
		Data: data,
	}

	h.broadcastMessage(message)
}

// BroadcastRaceLapRecorded sends race lap recorded event to all connected clients
func (h *Hub) BroadcastRaceLapRecorded(lapData models.RaceLapData) {
	message := models.WebSocketMessage{
		Type: models.WSMessageTypeRaceLapRecorded,
		Data: lapData,
	}

	h.broadcastMessage(message)
}

// BroadcastRaceUndoLap sends race lap undo event to all connected clients
func (h *Hub) BroadcastRaceUndoLap(raceID, riderID int) {
	message := models.WebSocketMessage{
		Type: models.WSMessageTypeRaceUndoLap,
		Data: map[string]interface{}{
			"raceId":  raceID,
			"riderId": riderID,
		},
	}

	h.broadcastMessage(message)
}

// BroadcastRaceFinishedEvent sends race finished event to all connected clients
func (h *Hub) BroadcastRaceFinishedEvent(raceID int, rankings []models.RaceRanking) {
	message := models.WebSocketMessage{
		Type: "race_finished",
		Data: map[string]interface{}{
			"raceId":   raceID,
			"rankings": rankings,
		},
	}

	h.broadcastMessage(message)
}

// broadcastMessage sends a message to all connected clients
func (h *Hub) broadcastMessage(message models.WebSocketMessage) {
	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling WebSocket message: %v", err)
		return
	}

	h.broadcast <- data
}

// BroadcastTournamentRankings sends tournament rankings to all clients
func (h *Hub) BroadcastTournamentRankings(rankings models.TournamentResults) {
	message := models.WebSocketMessage{
		Type: models.WSMessageTypeTournamentRankings,
		Data: rankings,
	}

	h.broadcastMessage(message)
}

// GetClientCount returns the number of connected clients
func (h *Hub) GetClientCount() int {
	h.mutex.RLock()
	defer h.mutex.RUnlock()
	return len(h.clients)
}

// ServeWS handles websocket requests from the peer
func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	client := &Client{
		hub:  h,
		conn: conn,
		send: make(chan []byte, 256),
	}

	client.hub.register <- client

	// Allow collection of memory referenced by the caller by doing all work in
	// new goroutines
	go client.writePump()
	go client.readPump()
}

// readPump pumps messages from the websocket connection to the hub
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	// Set read deadline and pong handler for keep-alive
	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, _, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}
	}
}

// writePump pumps messages from the hub to the websocket connection
func (c *Client) writePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				// The hub closed the channel
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// Add queued messages to the current websocket message
			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-c.send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
