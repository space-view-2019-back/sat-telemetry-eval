package main
import ("database/sql"; "fmt"; _ "github.com/microsoft/go-mssqldb"; "sat-telemetry-eval/backend/internal/platform/config")
func main() {
 cfg,_ := config.LoadConfig("configs/config.dev.yaml"); ss := cfg.Database.SQLServer
 dsn := fmt.Sprintf("server=%s;port=%d;user id=%s;password=%s;database=KT_4_B_JD;encrypt=disable", ss.Host, ss.Port, ss.Username, ss.Password)
 db,_ := sql.Open("sqlserver", dsn); defer db.Close(); db.Ping()
 fmt.Println("=== B_PARAM columns ===")
 rows,_ := db.Query(`SELECT COLUMN_NAME FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_NAME='B_PARAM' ORDER BY ORDINAL_POSITION`)
 for rows.Next() { var c string; rows.Scan(&c); fmt.Println(c) }
 rows.Close()
 fmt.Println("\n=== CP0001/CP0002 ===")
 rows2,_ := db.Query(`SELECT TOP 5 PARA_CODE, PARA_NAME FROM B_PARAM WHERE PARA_CODE IN ('CP0001','CP0002','cp0001','cp0002')`)
 for rows2.Next() { var code,name string; rows2.Scan(&code,&name); fmt.Printf("%s %s\n", code, name) }
 rows2.Close()
}
