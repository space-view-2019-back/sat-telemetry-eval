// redis-test: 直接订阅 Redis TM_PARAM 通道，验证上游是否有数据推送
// 用法: go run ./cmd/redis-test [patterns...]
// 示例: go run ./cmd/redis-test "MTP:TM:TM_PARAM:*:ALL:*"
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/go-redis/redis/v8"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:6379", "Redis 地址")
	password := flag.String("password", "", "Redis 密码")
	db := flag.Int("db", 0, "Redis DB")
	timeout := flag.Duration("timeout", 60*time.Second, "监听超时")
	flag.Parse()

	patterns := flag.Args()
	if len(patterns) == 0 {
		// 默认监听所有卫星的 TM_PARAM 通道（实时+延时）
		patterns = []string{
			"MTP:TM:TM_PARAM:*:ALL:*",
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	client := redis.NewClient(&redis.Options{
		Addr:         *addr,
		Password:     *password,
		DB:           *db,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  *timeout + 5*time.Second,
		WriteTimeout: 5 * time.Second,
	})

	if err := client.Ping(ctx).Err(); err != nil {
		log.Fatalf("无法连接 Redis %s: %v", *addr, err)
	}
	log.Printf("已连接 Redis: %s (db=%d)", *addr, *db)

	pubsub := client.PSubscribe(ctx, patterns...)
	defer pubsub.Close()

	// 验证订阅成功
	msgi, err := pubsub.Receive(ctx)
	if err != nil {
		log.Fatalf("Redis 订阅失败: %v", err)
	}
	log.Printf("订阅确认: %#v", msgi)
	log.Printf("监听 patterns: %v", patterns)
	log.Printf("等待消息中（最多 %s）...", *timeout)

	ch := pubsub.Channel()
	count := 0
	startTime := time.Now()

	// 中断退出
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt)

	for {
		select {
		case <-ctx.Done():
			log.Printf("超时退出，共收到 %d 条消息", count)
			return
		case <-sigCh:
			log.Printf("收到中断信号，共收到 %d 条消息", count)
			return
		case msg, ok := <-ch:
			if !ok {
				log.Printf("channel 已关闭，共收到 %d 条消息", count)
				return
			}
			count++
			elapsed := time.Since(startTime)

			// 判断延时标识
			delayFlag := "未知"
			parts := strings.Split(msg.Channel, ":")
			if len(parts) >= 6 {
				switch parts[5] {
				case "48", "0x30", "30":
					delayFlag = "实时"
				case "49", "0x31", "31":
					delayFlag = "延时"
				default:
					delayFlag = parts[5]
				}
			}

			// 截断 payload 显示
			payload := msg.Payload
			if len(payload) > 300 {
				payload = payload[:300] + "...(truncated)"
			}

			fmt.Printf("[%05.1fs] #%d channel=%s (delay=%s) payloadLen=%d\n",
				elapsed.Seconds(), count, msg.Channel, delayFlag, len(msg.Payload))
			fmt.Printf("  payload=%s\n", payload)
		}
	}
}
