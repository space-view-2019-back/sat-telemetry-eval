package websocket

import (
	"encoding/json"
	"log"
	"reflect"
	"strings"
	"time"

	"sat-telemetry-eval/backend/internal/platform/config"

	ws "github.com/gorilla/websocket"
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
	// satelliteIDs 关注的卫星 ID 集合（所有消息类型的卫星ID并集，用于广播过滤）
	satelliteIDs map[string]bool
	// typeSatelliteIDs 按消息类型分组的卫星ID集合（用于订阅替换时清除旧ID）
	typeSatelliteIDs map[int]map[string]bool
	// pkgCodes 关注的包编码集合（所有消息类型的包编码并集，用于广播过滤）
	pkgCodes map[string]bool
	// typePkgCodes 按消息类型分组的包编码集合（用于订阅替换时清除旧编码）
	typePkgCodes map[int]map[string]bool
	// customParams 订阅的自定义参数 ID 集合（用于过滤 CustomParam）
	customParams map[string]bool
}

// Hub 连接管理中心，管理所有客户端连接
type Hub struct {
	clients    map[*Client]bool
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
	config     config.WebSocketConfig
}

// parseSatelliteIDs 从 params 中解析卫星 ID 列表
// 支持两种格式：
// 1. 字符串: "id1,id2,id3" （兼容 Java 参考项目）
// 2. JSON 对象: {"satelliteId": "xxx"} 或 {"satelliteIds": ["id1","id2"]}
// 注意：卫星ID是纯数字，包编码是带下划线的字符串
func parseSatelliteIDs(params json.RawMessage) []string {
	if len(params) == 0 {
		return nil
	}

	// 尝试作为字符串解析（带引号的 JSON 字符串）
	var str string
	if err := json.Unmarshal(params, &str); err == nil {
		// 是字符串格式，按逗号分割
		if str == "" {
			return nil
		}
		parts := strings.Split(str, ",")
		result := make([]string, 0, len(parts))
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p != "" {
				result = append(result, p)
			}
		}
		return result
	}

	// 尝试作为 JSON 对象解析
	var obj struct {
		SatelliteID  string   `json:"satelliteId"`
		SatelliteIDs []string `json:"satelliteIds"`
	}
	if err := json.Unmarshal(params, &obj); err == nil {
		if obj.SatelliteID != "" {
			return []string{obj.SatelliteID}
		}
		if len(obj.SatelliteIDs) > 0 {
			return obj.SatelliteIDs
		}
	}

	return nil
}

// isSatelliteID 判断是否为卫星ID（纯数字）
func isSatelliteID(id string) bool {
	for _, c := range id {
		if c < '0' || c > '9' {
			return false
		}
	}
	return len(id) > 0
}

// parseParams 解析参数，自动判断是卫星ID还是包编码
// 返回值：satIDs（卫星ID列表），pkgCodes（包编码列表）
func parseParams(params json.RawMessage) (satIDs []string, pkgCodes []string) {
	items := parseSatelliteIDs(params)
	if len(items) == 0 {
		return nil, nil
	}

	// 判断第一个元素是否为卫星ID
	if isSatelliteID(items[0]) {
		return items, nil
	}
	return nil, items
}

