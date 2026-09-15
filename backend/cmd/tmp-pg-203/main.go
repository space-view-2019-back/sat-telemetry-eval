package main

import (
	"fmt"
	"os"

	"sat-telemetry-eval/backend/internal/modules/judge"
	"sat-telemetry-eval/backend/internal/platform/config"
	"sat-telemetry-eval/backend/internal/platform/database"
)

func main() {
	if _, err := config.LoadConfig("configs/config.dev.yaml"); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	_ = database.InitSQLServer()
	repo := judge.NewRepository(database.Manager)
	style := "KT_4_B"
	for _, pg := range []int64{
		8465489497269665792, // bath
		8465490002893012992, // sat guid
		1245697,             // serial (cascader leaf)
		8465489268172587008, // style
	} {
		n, err := repo.CountParamRules(style, pg, "", 0)
		if err != nil {
			fmt.Printf("pg=%d ERR %v\n", pg, err)
		} else {
			fmt.Printf("pg=%d total_rules=%d\n", pg, n)
		}
		n3, _ := repo.CountParamRules(style, pg, "SP0003", 0)
		fmt.Printf("  SP0003 exact-ish count=%d\n", n3)
	}
}
