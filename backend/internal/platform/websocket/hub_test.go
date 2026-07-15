package websocket

import (
	"encoding/json"
	"testing"
	"time"

	"sat-telemetry-eval/backend/internal/platform/config"
)

// TestTelemetryPackageSubscribeWithPkgCode 验证 type=2 订阅 "1245707_JA" 能正确收到广播
// 对应 bug: 前端订阅 {"type":2,"params":"1245707_JA"} 收不到 TM_PACKAGE 推送
func TestTelemetryPackageSubscribeWithPkgCode(t *testing.T) {
	hub := NewHub(config.WebSocketConfig{})
	go hub.Run()
	defer func() {
		// 让 hub goroutine 退出
	}()

	// 创建模拟客户端
	client := &Client{
		Hub:              hub,
		Send:             make(chan []byte, 256),
		subscriptions:    make(map[int]bool),
		satelliteIDs:     make(map[string]bool),
		typeSatelliteIDs: make(map[int]map[string]bool),
		pkgCodes:         make(map[string]bool),
		typePkgCodes:     make(map[int]map[string]bool),
		customParams:     make(map[string]bool),
	}
	hub.Register(client)

	// 模拟前端发送: {"type":2,"params":"1245707_JA"}
	clientMsg := &ClientMessage{
		Type:   MsgTypeTelemetryPackage, // type=2
		Params: json.RawMessage(`"1245707_JA"`),
	}
	hub.handleClientMessage(client, clientMsg)

	// 验证: "1245707_JA" 应该被识别为包编码，而不是卫星ID
	if client.pkgCodes["1245707_JA"] != true {
		t.Error("❌ '1245707_JA' 未被存储为包编码 (pkgCodes)")
	}
	if client.satelliteIDs["1245707_JA"] {
		t.Error("❌ '1245707_JA' 被错误地存储为卫星ID (satelliteIDs)")
	}
	if !client.subscriptions[MsgTypeTelemetryPackage] {
		t.Error("❌ 客户端未订阅 MsgTypeTelemetryPackage")
	}

	// 模拟 BroadcastParsedParams 调用:
	// 来自 TM_PACKAGE Redis 消息 (channel: MTP:TM:TM_PACKAGE:1245707:JA:48)
	// 构建 pkgBroadcastData 并广播
	pushData := map[string]interface{}{
		"packageId":     "1245707_JA",
		"satelliteTime": "2025-10-26 00:34:59",
		"paramDataList": []map[string]interface{}{
			{"paramId": "JA0001", "rawValue": "FF", "paramValue": "255"},
		},
	}
	hub.BroadcastToSubscribedClientsByPkgCode("1245707_JA", MsgTypeTelemetryPackage, pushData)

	// 验证客户端收到消息
	select {
	case msg := <-client.Send:
		var serverMsg ServerMessage
		if err := json.Unmarshal(msg, &serverMsg); err != nil {
			t.Fatalf("❌ 解析消息失败: %v", err)
		}
		if serverMsg.Type != MsgTypeTelemetryPackage {
			t.Errorf("❌ 消息类型错误: 期望 %d, 实际 %d", MsgTypeTelemetryPackage, serverMsg.Type)
		}
		t.Logf("🎉 成功收到 type=%d 推送: %s", serverMsg.Type, string(msg))
	case <-time.After(2 * time.Second):
		t.Error("❌ 2秒内未收到消息，广播未到达客户端")
	}
}

