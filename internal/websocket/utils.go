package websocket

import (
	"crypto/rand"
	"fmt"
	"time"
)

// generateClientID generates a unique client ID
func generateClientID() string {
	// Generate a random 8-byte ID
	bytes := make([]byte, 8)
	if _, err := rand.Read(bytes); err != nil {
		// Fallback to timestamp-based ID if random generation fails
		return fmt.Sprintf("client_%d", time.Now().UnixNano())
	}

	return fmt.Sprintf("client_%x", bytes)
}

// EventType constants for WebSocket events
const (
	EventProductCreated   = "product_created"
	EventProductUpdated   = "product_updated"
	EventProductDeleted   = "product_deleted"
	EventCategoryCreated  = "category_created"
	EventCategoryUpdated  = "category_updated"
	EventCategoryDeleted  = "category_deleted"
	EventUserConnected    = "user_connected"
	EventUserDisconnected = "user_disconnected"
	EventSystemMessage    = "system_message"
)

// EventData represents the structure of event data
type EventData struct {
	ID        uint        `json:"id,omitempty"`
	Name      string      `json:"name,omitempty"`
	Action    string      `json:"action,omitempty"`
	UserID    uint        `json:"user_id,omitempty"`
	Username  string      `json:"username,omitempty"`
	Message   string      `json:"message,omitempty"`
	Data      interface{} `json:"data,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
}

// CreateProductEvent creates an event for product operations
func CreateProductEvent(eventType string, productID uint, productName string, userID uint, username string) *EventData {
	return &EventData{
		ID:        productID,
		Name:      productName,
		Action:    eventType,
		UserID:    userID,
		Username:  username,
		Timestamp: time.Now().UTC(),
	}
}

// CreateCategoryEvent creates an event for category operations
func CreateCategoryEvent(eventType string, categoryID uint, categoryName string, userID uint, username string) *EventData {
	return &EventData{
		ID:        categoryID,
		Name:      categoryName,
		Action:    eventType,
		UserID:    userID,
		Username:  username,
		Timestamp: time.Now().UTC(),
	}
}

// CreateSystemEvent creates a system event
func CreateSystemEvent(message string, data interface{}) *EventData {
	return &EventData{
		Message:   message,
		Data:      data,
		Timestamp: time.Now().UTC(),
	}
}