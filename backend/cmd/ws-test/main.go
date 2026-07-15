// ws-test: WebSocket 订阅测试客户端
// 用法: go run ./cmd/ws-test [wsURL] [type] [params]
// 示例: go run ./cmd/ws-test ws://localhost:8001/socket/ait-info 2 1245707_JA
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	ws "github.com/gorilla/websocket"
)

func main() {
	wsURL := "ws://localhost:8001/socket/ait-info"
	msgType := 2
	params := "1245707_JA"

	if len(os.Args) > 1 {
		wsURL = os.Args[1]
	}
	if len(os.Args) > 2 {
		fmt.Sscanf(os.Args[2], "%d", &msgType)
	}
	if len(os.Args) > 3 {
		params = os.Args[3]
	}

	fmt.Printf("连接: %s\n", wsURL)
	fmt.Printf("订阅: {type: %d, params: %q}\n", msgType, params)

	c, _, err := ws.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		log.Fatalf("连接失败: %v", err)
	}
	defer c.Close()
	fmt.Println("✓ WebSocket 已连接")

	// 发送订阅
	sub := map[string]interface{}{
		"type":   msgType,
		"params": params,
	}
	if err := c.WriteJSON(sub); err != nil {
		log.Fatalf("发送订阅失败: %v", err)
	}
	fmt.Println("✓ 订阅消息已发送，等待数据...")

	// 超时：30 秒内无消息则退出
	done := make(chan struct{})
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)

	go func() {
		msgCount := 0
		for {
			c.SetReadDeadline(time.Now().Add(30 * time.Second))
			_, message, err := c.ReadMessage()
			if err != nil {
				fmt.Printf("\n读取结束: %v\n", err)
				close(done)
				return
			}
			msgCount++

			var msg map[string]interface{}
			if err := json.Unmarshal(message, &msg); err == nil {
				t, _ := msg["type"].(float64)
				data, _ := json.Marshal(msg["data"])
				dataStr := string(data)
				if len(dataStr) > 200 {
					dataStr = dataStr[:200] + "..."
				}
				fmt.Printf("[%d] type=%.0f | %s\n", msgCount, t, dataStr)
			} else {
				fmt.Printf("[%d] raw: %s\n", msgCount, string(message))
			}
		}
	}()

	select {
	case <-done:
	case <-interrupt:
		fmt.Println("\n手动中断")
		c.WriteMessage(ws.CloseMessage, ws.FormatCloseMessage(ws.CloseNormalClosure, ""))
		time.Sleep(time.Second)
	}
}