// TestTelemetryPackageSubscribeWithSatID 验证 type=2 订阅纯数字卫星ID仍然正常
func TestTelemetryPackageSubscribeWithSatID(t *testing.T) {
	hub := NewHub(config.WebSocketConfig{})
	go hub.Run()

	client := &Client{
		Hub:              hub,
		Send:             make(chan []byte, 256),
		subscriptions:    make(map[int]bool),
		satelliteIDs:     make(map[string]bool),
		typeSatelliteIDs: make(map[int]map[string]bool),
		pkgCodes:         make(map[string]bool),
		typePkgCodes:     make(map[int]map[string]bool),
		customParams:     make(map[string]bool),
	}
	hub.Register(client)

	// 订阅纯数字卫星ID
	clientMsg := &ClientMessage{
		Type:   MsgTypeTelemetryPackage,
		Params: json.RawMessage(`"1245707"`),
	}
	hub.handleClientMessage(client, clientMsg)

	// 验证: "1245707" 应该被识别为卫星ID
	if !client.satelliteIDs["1245707"] {
		t.Error("❌ '1245707' 未被存储为卫星ID")
	}
	if client.pkgCodes["1245707"] {
		t.Error("❌ '1245707' 被错误地存储为包编码")
	}

	// 通过 BroadcastToSubscribedClients 广播（handleTmParam 路径）
	pushData := map[string]interface{}{
		"packageId":     "1245707_JA",
		"satelliteTime": "2025-10-26 00:34:59",
		"paramDataList": []map[string]interface{}{},
	}
	hub.BroadcastToSubscribedClients("1245707", MsgTypeTelemetryPackage, pushData)

	select {
	case msg := <-client.Send:
		t.Logf("🎉 卫星ID订阅成功收到消息: %s", string(msg))
	case <-time.After(2 * time.Second):
		t.Error("❌ 卫星ID订阅未收到消息")
	}
}

// TestSubscriptionSwitchFromSatToPkg 验证从卫星ID切换到包编码时旧订阅被清除
func TestSubscriptionSwitchFromSatToPkg(t *testing.T) {
	hub := NewHub(config.WebSocketConfig{})
	go hub.Run()

	client := &Client{
		Hub:              hub,
		Send:             make(chan []byte, 256),
		subscriptions:    make(map[int]bool),
		satelliteIDs:     make(map[string]bool),
		typeSatelliteIDs: make(map[int]map[string]bool),
		pkgCodes:         make(map[string]bool),
		typePkgCodes:     make(map[int]map[string]bool),
		customParams:     make(map[string]bool),
	}
	hub.Register(client)

	// 第一次订阅: 卫星ID
	hub.handleClientMessage(client, &ClientMessage{
		Type:   MsgTypeTelemetryPackage,
		Params: json.RawMessage(`"1245707"`),
	})
	if !client.satelliteIDs["1245707"] {
		t.Error("❌ 第一次订阅: 卫星ID未设置")
	}

	// 第二次订阅: 包编码（应清除旧的卫星ID）
	hub.handleClientMessage(client, &ClientMessage{
		Type:   MsgTypeTelemetryPackage,
		Params: json.RawMessage(`"1245707_JA"`),
	})

	if client.satelliteIDs["1245707"] {
		t.Error("❌ 切换到包编码后，旧的卫星ID '1245707' 未被清除")
	}
	if !client.pkgCodes["1245707_JA"] {
		t.Error("❌ 切换到包编码后，新的包编码 '1245707_JA' 未设置")
	}

	t.Log("🎉 订阅切换 (卫星ID → 包编码) 清理正确")
}

