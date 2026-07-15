package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"github.com/go-redis/redis/v8"
)

type payload struct {
	StarCode  int `json:"starCode"`
	BatchData []struct {
		StarCode  int    `json:"starCode"`
		ParamCode string `json:"paramCode"`
	} `json:"batchData"`
}

func main() {
	addr := flag.String("addr", "127.0.0.1:6379", "Redis 地址")
	password := flag.String("password", "", "Redis 密码")
	db := flag.Int("db", 0, "Redis DB")
	timeout := flag.Duration("timeout", 120*time.Second, "监听时长")
	patterns := flag.String("patterns", "MTP:TM:TM_PARAM:*:ALL:*", "逗号分隔的 pattern 列表")
	flag.Parse()
	patternList := strings.Split(*patterns, ",")

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	client := redis.NewClient(&redis.Options{
		Addr: *addr, Password: *password, DB: *db,
		DialTimeout: 5 * time.Second,
	})
	if err := client.Ping(ctx).Err(); err != nil {
		log.Fatalf("无法连接 Redis: %v", err)
	}

	pubsub := client.PSubscribe(ctx, patternList...)
	defer pubsub.Close()
	if _, err := pubsub.Receive(ctx); err != nil {
		log.Fatalf("订阅失败: %v", err)
	}
	log.Printf("监听 patterns: %v", patternList)
	// 当 context 超时或取消时，主动关闭 pubsub 以让 Channel() 退出
	go func() {
		<-ctx.Done()
		pubsub.Close()
	}()

	prefixes := make(map[string]int)
	packageIDs := make(map[string]bool)
	channels := make(map[string]int)
	count := 0
	parseFails := 0

	sig := make(chan struct{})
	go func() {
		for msg := range pubsub.Channel() {
			count++
			channels[msg.Channel]++

			// Redis 消息是双重编码的 JSON 字符串：外层是 JSON 字符串字面量，内层是 JSON 对象
			var raw string
			var toParse []byte
			if err := json.Unmarshal([]byte(msg.Payload), &raw); err == nil {
				toParse = []byte(raw)
			} else {
				toParse = []byte(msg.Payload)
			}

			var p payload
			if err := json.Unmarshal(toParse, &p); err != nil {
				parseFails++
				if parseFails <= 3 {
					log.Printf("解析失败 (channel=%s): %v payload首200: %s", msg.Channel, err, truncate(string(toParse), 200))
				}
				continue
			}
			for _, item := range p.BatchData {
				sc := p.StarCode
				if item.StarCode != 0 {
					sc = item.StarCode
				}
				pc := item.ParamCode
				var prefix string
				// 取前 2 个字母字符
				for _, r := range pc {
					if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || r == '_' {
						prefix += string(r)
						if len(prefix) == 2 {
							break
						}
					}
				}
				if prefix != "" {
					prefixes[prefix]++
					packageIDs[fmt.Sprintf("%d_%s", sc, prefix)] = true
				}
			}
		}
		close(sig)
	}()

	<-ctx.Done()
	<-sig

	fmt.Printf("\n=== 统计 ===\n")
	fmt.Printf("消息总数: %d (解析失败: %d)\n", count, parseFails)
	fmt.Printf("\nChannel 分布:\n")
	for k, v := range channels {
		fmt.Printf("  %s: %d\n", k, v)
	}

	keys := make([]string, 0, len(prefixes))
	for k := range prefixes {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fmt.Printf("\nparamCode 前缀（包键）分布:\n")
	for _, k := range keys {
		fmt.Printf("  %s: %d\n", k, prefixes[k])
	}

	pkgList := make([]string, 0, len(packageIDs))
	for k := range packageIDs {
		pkgList = append(pkgList, k)
	}
	sort.Strings(pkgList)
	fmt.Printf("\n观测到的 packageID（starCode_prefix）:\n")
	for _, k := range pkgList {
		fmt.Printf("  %s\n", k)
	}

	// 检查 AD / AS
	if prefixes["AD"] > 0 || prefixes["AS"] > 0 {
		fmt.Printf("\n✓ 观测到 AD/AS 前缀\n")
	} else {
		fmt.Printf("\n✗ 未观测到 AD/AS 前缀 — 前端订阅的 1245707_AD/1245707_AS 在上游数据中不存在\n")
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