// extractPkgCodeFromData 从广播数据中提取 packageId/pkgCode
// 支持 map[string]interface{} 和带 PackageID/PkgCode 字段的结构体（如 pkgBroadcastData）
func extractPkgCodeFromData(data any) string {
	switch v := data.(type) {
	case map[string]interface{}:
		// 优先检查 packageId（对应 Java PushPackageDataVo.packageId）
		if pkgID, ok := v["packageId"].(string); ok && pkgID != "" {
			return pkgID
		}
		// 兼容旧格式 pkgCode
		if pkgCode, ok := v["pkgCode"].(string); ok && pkgCode != "" {
			return pkgCode
		}
	default:
		// 处理结构体类型（如 pkgBroadcastData），通过反射提取 PackageID 或 PkgCode 字段
		val := reflect.ValueOf(data)
		if val.Kind() == reflect.Struct {
			for _, fieldName := range []string{"PackageID", "PkgCode"} {
				if f := val.FieldByName(fieldName); f.IsValid() && f.Kind() == reflect.String {
					if code := f.String(); code != "" {
						return code
					}
				}
			}
		}
	}
	return ""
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

// SubscribeClient 订阅客户端到指定消息类型（替换式：同类型旧的卫星ID会被清除）
func (h *Hub) SubscribeClient(client *Client, msgType int, satelliteID string) {
	client.subscriptions[msgType] = true
	if satelliteID != "" {
		// 添加到按类型分组的集合
		if client.typeSatelliteIDs[msgType] == nil {
			client.typeSatelliteIDs[msgType] = make(map[string]bool)
		}
		client.typeSatelliteIDs[msgType][satelliteID] = true

		// 重建卫星ID并集
		client.satelliteIDs[satelliteID] = true
	}
	log.Printf("[WebSocket] 客户端订阅消息类型: %d, 卫星: %s", msgType, satelliteID)
}

// ClearSatelliteIDsForType 清除指定消息类型的卫星ID订阅，并重建卫星ID并集
func (h *Hub) ClearSatelliteIDsForType(client *Client, msgType int) {
	if _, ok := client.typeSatelliteIDs[msgType]; ok {
		delete(client.typeSatelliteIDs, msgType)

		// 重建卫星ID并集：收集所有剩余类型的卫星ID
		newSatIDs := make(map[string]bool)
		for _, ids := range client.typeSatelliteIDs {
			for id := range ids {
				newSatIDs[id] = true
			}
		}
		client.satelliteIDs = newSatIDs
	}
}

// ClearPkgCodesForType 清除指定消息类型的包编码订阅，并重建包编码并集
func (h *Hub) ClearPkgCodesForType(client *Client, msgType int) {
	if _, ok := client.typePkgCodes[msgType]; ok {
		delete(client.typePkgCodes, msgType)

		// 重建包编码并集：收集所有剩余类型的包编码
		newCodes := make(map[string]bool)
		for _, codes := range client.typePkgCodes {
			for code := range codes {
				newCodes[code] = true
			}
		}
		client.pkgCodes = newCodes
	}
}

// SubscribeClientPkgCodes 订阅客户端到指定包编码（替换式：同类型旧的包编码会被清除）
func (h *Hub) SubscribeClientPkgCodes(client *Client, msgType int, pkgCodes []string) {
	client.subscriptions[msgType] = true

	// 清除该消息类型旧的包编码
	if _, ok := client.typePkgCodes[msgType]; ok {
		delete(client.typePkgCodes, msgType)
		// 重建包编码并集
		newCodes := make(map[string]bool)
		for _, codes := range client.typePkgCodes {
			for code := range codes {
				newCodes[code] = true
			}
		}
		client.pkgCodes = newCodes
	}

	// 添加新的包编码
	if client.typePkgCodes[msgType] == nil {
		client.typePkgCodes[msgType] = make(map[string]bool)
	}
	for _, code := range pkgCodes {
		client.typePkgCodes[msgType][code] = true
		client.pkgCodes[code] = true
	}
	log.Printf("[WebSocket] 客户端订阅消息类型: %d, 包编码: %v", msgType, pkgCodes)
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

	log.Printf("[WebSocket] 广播消息: type=%d, satelliteID=%s, 客户端数=%d", msgType, satelliteID, len(h.clients))

	for client := range h.clients {
		if !client.subscriptions[msgType] {
			continue
		}
		// 如果客户端没有指定关注的卫星和包编码，则发送所有该类型消息
		if len(client.satelliteIDs) == 0 && len(client.pkgCodes) == 0 {
			select {
			case client.Send <- payload:
			default:
				close(client.Send)
				delete(h.clients, client)
			}
			continue
		}
		// 检查卫星ID匹配
		if len(client.satelliteIDs) > 0 && client.satelliteIDs[satelliteID] {
			select {
			case client.Send <- payload:
			default:
				close(client.Send)
				delete(h.clients, client)
			}
			continue
		}

		// 检查包编码匹配（从 data 中提取 packageId 或 pkgCode）
		if len(client.pkgCodes) > 0 {
			if pkgCode := extractPkgCodeFromData(data); pkgCode != "" && client.pkgCodes[pkgCode] {
				select {
				case client.Send <- payload:
				default:
					close(client.Send)
					delete(h.clients, client)
				}
			}
		}
	}
}

// BroadcastToSubscribedClientsByPkgCode 向订阅了指定包编码的客户端广播
func (h *Hub) BroadcastToSubscribedClientsByPkgCode(pkgCode string, msgType int, data any) {
	msg := ServerMessage{
		Type: msgType,
		Data: data,
	}
	payload, err := json.Marshal(msg)
	if err != nil {
		log.Printf("[WebSocket] 序列化广播消息失败: %v", err)
		return
	}

	log.Printf("[WebSocket] 广播包数据: type=%d, pkgCode=%s, 客户端数=%d", msgType, pkgCode, len(h.clients))

	for client := range h.clients {
		if !client.subscriptions[msgType] {
			continue
		}
		// 如果客户端没有指定关注的包编码，则发送所有该类型消息
		if len(client.pkgCodes) == 0 {
			select {
			case client.Send <- payload:
			default:
				close(client.Send)
				delete(h.clients, client)
			}
			continue
		}
		// 否则只发送客户端关注的包编码消息
		if client.pkgCodes[pkgCode] {
			select {
			case client.Send <- payload:
			default:
				close(client.Send)
				delete(h.clients, client)
			}
		}
	}
}

// BroadcastCustomParam 向订阅了指定参数ID的客户端广播 CustomParam 消息
// 参数 paramID 对应 Java 的 pushParamDataVo.paramId()
func (h *Hub) BroadcastCustomParam(paramID string, data any) {
	msg := ServerMessage{
		Type: MsgTypeCustomParam,
		Data: data,
	}
	payload, err := json.Marshal(msg)
	if err != nil {
		log.Printf("[WebSocket] 序列化CustomParam消息失败: %v", err)
		return
	}

	log.Printf("[WebSocket] BroadcastCustomParam: paramID=%s, 总客户端数=%d", paramID, len(h.clients))
	matchCount := 0
	for client := range h.clients {
		if !client.subscriptions[MsgTypeCustomParam] {
			continue
		}
		// 如果客户端没有指定关注的参数ID，则发送所有 CustomParam 消息
		if len(client.customParams) == 0 {
			matchCount++
			select {
			case client.Send <- payload:
			default:
				close(client.Send)
				delete(h.clients, client)
			}
			continue
		}
		// 否则只发送客户端关注的参数
		if client.customParams[paramID] {
			matchCount++
			select {
			case client.Send <- payload:
			default:
				close(client.Send)
				delete(h.clients, client)
			}
		}
	}
	log.Printf("[WebSocket] BroadcastCustomParam完成: paramID=%s, 匹配客户端数=%d", paramID, matchCount)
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
	log.Printf("[WebSocket] 收到消息: type=%d, params=%s", msg.Type, string(msg.Params))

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
		// 指令监视信息：解析卫星 ID 并订阅（替换式）
		h.ClearSatelliteIDsForType(client, MsgTypeInstruction)
		satIDs := parseSatelliteIDs(msg.Params)
		if len(satIDs) == 0 {
			log.Printf("[WebSocket] 指令订阅缺少卫星ID参数")
			return
		}
		for _, satID := range satIDs {
			h.SubscribeClient(client, MsgTypeInstruction, satID)
		}

	case MsgTypeFrame:
		// 遥测帧：订阅遥测帧数据（可带卫星ID过滤，替换式）
		h.ClearSatelliteIDsForType(client, MsgTypeFrame)
		satIDs := parseSatelliteIDs(msg.Params)
		if len(satIDs) > 0 {
			for _, satID := range satIDs {
				h.SubscribeClient(client, MsgTypeFrame, satID)
			}
		} else {
			h.SubscribeClient(client, MsgTypeFrame, "")
		}

	case MsgTypeTelemetryPackage, MsgTypeDelayedPackage:
		// 遥测参数 / 延时遥测参数：自动判断是卫星ID（纯数字）还是包编码（含下划线），替换式
		// 实时与延时互斥：订阅一方时自动清除另一方的旧订阅
		pairedType := MsgTypeDelayedPackage
		if msg.Type == MsgTypeDelayedPackage {
			pairedType = MsgTypeTelemetryPackage
		}
		h.ClearSatelliteIDsForType(client, pairedType)
		h.ClearPkgCodesForType(client, pairedType)
		client.subscriptions[pairedType] = false

		h.ClearSatelliteIDsForType(client, msg.Type)
		h.ClearPkgCodesForType(client, msg.Type)
		satIDs, pkgCodes := parseParams(msg.Params)
		if len(satIDs) > 0 {
			for _, satID := range satIDs {
				h.SubscribeClient(client, msg.Type, satID)
			}
		} else if len(pkgCodes) > 0 {
			h.SubscribeClientPkgCodes(client, msg.Type, pkgCodes)
		} else {
			log.Printf("[WebSocket] 遥测参数订阅参数解析失败: %s", string(msg.Params))
		}

	case MsgTypePackageData, MsgTypeDelayedPkgData:
		// 包数据 / 延时包数据：解析参数并订阅（替换式）
		// 自动判断是卫星ID（纯数字）还是包编码（带下划线的字符串）
		// 实时与延时互斥：订阅一方时自动清除另一方的旧订阅
		pairedPkgType := MsgTypeDelayedPkgData
		if msg.Type == MsgTypeDelayedPkgData {
			pairedPkgType = MsgTypePackageData
		}
		h.ClearSatelliteIDsForType(client, pairedPkgType)
		h.ClearPkgCodesForType(client, pairedPkgType)
		client.subscriptions[pairedPkgType] = false

		h.ClearSatelliteIDsForType(client, msg.Type)
		h.ClearPkgCodesForType(client, msg.Type)
		satIDs, pkgCodes := parseParams(msg.Params)
		if len(satIDs) > 0 {
			// 作为卫星ID订阅
			for _, satID := range satIDs {
				h.SubscribeClient(client, msg.Type, satID)
			}
		} else if len(pkgCodes) > 0 {
			// 作为包编码订阅
			h.SubscribeClientPkgCodes(client, msg.Type, pkgCodes)
		} else {
			log.Printf("[WebSocket] 包数据订阅参数解析失败: %s", string(msg.Params))
		}

	case MsgTypeFrameJumpAlert:
		// 帧中断报警：按卫星ID订阅（替换式）
		h.ClearSatelliteIDsForType(client, MsgTypeFrameJumpAlert)
		satIDs := parseSatelliteIDs(msg.Params)
		if len(satIDs) > 0 {
			for _, satID := range satIDs {
				h.SubscribeClient(client, MsgTypeFrameJumpAlert, satID)
			}
		} else {
			h.SubscribeClient(client, MsgTypeFrameJumpAlert, "")
		}

	case MsgTypeCustomParam:
		// 自定义参数：解析参数ID列表并存储到客户端的 customParams
		paramIDs := parseSatelliteIDs(msg.Params)
		if len(paramIDs) == 0 {
			// params 为空表示清空订阅
			client.customParams = make(map[string]bool)
			client.subscriptions[MsgTypeCustomParam] = false
			log.Printf("[WebSocket] 客户端清空自定义参数订阅")
			return
		}
		client.subscriptions[MsgTypeCustomParam] = true
		client.customParams = make(map[string]bool)
		for _, pid := range paramIDs {
			client.customParams[pid] = true
		}
		log.Printf("[WebSocket] 客户端订阅自定义参数: %v", paramIDs)

	default:
		log.Printf("[WebSocket] 未知消息类型: %d", msg.Type)
	}
}
