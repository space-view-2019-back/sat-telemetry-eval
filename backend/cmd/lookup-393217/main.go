package main

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/microsoft/go-mssqldb"
	"sat-telemetry-eval/backend/internal/platform/config"
	"sat-telemetry-eval/backend/internal/platform/tdengine"
)

func main() {
	cfg, _ := config.LoadConfig("configs/config.dev.yaml")

	// TD: 393217 在哪些超级表/子表
	c := tdengine.NewClient(cfg.Database.TDengine)
	ctx := context.Background()
	fmt.Println("==== TDengine ht2_data: satellite_id=393217 ====")
	for _, q := range []string{
		"SELECT 's_paradata' AS st, COUNT(*) FROM s_paradata WHERE satellite_id=393217",
		"SELECT 's_datablock' AS st, COUNT(*) FROM s_datablock WHERE satellite_id=393217",
		"SELECT 's_tmpkgblock' AS st, COUNT(*) FROM s_tmpkgblock WHERE satellite_id=393217",
		"SELECT DISTINCT tbname FROM s_paradata WHERE satellite_id=393217",
		"SELECT DISTINCT tbname FROM s_datablock WHERE satellite_id=393217",
		"SELECT DISTINCT tbname FROM s_tmpkgblock WHERE satellite_id=393217",
		"SELECT stm_code, COUNT(*) FROM s_paradata WHERE satellite_id=393217 GROUP BY stm_code",
	} {
		resp, err := c.Exec(ctx, q)
		if err != nil {
			fmt.Printf("%s => ERR: %v\n", q, err)
			continue
		}
		fmt.Printf("%s => %v\n", q, resp.Data)
	}

	// SQL Server: 393217 可能映射
	ss := cfg.Database.SQLServer
	dsn := fmt.Sprintf("server=%s;port=%d;user id=%s;password=%s;database=%s;encrypt=disable",
		ss.Host, ss.Port, ss.Username, ss.Password, ss.Database)
	db, _ := sql.Open("sqlserver", dsn)
	defer db.Close()
	db.Ping()

	fmt.Println("\n==== SQL Server HT2_GLOBAL: 393217 检索 ====")
	queries := []struct{ label, sql string }{
		{"G_SATELITE.SATELITE_GUID", `SELECT SATELITE_GUID, SATELITE_NAME, SATELITE_CODE, SATELITE_SERIALNUM FROM G_SATELITE WHERE SATELITE_GUID=393217 OR SATELITE_SERIALNUM=393217`},
		{"G_SATELITE 子表名编码 (bathSerial<<16|idx)", `SELECT s.SATELITE_GUID, s.SATELITE_NAME, s.SATELITE_SERIALNUM, b.BATH_NAME, b.BATH_SERIALNUM,
			(b.BATH_SERIALNUM * 65536 + s.SATELITE_SERIALNUM) AS computed
			FROM G_SATELITE s JOIN G_BATH b ON s.PARENT_GUID=b.BATH_GUID
			WHERE (b.BATH_SERIALNUM * 65536 + 1) = 393217 OR (b.BATH_SERIALNUM * 65536 + s.SATELITE_SERIALNUM) = 393217`},
		{"G_DEVICE", `SELECT TOP 5 * FROM G_DEVICE WHERE CAST(DEVICE_GUID AS VARCHAR(30))='393217'`},
		{"G_BATH BATH_SERIALNUM=6", `SELECT BATH_GUID, BATH_NAME, BATH_CODE, BATH_SERIALNUM FROM G_BATH WHERE BATH_SERIALNUM=6`},
	}
	for _, q := range queries {
		fmt.Printf("\n-- %s --\n", q.label)
		rows, err := db.Query(q.sql)
		if err != nil {
			fmt.Println("ERR:", err)
			continue
		}
		cols, _ := rows.Columns()
		fmt.Println(cols)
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
			if n >= 10 {
				break
			}
		}
		if n == 0 {
			fmt.Println("(no rows)")
		}
		rows.Close()
	}

	// CP0001/CP0002 参数属于哪个库/哪颗星
	fmt.Println("\n==== CP0001 参数定义所在库 ====")
	for _, dbName := range []string{"KT_4_B", "KT_4_B_JD", "KT_4_C_JD"} {
		sub, _ := sql.Open("sqlserver", fmt.Sprintf("server=%s;port=%d;user id=%s;password=%s;database=%s;encrypt=disable",
			ss.Host, ss.Port, ss.Username, ss.Password, dbName))
		if sub.Ping() != nil {
			sub.Close()
			continue
		}
		var code, name string
		err := sub.QueryRow(`SELECT TOP 1 PARA_CODE, PARA_NAME FROM B_PARAM WHERE PARA_CODE IN ('CP0001','cp0001')`).Scan(&code, &name)
		if err == nil {
			fmt.Printf("%s: %s %s\n", dbName, code, name)
		}
		sub.Close()
	}
}
