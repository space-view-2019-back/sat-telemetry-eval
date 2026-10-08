// ws-type21-test: 验证前端 type=21 + pkgCodes 订阅是否能收到数据
// 用法: go run ./cmd/ws-type21-test
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	ws "github.com/gorilla/websocket"
)

type subscribeMsg struct {
	Type   int    `json:"type"`
	Params string `json:"params"`
}

type serverMsg struct {
	Type int              `json:"type"`
	Data json.RawMessage  `json:"data,omitempty"`
}

func main() {
	url := flag.String("url", "ws://localhost:8002/socket/ait-info", "WebSocket URL")
	timeout := flag.Duration("timeout", 30*time.Second, "监听时长")
	params := flag.String("params", "1245707_AD,1245707_AS,1245708_AD,1245708_AS,1245709_AD,1245709_AS", "订阅参数")
	msgType := flag.Int("type", 21, "订阅的 WS 消息类型 (2=实时, 21=延时)")
	flag.Parse()

	log.Printf("连接 %s", *url)
	c, _, err := ws.DefaultDialer.Dial(*url, nil)
	if err != nil {
		log.Fatalf("连接失败: %v", err)
	}
	defer c.Close()
	log.Printf("WebSocket 已连接")

	// 发送订阅
	sub := subscribeMsg{Type: *msgType, Params: *params}
	if err := c.WriteJSON(sub); err != nil {
		log.Fatalf("发送订阅失败: %v", err)
	}
	log.Printf("已发送订阅: type=%d, params=%s", sub.Type, sub.Params)

	// 心跳 goroutine（type=0 每 10 秒）
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			hb := map[string]int{"type": 0}
			if err := c.WriteJSON(hb); err != nil {
				log.Printf("心跳发送失败: %v", err)
				return
			}
		}
	}()

	// 接收消息
	count := 0
	typeCounts := make(map[int]int)
	samplePrinted := 0
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt)

	done := make(chan struct{})
	go func() {
		for {
			_, msg, err := c.ReadMessage()
			if err != nil {
				log.Printf("读取失败: %v", err)
				close(done)
				return
			}
			var m serverMsg
			if err := json.Unmarshal(msg, &m); err != nil {
				log.Printf("解析失败: %v payload=%s", err, string(msg))
				continue
			}
			count++
			typeCounts[m.Type]++

			// 打印前 3 条完整消息
			if samplePrinted < 3 {
				samplePrinted++
				payload := string(m.Data)
				if len(payload) > 400 {
					payload = payload[:400] + "..."
				}
				fmt.Printf("[MSG#%d] type=%d data=%s\n", count, m.Type, payload)
			}
		}
	}()

	// 等待超时或中断
	select {
	case <-time.After(*timeout):
	case <-sigCh:
	case <-done:
	}

	fmt.Printf("\n=== 统计 ===\n")
	fmt.Printf("共收到 %d 条消息\n", count)
	for t, c := range typeCounts {
		fmt.Printf("  type=%d: %d 条\n", t, c)
	}
	if count == 0 {
		fmt.Printf("\n✗ 没有收到任何数据！\n")
		fmt.Printf("  可能原因:\n")
		fmt.Printf("  1. 订阅 type=%d (延时) 但上游仅有实时数据 (channel :48)\n", *msgType)
		fmt.Printf("  2. 卫星 1245708 不在后端 Redis 订阅列表中\n")
	}
}
