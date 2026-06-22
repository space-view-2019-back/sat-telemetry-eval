package migrations

// migration.go - 数据库迁移执行
// 负责扫描和执行迁移文件

import (
	"database/sql"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"sat-telemetry-eval/backend/internal/platform/database"
)

// RunMigrations 执行数据库迁移
func RunMigrations() {
	db := GetDB()

	// 创建 schema_migrations 表
	createMigrationsTable(db)

	// 扫描迁移文件
	migrationFiles := scanMigrationFiles()

	// 按版本号排序
	sort.Strings(migrationFiles)

	// 执行未应用的迁移
	for _, file := range migrationFiles {
		version := extractVersion(file)
		if !isMigrationApplied(db, version) {
			fmt.Printf("执行迁移: %s\n", file)
			executeMigration(db, file, version)
		}
	}
}

// createMigrationsTable 创建迁移记录表
func createMigrationsTable(db *sql.DB) {
	query := `
	CREATE TABLE IF NOT EXISTS schema_migrations (
		id BIGSERIAL PRIMARY KEY,
		version VARCHAR(255) NOT NULL,
		filename VARCHAR(255) NOT NULL,
		applied_at TIMESTAMP DEFAULT NOW()
	)`
	_, err := db.Exec(query)
	if err != nil {
		panic(fmt.Sprintf("创建schema_migrations表失败: %v", err))
	}
}

// scanMigrationFiles 扫描迁移文件
func scanMigrationFiles() []string {
	var files []string
	migrationsDir := "internal/platform/migrations"

	err := filepath.WalkDir(migrationsDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".sql") {
			files = append(files, path)
		}
		return nil
	})

	if err != nil {
		panic(fmt.Sprintf("扫描迁移文件失败: %v", err))
	}

	return files
}

// extractVersion 提取版本号
func extractVersion(filename string) string {
	base := filepath.Base(filename)
	parts := strings.Split(base, "_")
	return parts[0]
}

// isMigrationApplied 检查迁移是否已应用
func isMigrationApplied(db *sql.DB, version string) bool {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version = $1", version).Scan(&count)
	if err != nil {
		panic(fmt.Sprintf("检查迁移状态失败: %v", err))
	}
	return count > 0
}

// executeMigration 执行迁移
func executeMigration(db *sql.DB, filename string, version string) {
	content, err := os.ReadFile(filename)
	if err != nil {
		panic(fmt.Sprintf("读取迁移文件失败: %v", err))
	}

	// 执行 SQL
	_, err = db.Exec(string(content))
	if err != nil {
		panic(fmt.Sprintf("执行迁移失败 %s: %v", filename, err))
	}

	// 记录迁移
	_, err = db.Exec("INSERT INTO schema_migrations (version, filename) VALUES ($1, $2)", version, filepath.Base(filename))
	if err != nil {
		panic(fmt.Sprintf("记录迁移失败: %v", err))
	}
}

// GetDB 获取数据库连接
func GetDB() *sql.DB {
	// 从 database 包获取 DB 实例
	return database.GetDB()
}
