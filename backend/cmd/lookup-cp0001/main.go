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
	dsn := fmt.Sprintf("server=%s;port=%d;user id=%s;password=%s;database=%s;encrypt=disable",
		ss.Host, ss.Port, ss.Username, ss.Password, ss.Database)
	g, _ := sql.Open("sqlserver", dsn)
	defer g.Close()
	g.Ping()

	fmt.Println("==== B_PKG CP package in KT_4_B ====")
	db, _ := sql.Open("sqlserver", fmt.Sprintf("server=%s;port=%d;user id=%s;password=%s;database=KT_4_B;encrypt=disable",
		ss.Host, ss.Port, ss.Username, ss.Password))
	defer db.Close()
	db.Ping()

	rows, _ := db.Query(`SELECT PKG_CODE, PKG_FLAG, PKG_LEN, PKG_DESC FROM B_PKG WHERE PKG_CODE='CP' OR PKG_CODE LIKE '%CP%'`)
	for rows.Next() {
		var code, flag, desc string
		var ln int
		rows.Scan(&code, &flag, &ln, &desc)
		fmt.Printf("  pkg=%s flag=%s len=%d desc=%s\n", code, flag, ln, desc)
	}
	rows.Close()

	fmt.Println("\n==== CP0001 detail KT_4_B ====")
	var paraCode, paraName, className, frmNum string
	var offset1 int
	db.QueryRow(`
		SELECT p.PARA_CODE, p.PARA_NAME, c.CLASS_NAME, p.FRM_NUM, p.OFFSET_1
		FROM B_PARAM p JOIN B_PARA_CLASS c ON p.PARA_CLASS_GUID=c.PARA_CLASS_GUID
		WHERE p.PARA_CODE='CP0001'`).Scan(&paraCode, &paraName, &className, &frmNum, &offset1)
	fmt.Printf("  code=%s name=%s class=%s FRM_NUM=%s OFFSET_1=%d\n", paraCode, paraName, className, frmNum, offset1)

	fmt.Println("\n==== Search device 839900000012 / YD_DJ ====")
	rows2, err := g.Query(`SELECT DEVICE_GUID, DEVICE_NAME, DEVICE_CODE, STATION_ID FROM G_DEVICE
		WHERE DEVICE_CODE LIKE '%839900000012%' OR DEVICE_CODE LIKE '%YD_DJ%' OR DEVICE_NAME LIKE '%对接%' OR DEVICE_NAME LIKE '%Abutment%'`)
	if err != nil {
		fmt.Println(" err:", err)
	} else {
		for rows2.Next() {
			var guid, st int64
			var name, code string
			rows2.Scan(&guid, &name, &code, &st)
			fmt.Printf("  dev GUID=%d name=%s code=%s station=%d\n", guid, name, code, st)
		}
		rows2.Close()
	}

	fmt.Println("\n==== Satellites with SATELITE_CODE like JD or 鉴定 ====")
	rows3, _ := g.Query(`SELECT SATELITE_GUID, SATELITE_NAME, SATELITE_CODE, SATELITE_SERIALNUM FROM G_SATELITE
		WHERE SATELITE_NAME LIKE '%鉴定%' OR SATELITE_DB_NAME LIKE '%JD%' ORDER BY SATELITE_SERIALNUM`)
	for rows3.Next() {
		var guid, sn int64
		var name, code string
		rows3.Scan(&guid, &name, &code, &sn)
		fmt.Printf("  %s serial=%d code=%s guid=%d\n", name, sn, code, guid)
	}
	rows3.Close()
}
