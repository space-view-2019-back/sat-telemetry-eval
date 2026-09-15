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
	open := func(db string) *sql.DB {
		d, _ := sql.Open("sqlserver", fmt.Sprintf("server=%s;port=%d;user id=%s;password=%s;database=%s;encrypt=disable",
			ss.Host, ss.Port, ss.Username, ss.Password, db))
		if d.Ping() != nil {
			return nil
		}
		return d
	}

	// stm_guid from local export sample
	guids := []int64{7468557098359218176, 7468557098600194048}

	fmt.Println("==== B_PARAM by PARA_GUID (stm_guid link per doc 3.4) ====")
	db := open("KT_4_B")
	for _, g := range guids {
		var code, name, className string
		err := db.QueryRow(`
			SELECT p.PARA_CODE, p.PARA_NAME, c.CLASS_NAME
			FROM B_PARAM p LEFT JOIN B_PARA_CLASS c ON p.PARA_CLASS_GUID=c.PARA_CLASS_GUID
			WHERE p.PARA_GUID=@p1`, g).Scan(&code, &name, &className)
		if err != nil {
			fmt.Printf("  guid=%d not found: %v\n", g, err)
		} else {
			fmt.Printf("  guid=%d => %s %s (class=%s)\n", g, code, name, className)
		}
	}
	db.Close()

	fmt.Println("\n==== G_SATELITE: doc says satellite_id TAG = SATELITE_GUID ====")
	g := open(ss.Database)
	rows, _ := g.Query(`SELECT TOP 5 SATELITE_GUID, SATELITE_NAME, SATELITE_CODE, SATELITE_SERIALNUM FROM G_SATELITE WHERE SATELITE_SERIALNUM BETWEEN 393200 AND 393300 OR SATELITE_GUID BETWEEN 393200 AND 393300`)
	for rows.Next() {
		var guid, sn int64
		var name, code string
		rows.Scan(&guid, &name, &code, &sn)
		fmt.Printf("  GUID=%d serial=%d %s %s\n", guid, sn, name, code)
	}
	rows.Close()
	g.Close()
}
