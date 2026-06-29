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
				return !cfg.CheckOrigin // check_origin=false 表示不检查来源（允许所有）
			},
		}

		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			return
		}

		client := &Client{
			Hub:              hub,
			Conn:             conn,
			Send:             make(chan []byte, 256),
			subscriptions:    make(map[int]bool),
			satelliteIDs:     make(map[string]bool),
			typeSatelliteIDs: make(map[int]map[string]bool),
			pkgCodes:         make(map[string]bool),
			typePkgCodes:     make(map[int]map[string]bool),
			customParams:     make(map[string]bool),
		}

		hub.Register(client)

		go hub.WritePump(client)
		go hub.ReadPump(client)
	}
}
