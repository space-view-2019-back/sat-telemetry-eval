package satellite

import (
	"fmt"

	"sat-telemetry-eval/backend/internal/platform/database"
)

// NewWithManager 使用 DataSourceManager 创建完整的卫星模块服务
// 从主数据源(HT2_GLOBAL)获取数据库连接
func NewWithManager(manager *database.DataSourceManager) (*Service, *Handler, error) {
	db, err := manager.GetPrimary()
	if err != nil {
		return nil, nil, fmt.Errorf("获取主数据源失败: %w", err)
	}

	repo := NewRepository(db)
	svc := NewService(repo)
	handler := NewHandler(svc)
	return svc, handler, nil
}
