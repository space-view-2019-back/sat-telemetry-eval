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

	pkgs := []string{"xs", "xt", "yy", "za", "zd", "zb", "mn", "xh", "zz", "wd"}
	fmt.Println("==== KT_4_B 参数包 CLASS_NAME 匹配 tmpkgblock 后缀 ====")
	db := open("KT_4_B")
	if db != nil {
		for _, p := range pkgs {
			var name string
			err := db.QueryRow(`SELECT TOP 1 CLASS_NAME FROM B_PARA_CLASS WHERE CLASS_NAME=@p1 OR CLASS_NAME LIKE @p2`,
				p, p+"%").Scan(&name)
			if err == nil {
				fmt.Printf("  %s => %s\n", p, name)
			}
		}
		db.Close()
	}

	fmt.Println("\n==== 393217 十六进制分解 0x60001 ====")
	fmt.Printf("  high16=%d low16=%d (bathSerial=6, idx=1 假设)\n", 393217>>16, 393217&0xFFFF)

	fmt.Println("\n==== G_STYLE STYLE_SERIALNUM=6 的型号 ====")
	g := open(ss.Database)
	if g != nil {
		rows, _ := g.Query(`SELECT STYLE_GUID, STYLE_NAME, STYLE_CODE, STYLE_SERIALNUM FROM G_STYLE WHERE STYLE_SERIALNUM=6`)
		for rows.Next() {
			var guid, sn int64
			var name, code string
			rows.Scan(&guid, &name, &code, &sn)
			fmt.Printf("  style GUID=%d %s %s serial=%d\n", guid, name, code, sn)
		}
		rows.Close()
		g.Close()
	}
}
