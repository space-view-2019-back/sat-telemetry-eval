// delayed-data-test: 延时数据端到端测试
// 测试流程：
// 1. 连接后端 WebSocket
// 2. 发送延时订阅消息 (type=21)
// 3. 向 Redis 发布模拟延时数据到 MTP:TM:TM_PARAM:{serialNum}:ALL:49
// 4. 验证 WebSocket 是否收到 type=21 的消息
//
// 用法: go run ./cmd/delayed-data-test
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/go-redis/redis/v8"
	ws "github.com/gorilla/websocket"
)

const (
	wsURL     = "ws://localhost:8001/api/socket/ait-info"
	redisAddr = "127.0.0.1:6379"
	pkgID     = "1245707_JA"
	delayChan = "MTP:TM:TM_PARAM:1245707:ALL:49" // 延时 Redis channel
	realChan  = "MTP:TM:TM_PARAM:1245707:ALL:48" // 实时 Redis channel
)

// connectAndPublish 连接 Redis 并发布测试数据，返回是否成功
func connectAndPublish(ctx context.Context) bool {
	rdb := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})
	defer rdb.Close()

	if err := rdb.Ping(ctx).Err(); err != nil {
		fmt.Printf("⚠️  Redis 连接失败: %v\n", err)
		return false
	}
	fmt.Println("✅ Redis 已连接")

	// 构建模拟延时数据
	testPayload := map[string]interface{}{
		"starCode": 1245707,
		"batchData": []map[string]interface{}{
			{
				"starCode":   1245707,
				"paramCode":  "JA0001",
				"rawValue":   "FF",
				"valueDesc":  "255",
				"gatherTime": "2026-07-10 12:00:00.000",
			},
			{
				"starCode":   1245707,
				"paramCode":  "JA0002",
				"rawValue":   "0A",
				"valueDesc":  "10",
				"gatherTime": "2026-07-10 12:00:00.000",
			},
		},
	}

	payloadJSON, _ := json.Marshal(testPayload)
	// Redis 消息是双重编码的 JSON 字符串（外层再包一层引号）
	doubleEncoded, _ := json.Marshal(string(payloadJSON))

	fmt.Printf("\n📤 发布模拟延时数据到 Redis channel: %s\n", delayChan)
	fmt.Printf("   payload: %s\n", string(payloadJSON))

	if err := rdb.Publish(ctx, delayChan, doubleEncoded).Err(); err != nil {
		fmt.Printf("❌ Redis 发布(延时)失败: %v\n", err)
		return false
	}
	fmt.Println("✅ Redis 发布(延时)成功")

	// 发布一条实时数据作为对照（不应收到，因为已切换到延时订阅）
	realPayload := map[string]interface{}{
		"starCode": 1245707,
		"batchData": []map[string]interface{}{
			{
				"starCode":   1245707,
				"paramCode":  "JA0003",
				"rawValue":   "BB",
				"valueDesc":  "187",
				"gatherTime": "2026-07-10 12:00:01.000",
			},
		},
	}
	realPayloadJSON, _ := json.Marshal(realPayload)
	realDoubleEncoded, _ := json.Marshal(string(realPayloadJSON))

	fmt.Printf("\n📤 发布模拟实时数据到 Redis channel: %s（不应收到，因为已切到延时）\n", realChan)
	if err := rdb.Publish(ctx, realChan, realDoubleEncoded).Err(); err != nil {
		fmt.Printf("❌ Redis 发布(实时)失败: %v\n", err)
	} else {
		fmt.Println("✅ Redis 发布(实时)成功")
	}

	return true
}

func main() {
	ctx := context.Background()
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)

	// === Step 1: 连接 WebSocket ===
	fmt.Println("=== 延时数据端到端测试 ===")
	fmt.Printf("WebSocket: %s\n", wsURL)
	fmt.Printf("Redis:     %s\n", redisAddr)
	fmt.Println()

	c, _, err := ws.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		log.Fatalf("❌ WebSocket 连接失败: %v", err)
	}
	defer c.Close()
	fmt.Println("✅ WebSocket 已连接")

	// === Step 2: 发送延时订阅 (type=21) ===
	subMsg := map[string]interface{}{
		"type":   21, // MsgTypeDelayedPackage
		"params": pkgID,
	}
	if err := c.WriteJSON(subMsg); err != nil {
		log.Fatalf("❌ 发送订阅失败: %v", err)
	}
	fmt.Printf("✅ 已发送延时订阅: {type: 21, params: %q}\n", pkgID)

	// === Step 3: 启动 WebSocket 读取 goroutine ===
	wsReceived := make(chan map[string]interface{}, 10)
	done := make(chan struct{})

	go func() {
		for {
			c.SetReadDeadline(time.Now().Add(60 * time.Second))
			_, message, err := c.ReadMessage()
			if err != nil {
				fmt.Printf("\n⚠️  WebSocket 读取结束: %v\n", err)
				close(done)
				return
			}

			var msg map[string]interface{}
			if err := json.Unmarshal(message, &msg); err != nil {
				fmt.Printf("⚠️  消息解析失败: %v\n", err)
				continue
			}

			t, _ := msg["type"].(float64)
			data, _ := json.Marshal(msg["data"])
			dataStr := string(data)
			if len(dataStr) > 300 {
				dataStr = dataStr[:300] + "..."
			}

			fmt.Printf("📨 收到 WS 消息: type=%.0f | %s\n", t, dataStr)
			wsReceived <- msg
		}
	}()

	// === Step 4: 等待 1 秒让订阅生效 ===
	time.Sleep(1 * time.Second)

	// === Step 5: 连接 Redis 并发布测试数据 ===
	redisOK := connectAndPublish(ctx)
	if !redisOK {
		fmt.Println("⚠️  Redis 不可用，将仅等待外部延时数据...")
	}

	// === Step 6: 等待并验证结果 ===
	fmt.Println("\n⏳ 等待 WebSocket 响应（最多 10 秒）...")

	timeout := time.After(10 * time.Second)
	delayedReceived := false
	realtimeReceived := false

	for {
		select {
		case msg := <-wsReceived:
			t, _ := msg["type"].(float64)
			switch int(t) {
			case 21:
				delayedReceived = true
				fmt.Println("✅✅✅ 成功收到延时数据 (type=21)！")
				data, _ := json.MarshalIndent(msg["data"], "   ", "  ")
				fmt.Printf("   数据: %s\n", string(data))
			case 2:
				realtimeReceived = true
				fmt.Println("⚠️  收到了实时数据 (type=2)，互斥可能有问题")
			default:
				fmt.Printf("ℹ️  收到其他类型消息: type=%.0f\n", t)
			}

		case <-timeout:
			fmt.Println("\n========== 测试结果 ==========")
			if delayedReceived {
				fmt.Println("✅ 延时数据接收：成功")
			} else {
				fmt.Println("❌ 延时数据接收：失败 — 未收到 type=21 的消息")
			}
			if realtimeReceived {
				fmt.Println("⚠️  实时数据泄漏：收到了 type=2（互斥可能有问题）")
			} else {
				fmt.Println("✅ 实时数据互斥：正常（未收到 type=2）")
			}
			fmt.Println("==============================")
			return

		case <-done:
			fmt.Println("⚠️  WebSocket 连接断开")
			return

		case <-interrupt:
			fmt.Println("\n手动中断")
			return
		}
	}
}
