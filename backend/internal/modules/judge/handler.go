package judge

import (
	"net/http"
	"strconv"

	"sat-telemetry-eval/backend/internal/shared"

	"github.com/gin-gonic/gin"
)

// Handler 判读 HTTP 处理器
type Handler struct {
	service *Service
}

// NewHandler 创建判读处理器
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// GetStyles 获取可用型号列表
// GET /api/judge/styles
func (h *Handler) GetStyles(c *gin.Context) {
	data, err := h.service.GetStyles()
	if err != nil {
		c.JSON(http.StatusInternalServerError, shared.Error(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, shared.Success(data))
}

// GetDataVersions 获取数据版本列表
// GET /api/judge/data-versions?styleCode=xxx
func (h *Handler) GetDataVersions(c *gin.Context) {
	styleCode := c.Query("styleCode")
	if styleCode == "" {
		c.JSON(http.StatusBadRequest, shared.Error(400, "styleCode 不能为空"))
		return
	}

	data, err := h.service.GetDataVersions(styleCode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, shared.Error(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, shared.Success(data))
}

// GetCommandJudgeList 获取指令关联判读参数列表
// GET /api/judge/command-params
func (h *Handler) GetCommandJudgeList(c *gin.Context) {
	var req CommandJudgeListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, shared.Error(400, err.Error()))
		return
	}

	data, err := h.service.GetCommandJudgeList(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, shared.Error(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, shared.Success(data))
}

// GetCommandJudgeDetail 获取指令关联判读详情
// GET /api/judge/command-params/:cmdGUID
func (h *Handler) GetCommandJudgeDetail(c *gin.Context) {
	styleCode := c.Query("styleCode")
	if styleCode == "" {
		c.JSON(http.StatusBadRequest, shared.Error(400, "styleCode 不能为空"))
		return
	}

	cmdGUIDStr := c.Param("cmdGUID")
	cmdGUID, err := strconv.ParseInt(cmdGUIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, shared.Error(400, "cmdGUID 格式错误"))
		return
	}

	data, err := h.service.GetCommandJudgeDetail(styleCode, cmdGUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, shared.Error(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, shared.Success(data))
}

// GetMonitorJudgeList 获取常监视判读规则列表
// GET /api/judge/monitor-rules
func (h *Handler) GetMonitorJudgeList(c *gin.Context) {
	var req MonitorJudgeListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, shared.Error(400, err.Error()))
		return
	}

	data, err := h.service.GetMonitorJudgeList(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, shared.Error(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, shared.Success(data))
}

// GetParamRules 获取参数视角判读规则列表
// GET /api/judge/param-rules?styleCode=xxx&parentGUID=xxx&page=1&pageSize=20&keyword=xxx
func (h *Handler) GetParamRules(c *gin.Context) {
	var req ParamRuleListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, shared.Error(400, err.Error()))
		return
	}

	data, err := h.service.GetParamRuleList(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, shared.Error(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, shared.Success(data))
}

// GetParams 获取卫星下遥测参数目录（按 PARA_CODE 去重）
// GET /api/judge/params?styleCode=xxx&parentGUID=xxx&page=1&pageSize=20&keyword=版本
func (h *Handler) GetParams(c *gin.Context) {
	var req ParamListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, shared.Error(400, err.Error()))
		return
	}
	data, err := h.service.GetParamList(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, shared.Error(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, shared.Success(data))
}

// GetAlgorithms 获取算法列表
// GET /api/judge/algorithms
func (h *Handler) GetAlgorithms(c *gin.Context) {
	data, err := h.service.GetAlgorithms()
	if err != nil {
		c.JSON(http.StatusInternalServerError, shared.Error(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, shared.Success(data))
}

// GetParaClasses 获取参数包分组（系统分类 → 参数包）
// GET /api/judge/para-classes?styleCode=xxx
func (h *Handler) GetParaClasses(c *gin.Context) {
	styleCode := c.Query("styleCode")
	if styleCode == "" {
		c.JSON(http.StatusBadRequest, shared.Error(400, "styleCode 不能为空"))
		return
	}

	data, err := h.service.GetParaClasses(styleCode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, shared.Error(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, shared.Success(data))
}

// GetCmdClasses 获取指令分类分组（系统分类 → 指令分类）
// GET /api/judge/cmd-classes?styleCode=xxx
func (h *Handler) GetCmdClasses(c *gin.Context) {
	styleCode := c.Query("styleCode")
	if styleCode == "" {
		c.JSON(http.StatusBadRequest, shared.Error(400, "styleCode 不能为空"))
		return
	}

	data, err := h.service.GetCmdClasses(styleCode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, shared.Error(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, shared.Success(data))
}

// GetVersionChildren 获取版本树子节点
// GET /api/judge/version-children?parentGUID=xxx&parentType=style|bath
func (h *Handler) GetVersionChildren(c *gin.Context) {
	parentGUIDStr := c.Query("parentGUID")
	parentType := c.Query("parentType")

	if parentGUIDStr == "" || parentType == "" {
		c.JSON(http.StatusBadRequest, shared.Error(400, "parentGUID 和 parentType 不能为空"))
		return
	}

	parentGUID, err := strconv.ParseInt(parentGUIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, shared.Error(400, "parentGUID 格式错误"))
		return
	}

	if parentType != "style" && parentType != "bath" {
		c.JSON(http.StatusBadRequest, shared.Error(400, "parentType 必须为 style 或 bath"))
		return
	}

	data, err := h.service.GetVersionChildren(parentGUID, parentType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, shared.Error(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, shared.Success(data))
}
