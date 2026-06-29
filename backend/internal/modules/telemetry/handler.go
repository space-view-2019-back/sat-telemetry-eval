package telemetry

import (
	"net/http"

	"sat-telemetry-eval/backend/internal/shared"

	"github.com/gin-gonic/gin"
)

// Handler 遥测HTTP处理器
type Handler struct {
	service *Service
}

// NewHandler 创建遥测处理器
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// GetParamGroups 获取参数包分组
// POST /api/telemetry/param-groups
func (h *Handler) GetParamGroups(c *gin.Context) {
	var req ParamGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, shared.Error(400, err.Error()))
		return
	}

	data, err := h.service.GetParamGroups(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, shared.Error(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, shared.Success(data))
}
