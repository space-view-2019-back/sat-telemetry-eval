package websocket

import (
	"encoding/json"
	"log"
	"time"

	ws "github.com/gorilla/websocket"
	"sat-telemetry-eval/backend/internal/platform/config"
)

const (
	// 写超时
	writeWait = 10 * time.Second

	// 读 pong 超时
	pongWait = 60 * time.Second

	// 心跳发送间隔（必须小于 pongWait）
	pingPeriod = (pongWait * 9) / 10

	// 最大消息大小
	maxMessageSize = 4096
)

// Client WebSocket 客户端连接
type Client struct {
	Hub  *Hub
	Conn *ws.Conn
	Send chan []byte
	// subscriptions 订阅的消息类型集合
	subscriptions map[int]bool
	// satelliteIDs 关注的卫星 ID 集合
	satelliteIDs map[string]bool
}

// Hub 连接管理中心，管理所有客户端连接
type Hub struct {
	clients    map[*Client]bool
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
	config     config.WebSocketConfig
}

// paramsWithSatellite 用于解析客户端消息中的卫星 ID 参数
type paramsWithSatellite struct {
	SatelliteID string `json:"satelliteId"`
}

// NewHub 创建 Hub 实例
func NewHub(cfg config.WebSocketConfig) *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan []byte),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		config:     cfg,
	}
}

// Run 启动 Hub 主循环，处理注册、注销和广播
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
			log.Printf("[WebSocket] 客户端已连接，当前连接数: %d", len(h.clients))

		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.Send)
				log.Printf("[WebSocket] 客户端已断开，当前连接数: %d", len(h.clients))
			}

		case message := <-h.broadcast:
			for client := range h.clients {
				select {
				case client.Send <- message:
				default:
					close(client.Send)
					delete(h.clients, client)
				}
			}
		}
	}
}

// Register 注册客户端到 Hub
func (h *Hub) Register(client *Client) {
	h.register <- client
}

// Unregister 从 Hub 注销客户端
func (h *Hub) Unregister(client *Client) {
	h.unregister <- client
}

// SubscribeClient 订阅客户端到指定消息类型
func (h *Hub) SubscribeClient(client *Client, msgType int, satelliteID string) {
	client.subscriptions[msgType] = true
	if satelliteID != "" {
		client.satelliteIDs[satelliteID] = true
	}
	log.Printf("[WebSocket] 客户端订阅消息类型: %d, 卫星: %s", msgType, satelliteID)
}

// BroadcastToType 向所有订阅了指定消息类型的客户端广播
func (h *Hub) BroadcastToType(msgType int, data any) {
	msg := ServerMessage{
		Type: msgType,
		Data: data,
	}
	payload, err := json.Marshal(msg)
	if err != nil {
		log.Printf("[WebSocket] 序列化广播消息失败: %v", err)
		return
	}

	for client := range h.clients {
		if client.subscriptions[msgType] {
			select {
			case client.Send <- payload:
			default:
				close(client.Send)
				delete(h.clients, client)
			}
		}
	}
}

// BroadcastToSubscribedClients 向同时订阅了消息类型和卫星 ID 的客户端广播
// 如果客户端的 satelliteIDs 为空，则只要订阅了消息类型就发送
func (h *Hub) BroadcastToSubscribedClients(satelliteID string, msgType int, data any) {
	msg := ServerMessage{
		Type: msgType,
		Data: data,
	}
	payload, err := json.Marshal(msg)
	if err != nil {
		log.Printf("[WebSocket] 序列化广播消息失败: %v", err)
		return
	}

	for client := range h.clients {
		if !client.subscriptions[msgType] {
			continue
		}
		// 如果客户端没有指定关注的卫星，则发送所有该类型消息
		if len(client.satelliteIDs) == 0 {
			select {
			case client.Send <- payload:
			default:
				close(client.Send)
				delete(h.clients, client)
			}
			continue
		}
		// 否则只发送客户端关注的卫星消息
		if client.satelliteIDs[satelliteID] {
			select {
			case client.Send <- payload:
			default:
				close(client.Send)
				delete(h.clients, client)
			}
		}
	}
}

// WritePump 从 client.Send 通道读取消息并写入 WebSocket
func (h *Hub) WritePump(client *Client) {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		client.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-client.Send:
			client.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// Hub 已关闭通道，发送关闭帧
				client.Conn.WriteMessage(ws.CloseMessage, []byte{})
				return
			}

			w, err := client.Conn.NextWriter(ws.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// 批量写入队列中的消息
			n := len(client.Send)
			for i := 0; i < n; i++ {
				w.Write([]byte("\n"))
				w.Write(<-client.Send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			client.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := client.Conn.WriteMessage(ws.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// ReadPump 从 WebSocket 读取消息并处理客户端请求
func (h *Hub) ReadPump(client *Client) {
	defer func() {
		h.Unregister(client)
		client.Conn.Close()
	}()

	client.Conn.SetReadLimit(maxMessageSize)
	client.Conn.SetReadDeadline(time.Now().Add(pongWait))
	client.Conn.SetPongHandler(func(string) error {
		client.Conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := client.Conn.ReadMessage()
		if err != nil {
			if ws.IsUnexpectedCloseError(err, ws.CloseGoingAway, ws.CloseNormalClosure) {
				log.Printf("[WebSocket] 读取错误: %v", err)
			}
			break
		}

		var msg ClientMessage
		if err := json.Unmarshal(message, &msg); err != nil {
			log.Printf("[WebSocket] 解析客户端消息失败: %v", err)
			continue
		}

		h.handleClientMessage(client, &msg)
	}
}

// handleClientMessage 处理客户端消息
func (h *Hub) handleClientMessage(client *Client, msg *ClientMessage) {
	switch msg.Type {
	case MsgTypeHeartbeat:
		// 心跳：回复 pong（通过 Send 通道避免并发写入）
		pong := ServerMessage{
			Type: MsgTypeHeartbeat,
			Data: "pong",
		}
		payload, err := json.Marshal(pong)
		if err != nil {
			log.Printf("[WebSocket] 序列化心跳响应失败: %v", err)
			return
		}
		select {
		case client.Send <- payload:
		default:
			// 通道已满，丢弃心跳响应
		}

	case MsgTypeInstruction:
		// 指令监视信息：解析卫星 ID 并订阅
		var params paramsWithSatellite
		if err := json.Unmarshal(msg.Params, &params); err != nil {
			log.Printf("[WebSocket] 解析指令参数失败: %v", err)
			return
		}
		h.SubscribeClient(client, MsgTypeInstruction, params.SatelliteID)

	case MsgTypeFrame:
		// 遥测帧：订阅帧中断报警
		h.SubscribeClient(client, MsgTypeFrameJumpAlert, "")

	case MsgTypePackageData, MsgTypeDelayedPkgData:
		// 包数据 / 延时包数据：解析卫星 ID 并订阅
		var params paramsWithSatellite
		if err := json.Unmarshal(msg.Params, &params); err != nil {
			log.Printf("[WebSocket] 解析包数据参数失败: %v", err)
			return
		}
		h.SubscribeClient(client, msg.Type, params.SatelliteID)

	default:
		log.Printf("[WebSocket] 未知消息类型: %d", msg.Type)
	}
}
