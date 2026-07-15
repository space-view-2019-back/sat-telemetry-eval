package ruleengine

import (
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册规则引擎路由
func RegisterRoutes(r *gin.RouterGroup, handler *Handler, adminMiddleware gin.HandlerFunc) {
	reGroup := r.Group("/rule-engine")
	{
		// ==================== 管理接口（需要admin或特定角色） ====================
		admin := reGroup.Group("")
		admin.Use(adminMiddleware)
		{
			// 获取全部24个算法定义
			admin.GET("/definitions", handler.GetDefinitions)

			// 规则集管理
			admin.GET("/rule-sets", handler.ListRuleSets)
			admin.GET("/rule-sets/:code", handler.GetRuleSetDetail)
			admin.PUT("/rule-sets/:code/draft", handler.SaveDraft)
			admin.POST("/rule-sets/:code/validate", handler.ValidateRule)
			admin.POST("/rule-sets/:code/publish", handler.PublishRule)
			admin.POST("/rule-sets/:code/rollback", handler.RollbackRule)
			admin.DELETE("/rule-sets/:code", handler.DeleteRuleSet)
			admin.POST("/rule-sets/:code/toggle-status", handler.ToggleRuleSetStatus)
			admin.POST("/rule-sets/:code/apply-version", handler.ApplyVersion)
			admin.DELETE("/rule-sets/:code/versions/:version", handler.DeleteRuleVersion)
			admin.GET("/rule-sets/:code/versions", handler.ListRuleVersions)
		}

		// ==================== 条件组合管理 ====================
		admin.GET("/condition-groups", handler.ListConditionGroups)
		admin.GET("/condition-groups/:code", handler.GetConditionGroup)
		admin.PUT("/condition-groups/:code", handler.SaveConditionGroup)
		admin.DELETE("/condition-groups/:code", handler.DeleteConditionGroup)
		admin.POST("/condition-groups/:code/toggle-status", handler.ToggleConditionGroupStatus)

		// ==================== 执行接口（所有已登录用户） ====================
		reGroup.POST("/rule-sets/:code/test", handler.TestRule)
		reGroup.POST("/evaluate", handler.Evaluate)
		reGroup.POST("/evaluate/batch", handler.EvaluateBatch)
		reGroup.POST("/evaluate/condition-group", handler.EvaluateConditionGroup)
	}
}
