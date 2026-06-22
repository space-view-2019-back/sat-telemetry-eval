package casbin

import (
	"net/http"

	"github.com/casbin/casbin/v2"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"github.com/gin-gonic/gin"

	"gorm.io/gorm"
)

var enforcer *casbin.Enforcer

// InitCasbin 初始化Casbin
func InitCasbin(db *gorm.DB) error {
	// 使用GORM适配器
	adapter, err := gormadapter.NewAdapterByDB(db)
	if err != nil {
		return err
	}

	// 加载模型配置
	modelPath := "internal/platform/casbin/model.conf"
	enforcer, err = casbin.NewEnforcer(modelPath, adapter)
	if err != nil {
		return err
	}

	// 加载策略
	err = enforcer.LoadPolicy()
	if err != nil {
		return err
	}

	return nil
}

// CasbinAuthMiddleware Casbin授权中间件
func CasbinAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从上下文获取用户信息（由JWT中间件设置）
		_, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "用户未认证"})
			c.Abort()
			return
		}

		// 获取用户角色（可以从数据库查询，这里简化使用上下文中的role）
		role, _ := c.Get("role")
		if role == "" {
			role = "user" // 默认角色
		}

		// 获取请求路径和方法
		obj := c.Request.URL.Path
		act := c.Request.Method

		// 检查权限
		ok, err := enforcer.Enforce(role, obj, act)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "权限检查失败"})
			c.Abort()
			return
		}

		if !ok {
			c.JSON(http.StatusForbidden, gin.H{"error": "权限不足"})
			c.Abort()
			return
		}

		c.Next()
	}
}

// CheckPermission 检查用户是否有权限
func CheckPermission(role string, obj string, act string) (bool, error) {
	return enforcer.Enforce(role, obj, act)
}

// AddPolicy 添加权限策略
func AddPolicy(role string, obj string, act string) (bool, error) {
	return enforcer.AddPolicy(role, obj, act, "allow")
}

// RemovePolicy 移除权限策略
func RemovePolicy(role string, obj string, act string) (bool, error) {
	return enforcer.RemovePolicy(role, obj, act, "allow")
}

// AddGroupingPolicy 添加角色继承关系
func AddGroupingPolicy(user string, role string) (bool, error) {
	return enforcer.AddGroupingPolicy(user, role)
}
