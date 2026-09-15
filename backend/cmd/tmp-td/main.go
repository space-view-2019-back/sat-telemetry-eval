package main

import (
	"context"
	"fmt"

	"sat-telemetry-eval/backend/internal/platform/config"
	"sat-telemetry-eval/backend/internal/platform/tdengine"
)

func main() {
	cfg, err := config.LoadConfig("configs/config.dev.yaml")
	if err != nil {
		panic(err)
	}
	c := tdengine.NewClient(cfg.Database.TDengine)
	ctx := context.Background()
	sat := "1245697"
	queries := []string{
		fmt.Sprintf("SELECT COUNT(*), MIN(stm_stime), MAX(stm_stime) FROM ht2_data.s_paradata WHERE satellite_id=%s AND stm_code='sp0002'", sat),
		fmt.Sprintf("SELECT DISTINCT stm_code FROM ht2_data.s_paradata WHERE satellite_id=%s LIMIT 40", sat),
		"SELECT tbname, stm_code, stm_name FROM ht2_data.s_paradata WHERE satellite_id=1245697 AND stm_name LIKE '%版本%' LIMIT 10",
		"SELECT COUNT(*), LAST(stm_value), LAST(stm_valuedesc) FROM ht2_data.s_paradata WHERE satellite_id=1245697 AND stm_name LIKE '%版本%'",
	}
	for _, q := range queries {
		fmt.Println("\n===", q, "===")
		resp, err := c.Exec(ctx, q)
		if err != nil {
			fmt.Println("ERR:", err)
			continue
		}
		for _, row := range resp.Data {
			fmt.Println(row)
		}
	}
}
