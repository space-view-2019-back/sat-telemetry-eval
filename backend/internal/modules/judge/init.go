package judge

import (
	"sat-telemetry-eval/backend/internal/platform/database"
)

// NewWithManager 使用 DataSourceManager 创建完整的判读模块服务
func NewWithManager(manager *database.DataSourceManager) (*Service, *Handler, error) {
	repo := NewRepository(manager)
	svc := NewService(repo)
	handler := NewHandler(svc)
	return svc, handler, nil
}
