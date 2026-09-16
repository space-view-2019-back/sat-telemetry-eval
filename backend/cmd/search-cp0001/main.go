package main

import (
	"database/sql"
	"fmt"

	_ "github.com/microsoft/go-mssqldb"
	"sat-telemetry-eval/backend/internal/platform/config"
)

func main() {
	cfg, _ := config.LoadConfig("configs/config.dev.yaml")
	ss := cfg.Database.SQLServer
	primary, _ := sql.Open("sqlserver", fmt.Sprintf("server=%s;port=%d;user id=%s;password=%s;database=%s;encrypt=disable",
		ss.Host, ss.Port, ss.Username, ss.Password, ss.Database))
	defer primary.Close()
	primary.Ping()

	rows, _ := primary.Query(`SELECT DISTINCT SATELITE_DB_NAME FROM G_SATELITE WHERE SATELITE_DB_NAME <> '' ORDER BY SATELITE_DB_NAME`)
	var dbs []string
	for rows.Next() {
		var db string
		rows.Scan(&db)
		dbs = append(dbs, db)
	}
	rows.Close()

	fmt.Println("=== 各库 B_PARAM 含 CP0001 ===")
	for _, dbName := range dbs {
		dsn := fmt.Sprintf("server=%s;port=%d;user id=%s;password=%s;database=%s;encrypt=disable",
			ss.Host, ss.Port, ss.Username, ss.Password, dbName)
		sub, err := sql.Open("sqlserver", dsn)
		if err != nil || sub.Ping() != nil {
			continue
		}
		var cnt int
		err = sub.QueryRow(`SELECT COUNT(1) FROM B_PARAM WHERE PARA_CODE IN ('CP0001','cp0001')`).Scan(&cnt)
		if err == nil && cnt > 0 {
			var code, name string
			_ = sub.QueryRow(`SELECT TOP 1 PARA_CODE, PARA_NAME FROM B_PARAM WHERE PARA_CODE IN ('CP0001','cp0001')`).Scan(&code, &name)
			fmt.Printf("%s: %d rows, example %s %s\n", dbName, cnt, code, name)
		}
		sub.Close()
	}
}
