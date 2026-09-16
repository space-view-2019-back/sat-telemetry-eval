package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/microsoft/go-mssqldb"
	"sat-telemetry-eval/backend/internal/platform/config"
)

func main() {
	cfg, err := config.LoadConfig("configs/config.dev.yaml")
	if err != nil {
		log.Fatal(err)
	}
	ss := cfg.Database.SQLServer
	dsn := fmt.Sprintf("server=%s;port=%d;user id=%s;password=%s;database=%s;encrypt=disable",
		ss.Host, ss.Port, ss.Username, ss.Password, ss.Database)
	db, err := sql.Open("sqlserver", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatal("ping:", err)
	}
	rows, err := db.Query(`SELECT SATELITE_GUID, SATELITE_NAME, SATELITE_CODE, SATELITE_SERIALNUM, SATELITE_DB_NAME
		FROM G_SATELITE WHERE SATELITE_SERIALNUM > 0 ORDER BY SATELITE_SERIALNUM`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	fmt.Println("GUID | name | code | serialNum | dbName")
	for rows.Next() {
		var guid int64
		var name, code, dbName string
		var sn int64
		if err := rows.Scan(&guid, &name, &code, &sn, &dbName); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%d | %s | %s | %d | %s\n", guid, name, code, sn, dbName)
	}
	var name, code string
	err = db.QueryRow(`SELECT SATELITE_NAME, SATELITE_CODE FROM G_SATELITE WHERE SATELITE_GUID = @p1`, int64(393217)).Scan(&name, &code)
	if err == nil {
		fmt.Printf("\nGUID 393217 => name=%s code=%s\n", name, code)
	} else {
		fmt.Printf("\nGUID 393217 not found: %v\n", err)
	}
}
