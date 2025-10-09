package handler

import (
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/service"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/websocket"
	"gorm.io/gorm"
)

// Handlers holds all handler instances
type Handlers struct {
	Product   *ProductHandler
	Category  *CategoryHandler
	Search    *SearchHandler
	Auth      *AuthHandler
	WebSocket *WebSocketHandler
	Admin     *AdminHandler
}

// NewHandlers creates all handler instances
func NewHandlers(services *service.Services, hub *websocket.Hub, db *gorm.DB) *Handlers {
	return &Handlers{
		Product:   NewProductHandler(services.Product),
		Category:  NewCategoryHandler(services.Category),
		Search:    NewSearchHandler(services.Product, services.Category),
		Auth:      NewAuthHandler(services.Auth),
		WebSocket: NewWebSocketHandler(hub),
		Admin:     NewAdminHandler(db),
	}
}