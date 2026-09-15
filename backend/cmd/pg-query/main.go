package main

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"sat-telemetry-eval/backend/internal/platform/config"
)

func main() {
	cfg, err := config.LoadConfig("configs/config.dev.yaml")
	if err != nil {
		log.Fatal(err)
	}
	pg := cfg.Database.PostgreSQL
	url := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		pg.Username, pg.Password, pg.Host, pg.Port, pg.Database, pg.SSLMode)
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	rows, err := pool.Query(context.Background(), `SELECT id, name, satellite_name, parent_guid, style_code FROM daily_report_config ORDER BY id`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	fmt.Println("id | name | satellite_name | parent_guid | style_code")
	for rows.Next() {
		var id int64
		var name, satName, parentGUID, styleCode string
		if err := rows.Scan(&id, &name, &satName, &parentGUID, &styleCode); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%d | %s | %s | %s | %s\n", id, name, satName, parentGUID, styleCode)
	}
}
