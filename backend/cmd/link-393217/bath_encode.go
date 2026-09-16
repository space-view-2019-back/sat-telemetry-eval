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
	const target = int64(393217)

	fmt.Println("=== KT_4_B: which satellite encodes to 393217? ===")
	rows, _ := db.Query(`
		SELECT s.SATELITE_NAME, s.SATELITE_SERIALNUM, s.SATELITE_GUID, s.SATELITE_NO,
			b.BATH_NO, b.BATH_SERIALNUM, b.BATH_NAME
		FROM G_SATELITE s
		LEFT JOIN G_BATH b ON s.PARENT_GUID=b.BATH_GUID
		LEFT JOIN G_STYLE st ON b.STYLE_GUID=st.STYLE_GUID
		WHERE st.STYLE_CODE='KT_4_B'`)
	for rows.Next() {
		var guid, sn int64
		var sno, bno, bsn sql.NullInt64
		var name, bath sql.NullString
		rows.Scan(&name, &sn, &guid, &sno, &bno, &bsn, &bath)
		if bno.Valid && sno.Valid {
			if bno.Int64*65536+sno.Int64 == target {
				fmt.Printf("MATCH BATH_NO(%d)*65536+SAT_NO(%d): %s serial=%d GUID=%d\n", bno.Int64, sno.Int64, name.String, sn, guid)
			}
		}
		if bsn.Valid && sno.Valid {
			if bsn.Int64*65536+sno.Int64 == target {
				fmt.Printf("MATCH BATH_SN(%d)*65536+SAT_NO(%d): %s serial=%d GUID=%d\n", bsn.Int64, sno.Int64, name.String, sn, guid)
			}
		}
	}
	rows.Close()

	fmt.Printf("\n393217 = 0x%X => high=%d low=%d\n", target, target>>16, target&0xFFFF)
	fmt.Println("If high=6 low=1 => BATH_NO=6 SATELLITE_NO=1 (not BATH_SERIALNUM)")
}
