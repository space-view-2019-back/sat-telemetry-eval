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
	db, _ := sql.Open("sqlserver", fmt.Sprintf("server=%s;port=%d;user id=%s;password=%s;database=KT_4_B;encrypt=disable",
		ss.Host, ss.Port, ss.Username, ss.Password))
	defer db.Close()
	db.Ping()

	fmt.Println("==== B_PARA_CLASS CP ====")
	var classGUID int64
	var className string
	db.QueryRow(`SELECT PARA_CLASS_GUID, CLASS_NAME FROM B_PARA_CLASS WHERE CLASS_NAME='CP'`).Scan(&classGUID, &className)
	fmt.Printf("  class=%s guid=%d\n", className, classGUID)

	fmt.Println("\n==== B_PKG linked to CP class ====")
	rows, _ := db.Query(`SELECT PKG_CODE, PKG_FLAG, PKG_LEN, SUB_FLAG, PKG_DESC FROM B_PKG WHERE PKG_CODE='CP'`)
	for rows.Next() {
		var code, flag, desc string
		var ln, sub int
		rows.Scan(&code, &flag, &ln, &sub, &desc)
		fmt.Printf("  pkg=%s flag=%s len=%d sub=%d desc=%s\n", code, flag, ln, sub, desc)
	}
	rows.Close()

	fmt.Println("\n==== CP params (first 5) ====")
	rows2, _ := db.Query(`SELECT TOP 5 PARA_CODE, PARA_NAME, FRM_NUM, OFFSET_1 FROM B_PARAM p
		JOIN B_PARA_CLASS c ON p.PARA_CLASS_GUID=c.PARA_CLASS_GUID WHERE c.CLASS_NAME='CP' ORDER BY PARA_CODE`)
	for rows2.Next() {
		var code, name, frm string
		var off int
		rows2.Scan(&code, &name, &frm, &off)
		fmt.Printf("  %s %s FRM=%s OFF=%d\n", code, name, frm, off)
	}
	rows2.Close()
}
