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
	db, _ := sql.Open("sqlserver", dsn)
	db.Ping()

	fmt.Println("=== G_BATH BATH_NO=6 ===")
	rows, _ := db.Query(`
		SELECT b.BATH_NAME, b.BATH_CODE, b.BATH_NO, b.BATH_SERIALNUM, st.STYLE_CODE
		FROM G_BATH b JOIN G_STYLE st ON b.STYLE_GUID=st.STYLE_GUID WHERE b.BATH_NO=6`)
	n := 0
	for rows.Next() {
		n++
		var bno, bsn int64
		var name, code, style string
		rows.Scan(&name, &code, &bno, &bsn, &style)
		fmt.Printf("  %s code=%s BATH_NO=%d BATH_SN=%d style=%s\n", name, code, bno, bsn, style)
	}
	if n == 0 {
		fmt.Println("  (no rows)")
	}
	rows.Close()

	fmt.Println("\n=== G_SATELITE: BATH_NO=6 AND SATELLITE_NO=1 ===")
	rows2, _ := db.Query(`
		SELECT s.SATELITE_NAME, s.SATELITE_CODE, s.SATELITE_SERIALNUM, s.SATELITE_GUID
		FROM G_SATELITE s JOIN G_BATH b ON s.PARENT_GUID=b.BATH_GUID
		WHERE b.BATH_NO=6 AND s.SATELITE_NO=1`)
	n2 := 0
	for rows2.Next() {
		n2++
		var guid, sn int64
		var name, code string
		rows2.Scan(&name, &code, &sn, &guid)
		fmt.Printf("  => %s %s serial=%d GUID=%d\n", name, code, sn, guid)
	}
	if n2 == 0 {
		fmt.Println("  (no rows)")
	}
	rows2.Close()

	fmt.Println("\n=== MTP partition id 393217 = 6*65536+1 hypothesis ===")
	fmt.Println("  If MTP uses (BATH_NO<<16)|SATELLITE_NO, real satellite is above row.")
}
