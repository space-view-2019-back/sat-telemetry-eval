package database

// sqlserver.go - SQL Server 多数据源初始化
// 对应 Java 项目中 RunAtStart + AitDynamicDataSourceCache 的功能
// 1. 连接主库（配置文件中定义）
// 2. 查询 G_STYLE 表获取子数据源配置
// 3. 动态注册每个子数据源

import (
	"database/sql"
	"fmt"

	_ "github.com/microsoft/go-mssqldb" // SQL Server 驱动
	"sat-telemetry-eval/backend/internal/platform/config"
)

// GStyle 对应 G_STYLE 表的行结构
// 对应 Java 项目中的 GStyle 实体
type GStyle struct {
	ID          int64
	StyleCode   string
	StyleName   string
	StyleDBIP   string
	StyleDBPort int
	StyleDBName string
	StyleDBUser string
	SytleDBPass string // 对应数据库列 SYTLE_DB_PASS（数据库列名存在拼写错误，Go 字段保持一致）
	Enabled     bool
}

// InitSQLServer 初始化 SQL Server 多数据源系统
// 遵循 主库+动态注册 模式：
// 1. 从配置文件连接主库
// 2. 查询 G_STYLE 表获取子数据源配置
// 3. 注册每个子数据源
func InitSQLServer() error {
	cfg := config.GetConfig()
	if !cfg.Database.SQLServer.Enabled {
		fmt.Println("SQL Server 未启用，跳过初始化")
		return nil
	}

	Manager = NewDataSourceManager()

	// Step 1: 连接主 SQL Server
	primaryDSN := cfg.Database.SQLServer.GetDSN()
	primaryDB, err := sql.Open("sqlserver", primaryDSN)
	if err != nil {
		return fmt.Errorf("连接主SQL Server失败: %w", err)
	}
	if err := primaryDB.Ping(); err != nil {
		return fmt.Errorf("主SQL Server ping失败: %w", err)
	}
	primaryDB.SetMaxOpenConns(cfg.Database.SQLServer.MaxOpenConns)
	primaryDB.SetMaxIdleConns(cfg.Database.SQLServer.MaxIdleConns)

	Manager.Register("primary", primaryDB)
	Manager.SetPrimary("primary")
	fmt.Println("SQL Server 主数据源连接成功")

	// Step 2: 加载静态配置的子数据源（如果有）
	for _, style := range cfg.Database.SQLServer.Styles {
		if err := registerStaticStyle(style, cfg); err != nil {
			fmt.Printf("警告: 注册静态数据源 %s 失败: %v\n", style.StyleCode, err)
		}
	}

	// Step 3: 查询 G_STYLE 表获取动态数据源配置
	styles, err := loadStyleConfigs(primaryDB)
	if err != nil {
		fmt.Printf("警告: 加载动态数据源配置失败: %v\n", err)
		// 非致命错误：主数据源仍可用
	} else {
		// Step 4: 注册每个动态数据源
		for _, style := range styles {
			if !style.Enabled {
				continue
			}
			if err := registerDynamicStyle(style, cfg); err != nil {
				fmt.Printf("警告: 注册数据源 %s 失败: %v\n", style.StyleCode, err)
			}
		}
	}

	fmt.Printf("SQL Server 多数据源初始化完成，共 %d 个数据源\n", Manager.Count())
	return nil
}

// registerStaticStyle 注册配置文件中静态定义的子数据源
func registerStaticStyle(styleCfg config.SQLServerStyleConfig, cfg *config.Config) error {
	dsn := fmt.Sprintf("sqlserver://%s:%s@%s:%d?database=%s&encrypt=disable",
		styleCfg.Username, styleCfg.Password,
		styleCfg.Host, styleCfg.Port,
		styleCfg.Database)

	db, err := sql.Open("sqlserver", dsn)
	if err != nil {
		return fmt.Errorf("打开连接失败: %w", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return fmt.Errorf("ping失败: %w", err)
	}
	db.SetMaxOpenConns(cfg.Database.SQLServer.MaxOpenConns)
	db.SetMaxIdleConns(cfg.Database.SQLServer.MaxIdleConns)

	Manager.Register(styleCfg.StyleCode, db)
	fmt.Printf("注册静态数据源: %s (%s:%d/%s)\n",
		styleCfg.StyleCode, styleCfg.Host, styleCfg.Port, styleCfg.Database)
	return nil
}

// registerDynamicStyle 注册从 G_STYLE 表读取的动态子数据源
func registerDynamicStyle(style *GStyle, cfg *config.Config) error {
	dsn := fmt.Sprintf("sqlserver://%s:%s@%s:%d?database=%s&encrypt=disable",
		style.StyleDBUser, style.SytleDBPass,
		style.StyleDBIP, style.StyleDBPort,
		style.StyleDBName)

	db, err := sql.Open("sqlserver", dsn)
	if err != nil {
		return fmt.Errorf("打开连接失败: %w", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return fmt.Errorf("ping失败: %w", err)
	}
	db.SetMaxOpenConns(cfg.Database.SQLServer.MaxOpenConns)
	db.SetMaxIdleConns(cfg.Database.SQLServer.MaxIdleConns)

	Manager.Register(style.StyleCode, db)
	fmt.Printf("注册动态数据源: %s (%s:%d/%s)\n",
		style.StyleCode, style.StyleDBIP, style.StyleDBPort, style.StyleDBName)
	return nil
}

// loadStyleConfigs 从主数据库查询 G_STYLE 配置表
// 对应 Java 项目中 RunAtStart 的 styleService.list()
func loadStyleConfigs(db *sql.DB) ([]*GStyle, error) {
	query := `
		SELECT STYLE_GUID, STYLE_CODE, STYLE_NAME,
			   STYLE_DB_IP, STYLE_DB_PORT, STYLE_DB_NAME,
			   STYLE_DB_USER, SYTLE_DB_PASS
		FROM G_STYLE`

	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("查询G_STYLE表失败: %w", err)
	}
	defer rows.Close()

	var styles []*GStyle
	for rows.Next() {
		s := &GStyle{}
		err := rows.Scan(
			&s.ID, &s.StyleCode, &s.StyleName,
			&s.StyleDBIP, &s.StyleDBPort, &s.StyleDBName,
			&s.StyleDBUser, &s.SytleDBPass,
		)
		if err != nil {
			return nil, fmt.Errorf("扫描G_STYLE行失败: %w", err)
		}
		s.Enabled = true // 从数据库读取的默认启用
		styles = append(styles, s)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历G_STYLE结果集失败: %w", err)
	}

	return styles, nil
}
