package handler

import (
	"net/http"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/websocket"

	"github.com/gin-gonic/gin"
)

// WebSocketHandler handles WebSocket connections
type WebSocketHandler struct {
	hub *websocket.Hub
}

// NewWebSocketHandler creates a new WebSocket handler
func NewWebSocketHandler(hub *websocket.Hub) *WebSocketHandler {
	return &WebSocketHandler{
		hub: hub,
	}
}

// HandleWebSocket handles WebSocket upgrade requests
// @Summary WebSocket connection
// @Description Upgrade HTTP connection to WebSocket for real-time communication
// @Tags websocket
// @Success 101 "Switching Protocols"
// @Failure 400 "Bad Request"
// @Router /ws [get]
func (h *WebSocketHandler) HandleWebSocket(c *gin.Context) {
	websocket.ServeWS(h.hub, c.Writer, c.Request)
}

// GetStats returns WebSocket hub statistics
// @Summary Get WebSocket statistics
// @Description Get current WebSocket connection statistics
// @Tags websocket
// @Produce json
// @Success 200 {object} websocket.HubStats
// @Router /api/v1/ws/stats [get]
func (h *WebSocketHandler) GetStats(c *gin.Context) {
	stats := h.hub.GetStats()
	c.JSON(http.StatusOK, stats)
}

// RegisterWebSocketRoutes registers WebSocket routes
func (h *WebSocketHandler) RegisterRoutes(router *gin.Engine, apiRouter *gin.RouterGroup) {
	// Only register WebSocket upgrade endpoint if apiRouter is nil (first call)
	if apiRouter == nil {
		router.GET("/ws", h.HandleWebSocket)
	}
	
	// WebSocket stats endpoint (only if apiRouter is provided)
	if apiRouter != nil {
		ws := apiRouter.Group("/ws")
		{
			ws.GET("/stats", h.GetStats)
		}
	}
}