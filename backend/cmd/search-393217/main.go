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
	open := func(dbName string) *sql.DB {
		dsn := fmt.Sprintf("server=%s;port=%d;user id=%s;password=%s;database=%s;encrypt=disable",
			ss.Host, ss.Port, ss.Username, ss.Password, dbName)
		db, err := sql.Open("sqlserver", dsn)
		if err != nil || db.Ping() != nil {
			return nil
		}
		return db
	}

	// G_DEVICE 结构
	db := open(ss.Database)
	if db != nil {
		fmt.Println("=== G_DEVICE 列 ===")
		rows, _ := db.Query(`SELECT COLUMN_NAME, DATA_TYPE FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_NAME='G_DEVICE' ORDER BY ORDINAL_POSITION`)
		for rows.Next() {
			var c, t string
			rows.Scan(&c, &t)
			fmt.Printf("  %s %s\n", c, t)
		}
		rows.Close()

		fmt.Println("\n=== G_DEVICE 搜索 393217 ===")
		rows2, err := db.Query(`SELECT TOP 20 * FROM G_DEVICE WHERE CAST(DEVICE_GUID AS VARCHAR(30)) LIKE '%393217%'
			OR CAST(DEVICE_SERIALNUM AS VARCHAR(30)) LIKE '%393217%'
			OR DEVICE_CODE LIKE '%393217%' OR DEVICE_NAME LIKE '%393217%'`)
		if err != nil {
			fmt.Println("err:", err)
		} else {
			cols, _ := rows2.Columns()
			fmt.Println(cols)
			for rows2.Next() {
				vals := make([]interface{}, len(cols))
				ptrs := make([]interface{}, len(cols))
				for i := range vals {
					ptrs[i] = &vals[i]
				}
				rows2.Scan(ptrs...)
				fmt.Println(vals)
			}
			rows2.Close()
		}
		db.Close()
	}

	// KT_4_B_JD 鉴定件库
	fmt.Println("\n=== KT_4_B_JD 卫星/设备 ===")
	jd := open("KT_4_B_JD")
	if jd != nil {
		rows, _ := jd.Query(`SELECT SATELITE_GUID, SATELITE_NAME, SATELITE_CODE, SATELITE_SERIALNUM FROM G_SATELITE`)
		if rows != nil {
			for rows.Next() {
				var guid, sn int64
				var name, code string
				rows.Scan(&guid, &name, &code, &sn)
				fmt.Printf("GUID=%d name=%s code=%s serial=%d\n", guid, name, code, sn)
			}
			rows.Close()
		} else {
			// 可能没有 G_SATELITE，列出表
			trows, _ := jd.Query(`SELECT TABLE_NAME FROM INFORMATION_SCHEMA.TABLES WHERE TABLE_TYPE='BASE TABLE' AND TABLE_NAME LIKE '%SAT%' OR TABLE_NAME LIKE '%DEV%' OR TABLE_NAME LIKE '%PARA%' OR TABLE_NAME LIKE '%TM%'`)
			for trows.Next() {
				var t string
				trows.Scan(&t)
				fmt.Println(t)
			}
			trows.Close()
		}
		jd.Close()
	}

	// 鉴定件203星
	fmt.Println("\n=== HT2_GLOBAL 鉴定件203 ===")
	db2 := open(ss.Database)
	rows3, _ := db2.Query(`SELECT SATELITE_GUID, SATELITE_NAME, SATELITE_CODE, SATELITE_SERIALNUM, SATELITE_DB_NAME
		FROM G_SATELITE WHERE SATELITE_NAME LIKE '%鉴定%' OR SATELITE_DB_NAME='KT_4_B_JD'`)
	for rows3.Next() {
		var guid, sn int64
		var name, code, dbName string
		rows3.Scan(&guid, &name, &code, &sn, &dbName)
		fmt.Printf("GUID=%d name=%s code=%s serial=%d db=%s\n", guid, name, code, sn, dbName)
	}
	rows3.Close()
	db2.Close()
}
