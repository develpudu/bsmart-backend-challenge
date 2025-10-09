package websocket

import (
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/models"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/logger"
)

// EventEmitter handles WebSocket event emission
type EventEmitter struct {
	hub *Hub
}

// NewEventEmitter creates a new event emitter
func NewEventEmitter(hub *Hub) *EventEmitter {
	return &EventEmitter{
		hub: hub,
	}
}

// EmitProductCreated emits a product created event
func (e *EventEmitter) EmitProductCreated(product *models.Product, user *models.User) {
	if e.hub == nil {
		return
	}

	var userID uint
	var username string
	if user != nil {
		userID = user.ID
		username = user.Username
	}

	eventData := CreateProductEvent(EventProductCreated, product.ID, product.Name, userID, username)
	e.hub.BroadcastToAll(EventProductCreated, eventData)

	logger.Infof("Emitted product created event: %s (ID: %d)", product.Name, product.ID)
}

// EmitProductUpdated emits a product updated event
func (e *EventEmitter) EmitProductUpdated(product *models.Product, user *models.User) {
	if e.hub == nil {
		return
	}

	var userID uint
	var username string
	if user != nil {
		userID = user.ID
		username = user.Username
	}

	eventData := CreateProductEvent(EventProductUpdated, product.ID, product.Name, userID, username)
	e.hub.BroadcastToAll(EventProductUpdated, eventData)

	logger.Infof("Emitted product updated event: %s (ID: %d)", product.Name, product.ID)
}

// EmitProductDeleted emits a product deleted event
func (e *EventEmitter) EmitProductDeleted(productID uint, productName string, user *models.User) {
	if e.hub == nil {
		return
	}

	var userID uint
	var username string
	if user != nil {
		userID = user.ID
		username = user.Username
	}

	eventData := CreateProductEvent(EventProductDeleted, productID, productName, userID, username)
	e.hub.BroadcastToAll(EventProductDeleted, eventData)

	logger.Infof("Emitted product deleted event: %s (ID: %d)", productName, productID)
}

// EmitCategoryCreated emits a category created event
func (e *EventEmitter) EmitCategoryCreated(category *models.Category, user *models.User) {
	if e.hub == nil {
		return
	}

	var userID uint
	var username string
	if user != nil {
		userID = user.ID
		username = user.Username
	}

	eventData := CreateCategoryEvent(EventCategoryCreated, category.ID, category.Name, userID, username)
	e.hub.BroadcastToAll(EventCategoryCreated, eventData)

	logger.Infof("Emitted category created event: %s (ID: %d)", category.Name, category.ID)
}

// EmitCategoryUpdated emits a category updated event
func (e *EventEmitter) EmitCategoryUpdated(category *models.Category, user *models.User) {
	if e.hub == nil {
		return
	}

	var userID uint
	var username string
	if user != nil {
		userID = user.ID
		username = user.Username
	}

	eventData := CreateCategoryEvent(EventCategoryUpdated, category.ID, category.Name, userID, username)
	e.hub.BroadcastToAll(EventCategoryUpdated, eventData)

	logger.Infof("Emitted category updated event: %s (ID: %d)", category.Name, category.ID)
}

// EmitCategoryDeleted emits a category deleted event
func (e *EventEmitter) EmitCategoryDeleted(categoryID uint, categoryName string, user *models.User) {
	if e.hub == nil {
		return
	}

	var userID uint
	var username string
	if user != nil {
		userID = user.ID
		username = user.Username
	}

	eventData := CreateCategoryEvent(EventCategoryDeleted, categoryID, categoryName, userID, username)
	e.hub.BroadcastToAll(EventCategoryDeleted, eventData)

	logger.Infof("Emitted category deleted event: %s (ID: %d)", categoryName, categoryID)
}

// EmitUserConnected emits a user connected event (to admins only)
func (e *EventEmitter) EmitUserConnected(user *models.User) {
	if e.hub == nil || user == nil {
		return
	}

	eventData := &EventData{
		UserID:    user.ID,
		Username:  user.Username,
		Action:    EventUserConnected,
		Message:   "User connected",
	}

	e.hub.BroadcastToRole(models.RoleAdmin, EventUserConnected, eventData)

	logger.Infof("Emitted user connected event: %s (ID: %d)", user.Username, user.ID)
}

// EmitUserDisconnected emits a user disconnected event (to admins only)
func (e *EventEmitter) EmitUserDisconnected(user *models.User) {
	if e.hub == nil || user == nil {
		return
	}

	eventData := &EventData{
		UserID:    user.ID,
		Username:  user.Username,
		Action:    EventUserDisconnected,
		Message:   "User disconnected",
	}

	e.hub.BroadcastToRole(models.RoleAdmin, EventUserDisconnected, eventData)

	logger.Infof("Emitted user disconnected event: %s (ID: %d)", user.Username, user.ID)
}

// EmitSystemMessage emits a system message to all users
func (e *EventEmitter) EmitSystemMessage(message string, data interface{}) {
	if e.hub == nil {
		return
	}

	eventData := CreateSystemEvent(message, data)
	e.hub.BroadcastToAll(EventSystemMessage, eventData)

	logger.Infof("Emitted system message: %s", message)
}

// EmitSystemMessageToRole emits a system message to users with a specific role
func (e *EventEmitter) EmitSystemMessageToRole(role models.UserRole, message string, data interface{}) {
	if e.hub == nil {
		return
	}

	eventData := CreateSystemEvent(message, data)
	e.hub.BroadcastToRole(role, EventSystemMessage, eventData)

	logger.Infof("Emitted system message to role %s: %s", role, message)
}