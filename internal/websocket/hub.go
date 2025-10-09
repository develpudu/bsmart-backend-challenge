package websocket

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/models"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/logger"
)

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

	// Mutex for thread-safe operations
	mutex sync.RWMutex

	// Statistics
	stats HubStats
}

// HubStats holds statistics about the hub
type HubStats struct {
	TotalConnections    int64     `json:"total_connections"`
	ActiveConnections   int       `json:"active_connections"`
	AuthenticatedUsers  int       `json:"authenticated_users"`
	MessagesSent        int64     `json:"messages_sent"`
	LastActivity        time.Time `json:"last_activity"`
}

// NewHub creates a new WebSocket hub
func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan []byte),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

// Run starts the hub and handles client registration/unregistration and broadcasting
func (h *Hub) Run() {
	logger.Info("WebSocket hub started")

	for {
		select {
		case client := <-h.register:
			h.registerClient(client)

		case client := <-h.unregister:
			h.unregisterClient(client)

		case message := <-h.broadcast:
			h.broadcastMessage(message)
		}
	}
}

// registerClient registers a new client
func (h *Hub) registerClient(client *Client) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	h.clients[client] = true
	h.stats.TotalConnections++
	h.stats.ActiveConnections = len(h.clients)
	h.stats.LastActivity = time.Now().UTC()

	logger.Infof("Client registered: %s (Total: %d)", client.GetID(), h.stats.ActiveConnections)

	// Send welcome message
	welcomeMsg := map[string]interface{}{
		"type":      "welcome",
		"message":   "Connected to BSmart Backend Challenge WebSocket",
		"client_id": client.GetID(),
		"timestamp": time.Now().UTC(),
	}

	if err := client.sendMessage(welcomeMsg); err != nil {
		logger.Warnf("Failed to send welcome message to client %s: %v", client.GetID(), err)
	}
}

// unregisterClient unregisters a client
func (h *Hub) unregisterClient(client *Client) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	if _, ok := h.clients[client]; ok {
		delete(h.clients, client)
		close(client.send)
		h.stats.ActiveConnections = len(h.clients)
		h.stats.LastActivity = time.Now().UTC()

		logger.Infof("Client unregistered: %s (Total: %d)", client.GetID(), h.stats.ActiveConnections)
	}
}

// broadcastMessage broadcasts a message to all connected clients
func (h *Hub) broadcastMessage(message []byte) {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	h.stats.MessagesSent++
	h.stats.LastActivity = time.Now().UTC()

	for client := range h.clients {
		select {
		case client.send <- message:
		default:
			// Client's send channel is full, close it
			delete(h.clients, client)
			close(client.send)
		}
	}

	logger.Debugf("Broadcasted message to %d clients", len(h.clients))
}

// BroadcastToAll broadcasts a message to all connected clients
func (h *Hub) BroadcastToAll(eventType string, data interface{}) {
	message := map[string]interface{}{
		"type":      eventType,
		"data":      data,
		"timestamp": time.Now().UTC(),
	}

	messageBytes, err := json.Marshal(message)
	if err != nil {
		logger.Errorf("Failed to marshal broadcast message: %v", err)
		return
	}

	h.broadcast <- messageBytes
}

// BroadcastToAuthenticated broadcasts a message only to authenticated clients
func (h *Hub) BroadcastToAuthenticated(eventType string, data interface{}) {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	message := map[string]interface{}{
		"type":      eventType,
		"data":      data,
		"timestamp": time.Now().UTC(),
	}

	messageBytes, err := json.Marshal(message)
	if err != nil {
		logger.Errorf("Failed to marshal authenticated broadcast message: %v", err)
		return
	}

	authenticatedCount := 0
	for client := range h.clients {
		if client.IsAuthenticated() {
			select {
			case client.send <- messageBytes:
				authenticatedCount++
			default:
				// Client's send channel is full, close it
				delete(h.clients, client)
				close(client.send)
			}
		}
	}

	h.stats.MessagesSent++
	h.stats.LastActivity = time.Now().UTC()

	logger.Debugf("Broadcasted message to %d authenticated clients", authenticatedCount)
}

// BroadcastToRole broadcasts a message only to clients with a specific role
func (h *Hub) BroadcastToRole(role models.UserRole, eventType string, data interface{}) {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	message := map[string]interface{}{
		"type":      eventType,
		"data":      data,
		"timestamp": time.Now().UTC(),
	}

	messageBytes, err := json.Marshal(message)
	if err != nil {
		logger.Errorf("Failed to marshal role broadcast message: %v", err)
		return
	}

	roleCount := 0
	for client := range h.clients {
		user := client.GetUser()
		if user != nil && user.Role == role {
			select {
			case client.send <- messageBytes:
				roleCount++
			default:
				// Client's send channel is full, close it
				delete(h.clients, client)
				close(client.send)
			}
		}
	}

	h.stats.MessagesSent++
	h.stats.LastActivity = time.Now().UTC()

	logger.Debugf("Broadcasted message to %d clients with role %s", roleCount, role)
}

// GetStats returns current hub statistics
func (h *Hub) GetStats() HubStats {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	// Count authenticated users
	authenticatedCount := 0
	for client := range h.clients {
		if client.IsAuthenticated() {
			authenticatedCount++
		}
	}

	stats := h.stats
	stats.ActiveConnections = len(h.clients)
	stats.AuthenticatedUsers = authenticatedCount

	return stats
}

// GetClientCount returns the number of connected clients
func (h *Hub) GetClientCount() int {
	h.mutex.RLock()
	defer h.mutex.RUnlock()
	return len(h.clients)
}

// GetAuthenticatedClientCount returns the number of authenticated clients
func (h *Hub) GetAuthenticatedClientCount() int {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	count := 0
	for client := range h.clients {
		if client.IsAuthenticated() {
			count++
		}
	}
	return count
}