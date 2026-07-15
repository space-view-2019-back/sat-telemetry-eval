package ruleengine

import (
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Handler 规则引擎HTTP处理器
type Handler struct {
	service *Service
}

// NewHandler 创建规则引擎处理器
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// GetDefinitions 获取全部算法定义
func (h *Handler) GetDefinitions(c *gin.Context) {
	defs := h.service.GetDefinitions()
	c.JSON(http.StatusOK, gin.H{"data": defs})
}

// ListRuleSets 获取规则集列表
func (h *Handler) ListRuleSets(c *gin.Context) {
	var req RuleSetListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}

	resp, err := h.service.ListRuleSets(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// GetRuleSetDetail 获取规则集详情
func (h *Handler) GetRuleSetDetail(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "规则集代码不能为空"})
		return
	}

	resp, err := h.service.GetRuleSetDetail(c.Request.Context(), code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// SaveDraft 保存草稿
func (h *Handler) SaveDraft(c *gin.Context) {
	code := c.Param("code")
	var req SaveDraftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}

	log.Printf("[SaveDraft] code=%s, rule_type=%s, target_object=%s, name=%s", code, req.RuleType, req.TargetObject, req.Name)

	userID := getUserID(c)
	if err := h.service.SaveDraft(c.Request.Context(), code, &req, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "草稿保存成功"})
}

// ValidateRule 校验规则
func (h *Handler) ValidateRule(c *gin.Context) {
	code := c.Param("code")
	var req SaveDraftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}

	resp, err := h.service.ValidateRule(c.Request.Context(), code, req.Definition)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// TestRule 测试规则
func (h *Handler) TestRule(c *gin.Context) {
	code := c.Param("code")
	var req TestRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}

	resp, err := h.service.TestRule(c.Request.Context(), code, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// PublishRule 发布规则
func (h *Handler) PublishRule(c *gin.Context) {
	code := c.Param("code")
	var req PublishRuleRequest
	c.ShouldBindJSON(&req) // version 可选

	if err := h.service.PublishRule(c.Request.Context(), code, req.Version); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "规则发布成功"})
}

// RollbackRule 回滚规则
func (h *Handler) RollbackRule(c *gin.Context) {
	code := c.Param("code")
	var req RollbackRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}

	if err := h.service.RollbackRule(c.Request.Context(), code, req.TargetVersion); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "规则回滚成功"})
}

// ListRuleVersions 获取版本历史
func (h *Handler) ListRuleVersions(c *gin.Context) {
	code := c.Param("code")
	var req RuleVersionListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}

	resp, err := h.service.ListRuleVersions(c.Request.Context(), code, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// DeleteRuleSet 删除规则集
func (h *Handler) DeleteRuleSet(c *gin.Context) {
	code := c.Param("code")
	if err := h.service.DeleteRuleSet(c.Request.Context(), code); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "规则删除成功"})
}

// ToggleRuleSetStatus 切换规则集启用/禁用状态
func (h *Handler) ToggleRuleSetStatus(c *gin.Context) {
	code := c.Param("code")
	if err := h.service.ToggleRuleSetStatus(c.Request.Context(), code); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "状态切换成功"})
}

// ApplyVersion 应用指定版本
func (h *Handler) ApplyVersion(c *gin.Context) {
	code := c.Param("code")
	var req struct {
		Version int64 `json:"version" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}
	if err := h.service.ApplyVersion(c.Request.Context(), code, req.Version); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "版本应用成功"})
}

// DeleteRuleVersion 删除规则版本（仅草稿状态）
func (h *Handler) DeleteRuleVersion(c *gin.Context) {
	code := c.Param("code")
	versionStr := c.Param("version")
	version, err := strconv.ParseInt(versionStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的版本号"})
		return
	}
	if err := h.service.DeleteRuleVersion(c.Request.Context(), code, version); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "版本删除成功"})
}

// Evaluate 执行单个规则
func (h *Handler) Evaluate(c *gin.Context) {
	var req EvaluateRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}

	resp, err := h.service.Evaluate(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// EvaluateBatch 批量执行规则
func (h *Handler) EvaluateBatch(c *gin.Context) {
	var req EvaluateBatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}

	resp, err := h.service.EvaluateBatch(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// getUserID 从上下文获取用户ID
func getUserID(c *gin.Context) string {
	if uid, exists := c.Get("user_id"); exists {
		switch v := uid.(type) {
		case int64:
			return fmt.Sprintf("%d", v)
		case string:
			return v
		}
	}
	return "system"
}

// getPagination 获取分页参数
func getPagination(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return page, pageSize
}

// ==================== 条件组合 Handler ====================

// ListConditionGroups 获取条件组合列表
func (h *Handler) ListConditionGroups(c *gin.Context) {
	var req ConditionGroupListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}

	resp, err := h.service.ListConditionGroups(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// GetConditionGroup 获取条件组合详情
func (h *Handler) GetConditionGroup(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "条件组合代码不能为空"})
		return
	}

	resp, err := h.service.GetConditionGroup(c.Request.Context(), code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// SaveConditionGroup 保存条件组合
func (h *Handler) SaveConditionGroup(c *gin.Context) {
	code := c.Param("code")
	var req SaveConditionGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}

	if err := h.service.SaveConditionGroup(c.Request.Context(), code, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "条件组合保存成功"})
}

// DeleteConditionGroup 删除条件组合
func (h *Handler) DeleteConditionGroup(c *gin.Context) {
	code := c.Param("code")
	if err := h.service.DeleteConditionGroup(c.Request.Context(), code); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "条件组合删除成功"})
}

// ToggleConditionGroupStatus 切换条件组合启用/禁用
func (h *Handler) ToggleConditionGroupStatus(c *gin.Context) {
	code := c.Param("code")
	if err := h.service.ToggleConditionGroupStatus(c.Request.Context(), code); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "状态切换成功"})
}

// EvaluateConditionGroup 评估条件组合
func (h *Handler) EvaluateConditionGroup(c *gin.Context) {
	var req EvaluateConditionGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}

	resp, err := h.service.EvaluateConditionGroup(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}
