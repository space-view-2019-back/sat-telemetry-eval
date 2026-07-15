package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/microsoft/go-mssqldb"
)

func main() {
	dsn := "server=10.67.206.6;port=1433;database=HT2_GLOBAL;user id=sa;password=pass@word1"
	db, err := sql.Open("sqlserver", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	rows, err := db.Query(`SELECT SATELITE_GUID, SATELITE_NAME, SATELITE_CODE, SATELITE_SERIALNUM, SATELITE_DB_NAME
		FROM G_SATELITE WHERE SATELITE_SERIALNUM > 0 ORDER BY SATELITE_SERIALNUM`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	fmt.Println("GUID | name | code | serialNum | dbName")
	for rows.Next() {
		var guid int64
		var name, code, dbName string
		var sn int64
		if err := rows.Scan(&guid, &name, &code, &sn, &dbName); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%d | %s | %s | %d | %s\n", guid, name, code, sn, dbName)
	}
}
