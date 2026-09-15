package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"sat-telemetry-eval/backend/internal/platform/config"
	"sat-telemetry-eval/backend/internal/platform/tdengine"
)

func main() {
	cfg, err := config.LoadConfig("configs/config.dev.yaml")
	if err != nil {
		fmt.Println("load config:", err)
		os.Exit(1)
	}
	td := cfg.Database.TDengine
	fmt.Printf("TDengine: %s:%d db=%s user=%s\n", td.Host, td.Port, td.Database, td.Username)
	client := tdengine.NewClient(td)
	if !client.Enabled() {
		fmt.Println("TDengine not enabled")
		os.Exit(1)
	}
	ctx := context.Background()
	queries := []string{
		"DESCRIBE s_paradata",
		"SELECT DISTINCT stm_satid FROM s_paradata LIMIT 20",
		"SELECT tbname FROM s_paradata LIMIT 5",
	}
	for _, q := range queries {
		fmt.Printf("\n=== %s ===\n", q)
		resp, err := client.Exec(ctx, q)
		if err != nil {
			fmt.Println("ERR:", err)
			continue
		}
		fmt.Printf("rows=%d\n", resp.Rows)
		for i, row := range resp.Data {
			if i >= 15 {
				fmt.Printf("... (%d more rows)\n", len(resp.Data)-15)
				break
			}
			fmt.Println(row)
		}
	}

	// 从子表名解析卫星标识：s_paradata_{sat}_{paraCode}_{n}
	resp, err := client.Exec(ctx, "SELECT DISTINCT tbname FROM s_paradata LIMIT 50")
	if err == nil && len(resp.Data) > 0 {
		sats := map[string]struct{}{}
		for _, row := range resp.Data {
			if len(row) == 0 {
				continue
			}
			tb := fmt.Sprint(row[0])
			parts := strings.Split(tb, "_")
			if len(parts) >= 3 && parts[0] == "s" && parts[1] == "paradata" {
				sats[parts[2]] = struct{}{}
			}
		}
		fmt.Println("\n=== 子表名解析出的卫星标识 ===")
		for s := range sats {
			fmt.Println(s)
		}
	}
}
