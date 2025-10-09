package websocket

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/models"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/logger"

	"github.com/gorilla/websocket"
)

const (
	// Time allowed to write a message to the peer
	writeWait = 10 * time.Second

	// Time allowed to read the next pong message from the peer
	pongWait = 60 * time.Second

	// Send pings to peer with this period. Must be less than pongWait
	pingPeriod = (pongWait * 9) / 10

	// Maximum message size allowed from peer
	maxMessageSize = 512
)

// Client represents a WebSocket client connection
type Client struct {
	// The WebSocket connection
	conn *websocket.Conn

	// Buffered channel of outbound messages
	send chan []byte

	// The hub that manages this client
	hub *Hub

	// The authenticated user (can be nil for unauthenticated connections)
	user *models.User

	// Client ID for tracking
	id string

	// Mutex for thread-safe operations
	mutex sync.RWMutex
}

// NewClient creates a new WebSocket client
func NewClient(conn *websocket.Conn, hub *Hub, user *models.User, id string) *Client {
	return &Client{
		conn: conn,
		send: make(chan []byte, 256),
		hub:  hub,
		user: user,
		id:   id,
	}
}

// GetUser returns the authenticated user (thread-safe)
func (c *Client) GetUser() *models.User {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	return c.user
}

// SetUser sets the authenticated user (thread-safe)
func (c *Client) SetUser(user *models.User) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.user = user
}

// GetID returns the client ID
func (c *Client) GetID() string {
	return c.id
}

// IsAuthenticated checks if the client is authenticated
func (c *Client) IsAuthenticated() bool {
	return c.GetUser() != nil
}

// readPump pumps messages from the WebSocket connection to the hub
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				logger.Errorf("WebSocket error: %v", err)
			}
			break
		}

		// Handle incoming messages (for future use)
		c.handleMessage(message)
	}
}

// writePump pumps messages from the hub to the WebSocket connection
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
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

			// Add queued messages to the current WebSocket message
			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-c.send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// handleMessage processes incoming WebSocket messages
func (c *Client) handleMessage(message []byte) {
	// For now, just log the message
	// In the future, this could handle client-to-server messages
	logger.Debugf("Received message from client %s: %s", c.id, string(message))

	// Example: Handle authentication messages
	var msg map[string]interface{}
	if err := json.Unmarshal(message, &msg); err != nil {
		logger.Warnf("Invalid JSON message from client %s: %v", c.id, err)
		return
	}

	// Handle different message types
	if msgType, ok := msg["type"].(string); ok {
		switch msgType {
		case "ping":
			// Respond to ping with pong
			c.sendMessage(map[string]interface{}{
				"type": "pong",
				"timestamp": time.Now().UTC(),
			})
		case "auth":
			// Handle authentication (would integrate with auth service)
			logger.Debugf("Auth message from client %s", c.id)
		default:
			logger.Debugf("Unknown message type from client %s: %s", c.id, msgType)
		}
	}
}

// sendMessage sends a message to the client
func (c *Client) sendMessage(message interface{}) error {
	data, err := json.Marshal(message)
	if err != nil {
		return err
	}

	select {
	case c.send <- data:
		return nil
	default:
		// Client's send channel is full, close the connection
		close(c.send)
		return err
	}
}

// ServeWS handles WebSocket requests from clients
func ServeWS(hub *Hub, w http.ResponseWriter, r *http.Request) {
	upgrader := websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			// In production, implement proper origin checking
			return true
		},
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		logger.Errorf("WebSocket upgrade failed: %v", err)
		return
	}

	// Generate client ID
	clientID := generateClientID()

	// Create client (initially unauthenticated)
	client := NewClient(conn, hub, nil, clientID)

	// Register client with hub
	hub.register <- client

	// Start goroutines for reading and writing
	go client.writePump()
	go client.readPump()

	logger.Infof("WebSocket client connected: %s", clientID)
}