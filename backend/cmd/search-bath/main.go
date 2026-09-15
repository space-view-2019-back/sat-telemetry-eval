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
	defer db.Close()
	db.Ping()

	fmt.Println("=== 鉴定件203星 层级 ===")
	rows, _ := db.Query(`SELECT s.SATELITE_GUID, s.SATELITE_NAME, s.SATELITE_CODE, s.SATELITE_SERIALNUM, s.PARENT_GUID,
		b.BATH_NAME, b.BATH_SERIALNUM, st.STYLE_NAME, st.STYLE_CODE, st.STYLE_SERIALNUM
		FROM G_SATELITE s
		LEFT JOIN G_BATH b ON s.PARENT_GUID = b.BATH_GUID
		LEFT JOIN G_STYLE st ON b.STYLE_GUID = st.STYLE_GUID
		WHERE s.SATELITE_NAME LIKE '%鉴定件203%'`)
	for rows.Next() {
		var guid, sn, pg int64
		var bsn, stsn sql.NullInt64
		var name, code, bn, sn2, sc sql.NullString
		rows.Scan(&guid, &name, &code, &sn, &pg, &bn, &bsn, &sn2, &sc, &stsn)
		fmt.Printf("sat GUID=%d name=%s serial=%d parent=%d bath=%v(%v) style=%v(%v) styleSerial=%v\n",
			guid, name, sn, pg, bn, bsn, sn2, sc, stsn)
	}
	rows.Close()

	fmt.Println("\n=== KT_4_B 批次 PC002 卫星 (CS203-CS210) ===")
	rows2, _ := db.Query(`SELECT s.SATELITE_GUID, s.SATELITE_NAME, s.SATELITE_CODE, s.SATELITE_SERIALNUM,
		b.BATH_NAME, b.BATH_CODE, b.BATH_SERIALNUM, st.STYLE_SERIALNUM
		FROM G_SATELITE s
		LEFT JOIN G_BATH b ON s.PARENT_GUID = b.BATH_GUID
		LEFT JOIN G_STYLE st ON b.STYLE_GUID = st.STYLE_GUID
		WHERE s.SATELITE_CODE LIKE 'KT_4_B_PC002%'
		ORDER BY s.SATELITE_SERIALNUM`)
	for rows2.Next() {
		var guid, sn int64
		var bsn, stsn sql.NullInt64
		var name, code, bn, bc sql.NullString
		rows2.Scan(&guid, &name, &code, &sn, &bn, &bc, &bsn, &stsn)
		fmt.Printf("%s serial=%d bath=%v serial=%v styleSerial=%v\n", name, sn, bn, bsn, stsn)
	}
	rows2.Close()

	// 尝试 serial 编码: (bathSerial<<16)|index
	fmt.Println("\n=== 若 satID=(bathSerial<<16)|idx，匹配 393217 (6,1) ===")
	rows3, _ := db.Query(`SELECT s.SATELITE_NAME, s.SATELITE_CODE, s.SATELITE_SERIALNUM, b.BATH_SERIALNUM,
		(b.BATH_SERIALNUM * 65536 + 1) AS computed_id
		FROM G_SATELITE s
		JOIN G_BATH b ON s.PARENT_GUID = b.BATH_GUID
		WHERE b.BATH_SERIALNUM IS NOT NULL AND (b.BATH_SERIALNUM * 65536 + 1) = 393217`)
	for rows3.Next() {
		var sn, bathSn, computed int64
		var name, code string
		rows3.Scan(&name, &code, &sn, &bathSn, &computed)
		fmt.Printf("MATCH: %s code=%s satSerial=%d bathSerial=%d => %d\n", name, code, sn, bathSn, computed)
	}
	rows3.Close()
}