// TestSubscriptionSwitchFromPkgToSat 验证从包编码切换到卫星ID时旧订阅被清除
func TestSubscriptionSwitchFromPkgToSat(t *testing.T) {
	hub := NewHub(config.WebSocketConfig{})
	go hub.Run()

	client := &Client{
		Hub:              hub,
		Send:             make(chan []byte, 256),
		subscriptions:    make(map[int]bool),
		satelliteIDs:     make(map[string]bool),
		typeSatelliteIDs: make(map[int]map[string]bool),
		pkgCodes:         make(map[string]bool),
		typePkgCodes:     make(map[int]map[string]bool),
		customParams:     make(map[string]bool),
	}
	hub.Register(client)

	// 第一次订阅: 包编码
	hub.handleClientMessage(client, &ClientMessage{
		Type:   MsgTypeTelemetryPackage,
		Params: json.RawMessage(`"1245707_JA"`),
	})
	if !client.pkgCodes["1245707_JA"] {
		t.Error("❌ 第一次订阅: 包编码未设置")
	}

	// 第二次订阅: 卫星ID（应清除旧的包编码）
	hub.handleClientMessage(client, &ClientMessage{
		Type:   MsgTypeTelemetryPackage,
		Params: json.RawMessage(`"1245707"`),
	})

	if client.pkgCodes["1245707_JA"] {
		t.Error("❌ 切换到卫星ID后，旧的包编码 '1245707_JA' 未被清除")
	}
	if !client.satelliteIDs["1245707"] {
		t.Error("❌ 切换到卫星ID后，新的卫星ID '1245707' 未设置")
	}

	t.Log("🎉 订阅切换 (包编码 → 卫星ID) 清理正确")
}

// TestDelayedPackageSubscribeAndMutualExclusion 验证 type=21 延时订阅及与 type=2 的互斥
func TestDelayedPackageSubscribeAndMutualExclusion(t *testing.T) {
	hub := NewHub(config.WebSocketConfig{})
	go hub.Run()

	client := &Client{
		Hub:              hub,
		Send:             make(chan []byte, 256),
		subscriptions:    make(map[int]bool),
		satelliteIDs:     make(map[string]bool),
		typeSatelliteIDs: make(map[int]map[string]bool),
		pkgCodes:         make(map[string]bool),
		typePkgCodes:     make(map[int]map[string]bool),
		customParams:     make(map[string]bool),
	}
	hub.Register(client)

	// Step 1: 先订阅实时 (type=2)
	hub.handleClientMessage(client, &ClientMessage{
		Type:   MsgTypeTelemetryPackage,
		Params: json.RawMessage(`"1245707_JA"`),
	})

	if !client.subscriptions[MsgTypeTelemetryPackage] {
		t.Error("❌ 实时订阅(type=2)未生效")
	}
	if !client.pkgCodes["1245707_JA"] {
		t.Error("❌ 实时 pkgCode 未设置")
	}

	// 验证实时广播能收到
	realtimeData := map[string]interface{}{
		"satelliteId":   "1245707",
		"packageId":     "1245707_JA",
		"satelliteTime": "2026-07-10 12:00:00",
		"paramDataList": []map[string]interface{}{{"paramId": "JA0001", "rawValue": "FF", "paramValue": "255"}},
	}
	hub.BroadcastToSubscribedClientsByPkgCode("1245707_JA", MsgTypeTelemetryPackage, realtimeData)

	select {
	case msg := <-client.Send:
		var sm ServerMessage
		json.Unmarshal(msg, &sm)
		if sm.Type != MsgTypeTelemetryPackage {
			t.Errorf("❌ 期望收到 type=%d, 实际 type=%d", MsgTypeTelemetryPackage, sm.Type)
		}
		t.Logf("✅ 实时数据收到: type=%d", sm.Type)
	case <-time.After(2 * time.Second):
		t.Error("❌ 实时广播未收到")
	}

	// Step 2: 切换到延时 (type=21) — 应清除实时订阅
	hub.handleClientMessage(client, &ClientMessage{
		Type:   MsgTypeDelayedPackage,
		Params: json.RawMessage(`"1245707_JA"`),
	})

	// 验证互斥：type=2 应被禁用
	if client.subscriptions[MsgTypeTelemetryPackage] {
		t.Error("❌ 切换到延时后，实时订阅(type=2)未被禁用")
	}
	// 验证 type=21 生效
	if !client.subscriptions[MsgTypeDelayedPackage] {
		t.Error("❌ 延时订阅(type=21)未生效")
	}
	if !client.pkgCodes["1245707_JA"] {
		t.Error("❌ 延时 pkgCode 未设置")
	}

	// Step 3: 广播延时数据 — 应收到
	delayedData := map[string]interface{}{
		"satelliteId":   "1245707",
		"packageId":     "1245707_JA",
		"satelliteTime": "2026-07-10 12:01:00",
		"paramDataList": []map[string]interface{}{{"paramId": "JA0001", "rawValue": "AA", "paramValue": "170"}},
	}
	hub.BroadcastToSubscribedClientsByPkgCode("1245707_JA", MsgTypeDelayedPackage, delayedData)

	select {
	case msg := <-client.Send:
		var sm ServerMessage
		json.Unmarshal(msg, &sm)
		if sm.Type != MsgTypeDelayedPackage {
			t.Errorf("❌ 期望收到 type=%d, 实际 type=%d", MsgTypeDelayedPackage, sm.Type)
		}
		t.Logf("✅ 延时数据收到: type=%d, data=%s", sm.Type, string(msg))
	case <-time.After(2 * time.Second):
		t.Error("❌ 延时广播未收到")
	}

	// Step 4: 广播实时数据 — 不应收到（互斥）
	hub.BroadcastToSubscribedClientsByPkgCode("1245707_JA", MsgTypeTelemetryPackage, realtimeData)

	select {
	case msg := <-client.Send:
		var sm ServerMessage
		json.Unmarshal(msg, &sm)
		t.Errorf("❌ 不应收到实时消息，但收到 type=%d", sm.Type)
	case <-time.After(500 * time.Millisecond):
		t.Log("✅ 互斥正确：未收到实时数据")
	}
}

