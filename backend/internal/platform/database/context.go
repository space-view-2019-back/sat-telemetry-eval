package database

// context.go - 请求级数据源上下文切换
// 对应 Java 项目中 Baomidou 的 DynamicDataSourceContextHolder
// Go 没有 ThreadLocal，使用 context.Context 实现 goroutine 级别的数据源传播

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/gin-gonic/gin"
)

type contextKey string

const datasourceKey contextKey = "datasource_style"

// WithDatasource 向 context 中写入数据源标识
func WithDatasource(ctx context.Context, styleCode string) context.Context {
	return context.WithValue(ctx, datasourceKey, styleCode)
}

// GetDatasourceFromContext 从 context 中读取数据源标识
// 返回空字符串表示使用主数据源
func GetDatasourceFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(datasourceKey).(string); ok {
		return v
	}
	return ""
}

// ResolveDB 根据 context 返回对应的数据源连接
// 如果 context 中未设置数据源标识，返回主数据源
func ResolveDB(ctx context.Context) (*sql.DB, error) {
	if Manager == nil {
		return nil, ErrManagerNotInitialized
	}
	styleCode := GetDatasourceFromContext(ctx)
	if styleCode == "" {
		return Manager.GetPrimary()
	}
	return Manager.Get(styleCode)
}

// ErrManagerNotInitialized 数据源管理器未初始化错误
var ErrManagerNotInitialized = fmt.Errorf("数据源管理器未初始化")

// DatasourceMiddleware Gin 中间件：从请求头或查询参数中提取数据源标识
// 优先读取 X-Style-Code 请求头，其次读取 style_code 查询参数
// 业务模块通过 c.Request.Context() 传递到 repository 层
func DatasourceMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		styleCode := c.GetHeader("X-Style-Code")
		if styleCode == "" {
			styleCode = c.Query("style_code")
		}
		if styleCode != "" {
			ctx := WithDatasource(c.Request.Context(), styleCode)
			c.Request = c.Request.WithContext(ctx)
		}
		c.Next()
	}
}
