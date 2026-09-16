package main

import (
	"database/sql"
	"fmt"
	"strings"

	_ "github.com/microsoft/go-mssqldb"
	"sat-telemetry-eval/backend/internal/platform/config"
)

func main() {
	cfg, _ := config.LoadConfig("configs/config.dev.yaml")
	ss := cfg.Database.SQLServer
	dbs := []string{"TMP", "KT_4_B", "ZDS01", "SJTB"}
	for _, dbName := range dbs {
		connStr := fmt.Sprintf("server=%s;port=%d;user id=%s;password=%s;database=%s;encrypt=disable",
			ss.Host, ss.Port, ss.Username, ss.Password, dbName)
		db, err := sql.Open("sqlserver", connStr)
		if err != nil {
			fmt.Printf("open %s err: %v\n", dbName, err)
			continue
		}
		if err := db.Ping(); err != nil {
			fmt.Printf("ping %s err: %v\n", dbName, err)
			db.Close()
			continue
		}
		fmt.Printf("\n=== DB %s ===\n", dbName)
		rows, err := db.Query(`SELECT TABLE_NAME FROM INFORMATION_SCHEMA.TABLES WHERE TABLE_TYPE='BASE TABLE' ORDER BY TABLE_NAME`)
		if err != nil {
			fmt.Println("query err", err)
			db.Close()
			continue
		}
		for rows.Next() {
			var t string
			_ = rows.Scan(&t)
			upper := strings.ToUpper(t)
			if strings.Contains(upper, "PARAM") || strings.Contains(upper, "TM") || strings.Contains(upper, "DATA") || strings.Contains(upper, "HIS") || strings.Contains(upper, "MON") {
				fmt.Println(t)
			}
		}
		rows.Close()
		db.Close()
	}
}
