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

	fmt.Println("==== CP0001 PARA_GUID in KT_4_B (compare TD stm_guid 7468557098359218176) ====")
	db := open("KT_4_B")
	if db != nil {
		rows, _ := db.Query(`SELECT PARA_GUID, PARA_CODE, PARA_NAME, PARENT_GUID FROM B_PARAM WHERE PARA_CODE IN ('CP0001','CP0002')`)
		for rows.Next() {
			var guid, pg sql.NullString
			var code, name string
			rows.Scan(&guid, &code, &name, &pg)
			fmt.Printf("  PARA_GUID=%s code=%s parent=%s\n", guid.String, code, pg.String)
		}
		rows.Close()
		// try bigint compare
		var code, name string
		err := db.QueryRow(`SELECT PARA_CODE, PARA_NAME FROM B_PARAM WHERE PARA_GUID=7468557098359218176`).Scan(&code, &name)
		fmt.Printf("  lookup bigint stm_guid: err=%v\n", err)
		db.Close()
	}

	fmt.Println("\n==== HT2_GLOBAL: any table with 393217 ====")
	g := open(ss.Database)
	if g != nil {
		queries := []struct{ label, sql string }{
			{"G_TEST_PACKAGE.SATELLITE_GUID", `SELECT TOP 5 TEST_PACKAGE_NAME, SATELLITE_GUID FROM G_TEST_PACKAGE WHERE SATELLITE_GUID=393217`},
			{"G_STATION via YD_DJ_004 station", `SELECT s.STATION_ID, s.STATION_NAME, s.STATION_CODE, d.DEVICE_CODE
				FROM G_DEVICE d JOIN G_STATION s ON d.STATION_ID=s.STATION_ID WHERE d.DEVICE_CODE='YD_DJ_004'`},
			{"G_STYLE STYLE_SERIALNUM=6", `SELECT STYLE_GUID, STYLE_NAME, STYLE_CODE, STYLE_SERIALNUM FROM G_STYLE WHERE STYLE_SERIALNUM=6`},
			{"G_BATH BATH_SERIALNUM=6", `SELECT BATH_GUID, BATH_NAME, BATH_CODE, BATH_SERIALNUM FROM G_BATH WHERE BATH_SERIALNUM=6`},
		}
		for _, q := range queries {
			fmt.Printf("\n-- %s --\n", q.label)
			rows, err := g.Query(q.sql)
			if err != nil {
				fmt.Println(" ERR:", err)
				continue
			}
			cols, _ := rows.Columns()
			n := 0
			for rows.Next() {
				vals := make([]interface{}, len(cols))
				ptrs := make([]interface{}, len(cols))
				for i := range vals {
					ptrs[i] = &vals[i]
				}
				rows.Scan(ptrs...)
				fmt.Println(vals)
				n++
			}
			if n == 0 {
				fmt.Println("(no rows)")
			}
			rows.Close()
		}
		g.Close()
	}
}
