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
	const (
		tag393217  = int64(393217)
		tdStmGUID  = int64(7468557098359218176)
		tdStmGUID2 = int64(7468557098600194048)
	)

	open := func(db string) *sql.DB {
		d, _ := sql.Open("sqlserver", fmt.Sprintf("server=%s;port=%d;user id=%s;password=%s;database=%s;encrypt=disable",
			ss.Host, ss.Port, ss.Username, ss.Password, db))
		if d.Ping() != nil {
			return nil
		}
		return d
	}

	fmt.Println("=== 393217 不是 SATELITE_GUID/SERIALNUM — 还能是什么？ ===\n")

	// TD fields
	c := tdengine.NewClient(cfg.Database.TDengine)
	r, _ := c.Exec(context.Background(), `SELECT satellite_id, stm_guid, stm_code, class, devcode, tbname
FROM s_paradata_393217_cp0001_30 LIMIT 1`)
	var tdSat, tdGuid, tdCode, tdClass, tdDev, tdTb string
	if len(r.Data) > 0 {
		row := r.Data[0]
		tdSat, tdCode, tdClass, tdDev, tdTb = fmt.Sprint(row[0]), fmt.Sprint(row[2]), fmt.Sprint(row[3]), fmt.Sprint(row[4]), fmt.Sprint(row[5])
		tdGuid = fmt.Sprint(row[1])
	}
	fmt.Printf("TD: tag=%s stm_guid=%s code=%s class=%s\n  devcode=%s\n  tbname=%s\n\n", tdSat, tdGuid, tdCode, tdClass, tdDev, tdTb)

	// A) stm_guid -> B_PARAM.PARA_GUID -> PARENT_GUID -> G_SATELITE
	fmt.Println("[A] stm_guid -> B_PARAM.PARA_GUID -> PARENT_GUID -> G_SATELITE")
	db := open("KT_4_B")
	if db != nil {
		for _, g := range []int64{tdStmGUID, tdStmGUID2} {
			var pg sql.NullInt64
			var code, name string
			err := db.QueryRow(`SELECT PARA_CODE, PARA_NAME, PARENT_GUID FROM B_PARAM WHERE PARA_GUID=@p1`, g).
				Scan(&code, &name, &pg)
			if err != nil {
				fmt.Printf("  PARA_GUID=%d => not in KT_4_B.B_PARAM\n", g)
				continue
			}
			fmt.Printf("  PARA_GUID=%d => %s %s PARENT_GUID=%v\n", g, code, name, pg)
			if pg.Valid {
				lookupSat(open(ss.Database), pg.Int64)
			}
		}
		db.Close()
	}

	// B) 393217 as SATELITE_NO / composite
	fmt.Println("\n[B] G_SATELITE: SATELITE_NO or composite fields")
	g := open(ss.Database)
	if g != nil {
		rows, _ := g.Query(`
			SELECT s.SATELITE_GUID, s.SATELITE_NAME, s.SATELITE_CODE, s.SATELITE_SERIALNUM, s.SATELITE_NO,
				b.BATH_SERIALNUM, b.BATH_NO, st.STYLE_CODE, st.STYLE_SERIALNUM
			FROM G_SATELITE s
			LEFT JOIN G_BATH b ON s.PARENT_GUID=b.BATH_GUID
			LEFT JOIN G_STYLE st ON b.STYLE_GUID=st.STYLE_GUID
			WHERE s.SATELITE_NO=@p1 OR s.SATELITE_SERIALNUM=@p2
			   OR (st.STYLE_CODE='KT_4_B' AND s.SATELITE_NO=1)
			ORDER BY s.SATELITE_SERIALNUM`, int(tag393217&0xFFFF), tag393217)
		n := 0
		for rows.Next() {
			n++
			var guid, sn int64
			var sno, bsn, bno, stsn sql.NullInt64
			var name, code, style sql.NullString
			rows.Scan(&guid, &name, &code, &sn, &sno, &bsn, &bno, &style, &stsn)
			fmt.Printf("  %s serial=%d no=%v bathSn=%v bathNo=%v style=%v\n", name.String, sn, sno, bsn, bno, style)
		}
		if n == 0 {
			fmt.Println("  (no match by SATELITE_NO or 393217 serial)")
		}
		rows.Close()

		// KT_4_B style info
		var styleName, styleCode string
		var styleSN sql.NullInt64
		_ = g.QueryRow(`SELECT STYLE_NAME, STYLE_CODE, STYLE_SERIALNUM FROM G_STYLE WHERE STYLE_CODE='KT_4_B'`).
			Scan(&styleName, &styleCode, &styleSN)
		fmt.Printf("\n  G_STYLE KT_4_B: %s STYLE_SERIALNUM=%v\n", styleName, styleSN)
		if styleSN.Valid {
			computed := styleSN.Int64*65536 + 1
			fmt.Printf("  STYLE_SERIALNUM*65536+1 = %d (compare 393217)\n", computed)
		}
		g.Close()
	}

	// C) devcode station -> satellites tested there
	fmt.Println("\n[C] YD_DJ_004 station -> G_TEST_PACKAGE / recent context")
	g2 := open(ss.Database)
	if g2 != nil {
		var stID int64
		var stName, stCode string
		_ = g2.QueryRow(`SELECT s.STATION_ID, s.STATION_NAME, s.STATION_CODE
			FROM G_DEVICE d JOIN G_STATION s ON d.STATION_ID=s.STATION_ID
			WHERE d.DEVICE_CODE='YD_DJ_004'`).Scan(&stID, &stName, &stCode)
		fmt.Printf("  device YD_DJ_004 => station %s (%s) id=%d\n", stName, stCode, stID)

		rows, _ := g2.Query(`
			SELECT TOP 10 tp.TEST_PACKAGE_NAME, tp.SATELLITE_GUID, s.SATELITE_NAME, s.SATELITE_SERIALNUM
			FROM G_TEST_PACKAGE tp
			LEFT JOIN G_SATELITE s ON tp.SATELLITE_GUID=s.SATELITE_GUID
			WHERE tp.STATION_GUID=@p1 OR tp.STATION_GUID=CAST(@p1 AS VARCHAR(30))
			ORDER BY tp.UPDATE_TIME DESC`, stID)
		n := 0
		for rows.Next() {
			n++
			var sg, sn sql.NullInt64
			var pkg, sname sql.NullString
			rows.Scan(&pkg, &sg, &sname, &sn)
			fmt.Printf("  pkg=%s sat=%v serial=%v %s\n", pkg, sg, sn, sname)
		}
		if n == 0 {
			fmt.Println("  (no G_TEST_PACKAGE at this station)")
		}
		rows.Close()
		g2.Close()
	}

	// D) s_testrecord on TD: satellite_id uses SERIALNUM (1245708 etc)
	fmt.Println("\n[D] TD s_testrecord: satellite_id 实际用的是 SERIALNUM（文档子表例）")
	r2, err := c.Exec(context.Background(), `SELECT DISTINCT satellite_id FROM s_testrecord LIMIT 20`)
	if err != nil {
		fmt.Println("  TD err:", err)
	} else {
		fmt.Print("  TD s_testrecord satellite_id samples: ")
		for i, row := range r2.Data {
			if i > 0 {
				fmt.Print(", ")
			}
			fmt.Print(row[0])
		}
		fmt.Println()
		fmt.Println("  => 1245708 等 = G_SATELITE.SATELITE_SERIALNUM，不是 GUID")
	}

	fmt.Println("\n[E] 393217 与 testrecord 里 SERIALNUM 对比")
	if g := open(ss.Database); g != nil {
		err := g.QueryRow(`SELECT SATELITE_NAME, SATELITE_CODE, SATELITE_GUID FROM G_SATELITE WHERE SATELITE_SERIALNUM=@p1`, tag393217).Scan(new(string), new(string), new(int64))
		if err != nil {
			fmt.Printf("  393217 不是 G_SATELITE.SATELITE_SERIALNUM\n")
		}
		g.Close()
	}

	fmt.Println("\n=== 结论 ===")
	fmt.Println("TD 字段名叫 satellite_id，但 393217 对不上 G_SATELITE 的 GUID 和 SERIALNUM。")
	fmt.Println("同库 s_testrecord 的 satellite_id 用的是 SERIALNUM（如 1245708）。")
	fmt.Println("393217 更可能是 MTP 分表用的内部分区 ID（tbname 第一段），不是配置库卫星主键。")
	fmt.Println("真正卫星应通过 stm_guid->B_PARAM->PARENT_GUID 或测试上下文查 — 当前 stm_guid 也未命中 KT_4_B。")
}

func lookupSat(g *sql.DB, parentGUID int64) {
	if g == nil {
		return
	}
	var name, code string
	var sn int64
	err := g.QueryRow(`SELECT SATELITE_NAME, SATELITE_CODE, SATELITE_SERIALNUM FROM G_SATELITE WHERE SATELITE_GUID=@p1`, parentGUID).
		Scan(&name, &code, &sn)
	if err != nil {
		fmt.Printf("    PARENT_GUID=%d => G_SATELITE (no rows)\n", parentGUID)
	} else {
		fmt.Printf("    => SATELLITE %s %s serial=%d GUID=%d\n", name, code, sn, parentGUID)
	}
}
