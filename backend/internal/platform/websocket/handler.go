package websocket

import (
	"net/http"

	"github.com/gin-gonic/gin"
	ws "github.com/gorilla/websocket"
	"sat-telemetry-eval/backend/internal/platform/config"
)

// HandleWebSocket 返回 gin.HandlerFunc，将 HTTP 连接升级为 WebSocket
func HandleWebSocket(hub *Hub, cfg config.WebSocketConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		upgrader := ws.Upgrader{
			ReadBufferSize:  cfg.ReadBufferSize,
			WriteBufferSize: cfg.WriteBufferSize,
			CheckOrigin: func(r *http.Request) bool {
				return cfg.CheckOrigin
			},
		}

		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			return
		}

		client := &Client{
			Hub:           hub,
			Conn:          conn,
			Send:          make(chan []byte, 256),
			subscriptions: make(map[int]bool),
			satelliteIDs:  make(map[string]bool),
		}

		hub.Register(client)

		go hub.WritePump(client)
		go hub.ReadPump(client)
	}
}
