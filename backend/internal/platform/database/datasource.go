package database

// datasource.go - 多数据源管理器
// 管理多个命名的数据库连接，支持动态注册和按名称获取

import (
	"database/sql"
	"fmt"
	"sync"
)

// Manager 全局数据源管理器（遵循项目 var DB / var RedisClient 惯例）
var Manager *DataSourceManager

// GetManager 获取全局数据源管理器
func GetManager() *DataSourceManager {
	return Manager
}

// DataSourceManager 管理多个命名的数据库连接
// 对应 Java 项目中 Baomidou 的 DynamicRoutingDataSource
type DataSourceManager struct {
	mu          sync.RWMutex
	datasources map[string]*sql.DB
	primary     string
}

// NewDataSourceManager 创建新的数据源管理器
func NewDataSourceManager() *DataSourceManager {
	return &DataSourceManager{
		datasources: make(map[string]*sql.DB),
	}
}

// Register 注册或替换一个命名数据源
func (m *DataSourceManager) Register(name string, db *sql.DB) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.datasources[name] = db
}

// SetPrimary 标记一个数据源为主数据源
func (m *DataSourceManager) SetPrimary(name string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.primary = name
}

// Get 根据名称获取数据源
func (m *DataSourceManager) Get(name string) (*sql.DB, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	db, ok := m.datasources[name]
	if !ok {
		return nil, fmt.Errorf("数据源未找到: %s（该型号数据库不存在或启动时连接失败）", name)
	}
	return db, nil
}

// GetPrimary 获取主数据源
func (m *DataSourceManager) GetPrimary() (*sql.DB, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.primary == "" {
		return nil, fmt.Errorf("未配置主数据源")
	}
	db, ok := m.datasources[m.primary]
	if !ok {
		return nil, fmt.Errorf("主数据源未找到: %s", m.primary)
	}
	return db, nil
}

// Names 返回所有已注册的数据源名称
func (m *DataSourceManager) Names() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	names := make([]string, 0, len(m.datasources))
	for k := range m.datasources {
		names = append(names, k)
	}
	return names
}

// Count 返回已注册的数据源数量
func (m *DataSourceManager) Count() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.datasources)
}

// CloseAll 关闭所有管理的连接
func (m *DataSourceManager) CloseAll() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for name, db := range m.datasources {
		if err := db.Close(); err != nil {
			fmt.Printf("关闭数据源 %s 失败: %v\n", name, err)
		}
	}
	m.datasources = make(map[string]*sql.DB)
}

// Execute 在指定数据源上执行函数（对标 Java 的 @DS 注解 + AitDynamicDataSourceCache.execute）
// 用法示例：
//
//	result, err := database.Manager.Execute("KT_4_B", func(db *sql.DB) (any, error) {
//	    return db.QueryContext(ctx, "SELECT * FROM B_PARAM")
//	})
func (m *DataSourceManager) Execute(styleCode string, fn func(db *sql.DB) (any, error)) (any, error) {
	db, err := m.Get(styleCode)
	if err != nil {
		return nil, err
	}
	return fn(db)
}

// ExecuteDB 在指定数据源上执行函数（通过完整数据源 key）
// 对标 Java 的 AitDynamicDataSourceCache.executeDB()
func (m *DataSourceManager) ExecuteDB(dataSourceKey string, fn func(db *sql.DB) (any, error)) (any, error) {
	db, err := m.Get(dataSourceKey)
	if err != nil {
		return nil, err
	}
	return fn(db)
}

// Exec 在指定数据源上执行写操作（INSERT/UPDATE/DELETE）
func (m *DataSourceManager) Exec(styleCode, query string, args ...any) (sql.Result, error) {
	db, err := m.Get(styleCode)
	if err != nil {
		return nil, err
	}
	return db.Exec(query, args...)
}

// Query 在指定数据源上执行查询，返回 *sql.Rows
func (m *DataSourceManager) Query(styleCode, query string, args ...any) (*sql.Rows, error) {
	db, err := m.Get(styleCode)
	if err != nil {
		return nil, err
	}
	return db.Query(query, args...)
}

// QueryRow 在指定数据源上执行单行查询
func (m *DataSourceManager) QueryRow(styleCode, query string, args ...any) *sql.Row {
	db, err := m.Get(styleCode)
	if err != nil {
		return nil
	}
	return db.QueryRow(query, args...)
}
