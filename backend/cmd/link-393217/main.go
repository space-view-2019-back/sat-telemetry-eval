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
	ss := cfg.Database.SQLServer
	openGlobal := func() *sql.DB {
		d, _ := sql.Open("sqlserver", fmt.Sprintf("server=%s;port=%d;user id=%s;password=%s;database=%s;encrypt=disable",
			ss.Host, ss.Port, ss.Username, ss.Password, ss.Database))
		if d.Ping() != nil {
			return nil
		}
		return d
	}
	openStyle := func(db string) *sql.DB {
		d, _ := sql.Open("sqlserver", fmt.Sprintf("server=%s;port=%d;user id=%s;password=%s;database=%s;encrypt=disable",
			ss.Host, ss.Port, ss.Username, ss.Password, db))
		if d.Ping() != nil {
			return nil
		}
		return d
	}

	const satID = int64(393217)

	fmt.Println("======== TD -> SQL 一一对照 (doc V1.11, 只读) ========")
	fmt.Println()

	// ---- TD sample ----
	fmt.Println("[1] TD s_paradata_393217_cp0001_30 LIMIT 1")
	c := tdengine.NewClient(cfg.Database.TDengine)
	ctx := context.Background()
	resp, err := c.Exec(ctx, `SELECT satellite_id, stm_code, stm_name, stm_guid, class, devcode, tbname
FROM s_paradata_393217_cp0001_30 LIMIT 1`)
	if err != nil {
		fmt.Println("  TD ERR:", err)
	} else if len(resp.Data) > 0 {
		row := resp.Data[0]
		fmt.Printf("  satellite_id=%v stm_code=%v stm_name=%v\n", row[0], row[1], row[2])
		fmt.Printf("  stm_guid=%v class=%v devcode=%v tbname=%v\n", row[3], row[4], row[5], row[6])
	}

	fmt.Println()
	fmt.Println("[2] Doc: satellite_id(TAG) = G_SATELITE.SATELITE_GUID")
	g := openGlobal()
	if g != nil {
		var name, code, dbName string
		var sn int64
		err := g.QueryRow(`SELECT SATELITE_NAME, SATELITE_CODE, SATELITE_SERIALNUM, SATELITE_DB_NAME
			FROM G_SATELITE WHERE SATELITE_GUID=@p1`, satID).Scan(&name, &code, &sn, &dbName)
		if err != nil {
			fmt.Printf("  G_SATELITE WHERE SATELITE_GUID=%d => (no rows)\n", satID)
		} else {
			fmt.Printf("  MATCH: %s code=%s serial=%d db=%s\n", name, code, sn, dbName)
		}

		err = g.QueryRow(`SELECT SATELITE_NAME, SATELITE_CODE, SATELITE_SERIALNUM, SATELITE_DB_NAME
			FROM G_SATELITE WHERE SATELITE_SERIALNUM=@p1`, satID).Scan(&name, &code, &sn, &dbName)
		if err != nil {
			fmt.Printf("  G_SATELITE WHERE SATELITE_SERIALNUM=%d => (no rows)\n", satID)
		} else {
			fmt.Printf("  MATCH by serial: %s code=%s GUID=%d db=%s\n", name, code, sn, dbName)
		}
		g.Close()
	}

	fmt.Println()
	fmt.Println("[3] Doc: stm_guid = B_PARAM.PARA_GUID (version design 3.4)")
	if resp != nil && len(resp.Data) > 0 {
		guid := fmt.Sprint(resp.Data[0][3])
		db := openStyle("KT_4_B")
		if db != nil {
			var code, pname, cls string
			err := db.QueryRow(`
				SELECT p.PARA_CODE, p.PARA_NAME, c.CLASS_NAME
				FROM B_PARAM p LEFT JOIN B_PARA_CLASS c ON p.PARA_CLASS_GUID=c.PARA_CLASS_GUID
				WHERE CAST(p.PARA_GUID AS VARCHAR(30))=@p1`, guid).Scan(&code, &pname, &cls)
			if err != nil {
				fmt.Printf("  KT_4_B.B_PARAM PARA_GUID=%s => (no rows)\n", guid)
			} else {
				fmt.Printf("  MATCH: %s %s class=%s (style DB KT_4_B)\n", code, pname, cls)
			}
			db.Close()
		}
	}

	fmt.Println()
	fmt.Println("[4] Doc: devcode -> G_DEVICE (equipment, not satellite)")
	if resp != nil && len(resp.Data) > 0 {
		devcode := fmt.Sprint(resp.Data[0][5])
		// extract YD_DJ_004 from devcode string
		g2 := openGlobal()
		if g2 != nil {
			rows, _ := g2.Query(`SELECT TOP 3 DEVICE_GUID, DEVICE_NAME, DEVICE_CODE, STATION_ID
				FROM G_DEVICE WHERE DEVICE_CODE LIKE 'YD_DJ_%' ORDER BY DEVICE_CODE`)
			fmt.Println("  TD devcode sample:", devcode)
			fmt.Println("  G_DEVICE YD_DJ_* (ground test equipment):")
			for rows.Next() {
				var dg, st sql.NullInt64
				var dn, dc string
				rows.Scan(&dg, &dn, &dc, &st)
				fmt.Printf("    %s %s station=%v\n", dc, dn, st)
			}
			rows.Close()
			g2.Close()
		}
	}

	fmt.Println()
	fmt.Println("[5] KT_4_B style -> satellites (SATELITE_DB_NAME=KT_4_B)")
	g3 := openGlobal()
	if g3 != nil {
		rows, _ := g3.Query(`
			SELECT s.SATELITE_GUID, s.SATELITE_NAME, s.SATELITE_CODE, s.SATELITE_SERIALNUM,
				b.BATH_NAME, b.BATH_SERIALNUM, st.STYLE_CODE
			FROM G_SATELITE s
			LEFT JOIN G_BATH b ON s.PARENT_GUID = b.BATH_GUID
			LEFT JOIN G_STYLE st ON b.STYLE_GUID = st.STYLE_GUID
			WHERE s.SATELITE_DB_NAME = 'KT_4_B' OR st.STYLE_CODE = 'KT_4_B'
			ORDER BY s.SATELITE_SERIALNUM`)
		fmt.Println("  style=KT_4_B satellites in G_SATELITE:")
		n := 0
		for rows.Next() {
			var guid, sn int64
			var bsn sql.NullInt64
			var name, code, bath, style sql.NullString
			rows.Scan(&guid, &name, &code, &sn, &bath, &bsn, &style)
			mark := ""
			if guid == satID || sn == satID {
				mark = " <-- matches 393217"
			}
			fmt.Printf("    GUID=%d serial=%d %s %s bath=%v(%v)%s\n", guid, sn, name.String, code.String, bath, bsn, mark)
			n++
			if n >= 15 {
				fmt.Println("    ...")
				break
			}
		}
		rows.Close()
		g3.Close()
	}

	fmt.Println()
	fmt.Println("[6] Encoding check: 393217 = bathSerial*65536 + idx")
	high := satID >> 16
	low := satID & 0xFFFF
	fmt.Printf("  393217 = 0x%X => high16=%d low16=%d (if bath=6 idx=1 => %d)\n", satID, high, low, high*65536+low)
	g4 := openGlobal()
	if g4 != nil {
		rows, _ := g4.Query(`
			SELECT s.SATELITE_GUID, s.SATELITE_NAME, s.SATELITE_CODE, s.SATELITE_SERIALNUM, b.BATH_SERIALNUM
			FROM G_SATELITE s JOIN G_BATH b ON s.PARENT_GUID = b.BATH_GUID
			WHERE b.BATH_SERIALNUM = @p1 AND s.SATELITE_SERIALNUM = @p2`, high, low)
		found := false
		for rows.Next() {
			found = true
			var guid, sn, bsn int64
			var name, code string
			rows.Scan(&guid, &name, &code, &sn, &bsn)
			fmt.Printf("  ENCODING MATCH: bathSerial=%d satIdx=%d => %s %s GUID=%d serial=%d\n", bsn, sn, name, code, guid, sn)
		}
		if !found {
			fmt.Printf("  G_SATELITE bathSerial=%d AND satSerial=%d => (no rows)\n", high, low)
		}
		rows.Close()
		g4.Close()
	}

	fmt.Println()
	fmt.Println("======== Summary ========")
	fmt.Println("Doc chain satellite_id -> G_SATELITE.SATELITE_GUID: see [2]")
	fmt.Println("Doc chain stm_guid -> B_PARAM.PARA_GUID: see [3]")
	fmt.Println("393217 is the TD tag; if [2] empty, no official satellite name in HT2_GLOBAL.")
}