// TestDelayedPackageViaBroadcastToSubscribedClients 验证 handleTmParam 路径（BroadcastToSubscribedClients）的延时数据
func TestDelayedPackageViaBroadcastToSubscribedClients(t *testing.T) {
	hub := NewHub(config.WebSocketConfig{})
	go hub.Run()

	client := &Client{
		Hub:              hub,
		Send:             make(chan []byte, 256),
		subscriptions:    make(map[int]bool),
		satelliteIDs:     make(map[string]bool),
		typeSatelliteIDs: make(map[int]map[string]bool),
		pkgCodes:         make(map[string]bool),
		typePkgCodes:     make(map[int]map[string]bool),
		customParams:     make(map[string]bool),
	}
	hub.Register(client)

	// 订阅延时数据 (type=21)，使用 pkgCode 格式
	hub.handleClientMessage(client, &ClientMessage{
		Type:   MsgTypeDelayedPackage,
		Params: json.RawMessage(`"1245707_JA"`),
	})

	// 模拟 handleTmParam 使用 BroadcastToSubscribedClients（按 satelliteID 广播）
	// 这是 TM_PARAM Redis 消息的处理路径
	delayedData := map[string]interface{}{
		"satelliteId":   "1245707",
		"packageId":     "1245707_JA",
		"satelliteTime": "2026-07-10 12:02:00",
		"paramDataList": []map[string]interface{}{
			{"paramId": "JA0001", "rawValue": "FF", "paramValue": "255"},
			{"paramId": "JA0002", "rawValue": "0A", "paramValue": "10"},
		},
	}

	// handleTmParam 使用 BroadcastToSubscribedClients（不是 ByPkgCode）
	hub.BroadcastToSubscribedClients("1245707", MsgTypeDelayedPackage, delayedData)

	select {
	case msg := <-client.Send:
		var sm ServerMessage
		json.Unmarshal(msg, &sm)
		if sm.Type != MsgTypeDelayedPackage {
			t.Errorf("❌ 期望 type=%d, 实际 type=%d", MsgTypeDelayedPackage, sm.Type)
		}
		t.Logf("✅✅✅ BroadcastToSubscribedClients 路径收到延时数据: type=%d", sm.Type)
	case <-time.After(2 * time.Second):
		t.Fatal("❌ BroadcastToSubscribedClients 路径未收到延时数据 — 这是 handleTmParam 的实际广播路径！")
	}
}
