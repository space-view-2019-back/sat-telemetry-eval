package satellite

import (
	"net/http"

	"sat-telemetry-eval/backend/internal/shared"

	"github.com/gin-gonic/gin"
)

// Handler 卫星HTTP处理器
type Handler struct {
	service *Service
}

// NewHandler 创建卫星处理器
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// GetAuthedSatellites 获取授权卫星树形结构
// GET /api/satellite/authed-satellites
func (h *Handler) GetAuthedSatellites(c *gin.Context) {
	data, err := h.service.GetAuthedSatellites()
	if err != nil {
		c.JSON(http.StatusInternalServerError, shared.Error(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, shared.Success(data))
}
