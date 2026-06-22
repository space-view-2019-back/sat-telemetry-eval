package auth

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"sat-telemetry-eval/backend/internal/platform/config"
)

// Handler 认证处理器
type Handler struct {
	service *Service
}

// NewHandler 创建认证处理器
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Login 账号密码登录
func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}

	// 获取IP和User-Agent
	ip := getClientIP(c)
	userAgent := c.GetHeader("User-Agent")

	// 调用服务层登录
	resp, err := h.service.Login(&req, ip, userAgent)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// 返回成功响应
	c.JSON(http.StatusOK, resp)
}

// DingTalkLogin 钉钉登录
func (h *Handler) DingTalkLogin(c *gin.Context) {
	var req DingTalkLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}

	// 获取IP和User-Agent
	ip := getClientIP(c)
	userAgent := c.GetHeader("User-Agent")

	// 调用服务层登录
	resp, err := h.service.DingTalkLogin(&req, ip, userAgent)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// 返回成功响应
	c.JSON(http.StatusOK, resp)
}

// Captcha 获取验证码
func (h *Handler) Captcha(c *gin.Context) {
	// 调用服务层生成验证码
	resp, err := h.service.GenerateCaptcha()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成验证码失败"})
		return
	}

	// 返回成功响应
	c.JSON(http.StatusOK, resp)
}

// Logout 退出登录（已移至认证路由组，JWT中间件已验证Token并设置上下文）
func (h *Handler) Logout(c *gin.Context) {
	// 从JWT中间件设置的上下文获取用户信息
	var userID int64
	if uid, exists := c.Get("user_id"); exists {
		if id, ok := uid.(int64); ok {
			userID = id
		}
	}

	var role string
	if r, exists := c.Get("role"); exists {
		if rStr, ok := r.(string); ok {
			role = rStr
		}
	}

	// 从请求头提取Token用于加入黑名单
	authHeader := c.GetHeader("Authorization")
	var tokenString string
	if authHeader != "" {
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) == 2 && parts[0] == "Bearer" {
			tokenString = parts[1]
		}
	}

	// 调用服务层将Token加入黑名单
	if tokenString != "" {
		if err := h.service.Logout(tokenString, userID); err != nil {
			// 记录错误但不影响退出响应
			fmt.Printf("注销Token失败: %v\n", err)
		}
	}

	// 如果是游客用户，释放Redis中的占用标记
	if role == "guest" && userID > 0 {
		h.service.ReleaseGuest(userID)
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "退出成功"})
}

// DingTalkLoginURL 获取钉钉登录URL
func (h *Handler) DingTalkLoginURL(c *gin.Context) {
	// 使用配置文件中配置的后端公开地址
	backendPublicURL := config.GetConfig().Backend.PublicURL
	var callbackURL string
	
	if backendPublicURL != "" {
		// 使用环境变量中配置的后端公开地址
		callbackURL = fmt.Sprintf("%s/api/auth/dingtalk/callback", backendPublicURL)
	} else {
		// 回退方案：尝试从前端传递的state参数推断后端地址
		state := c.Query("state")
		if state != "" {
			// 尝试从state URL中解析出后端地址（使用配置中的端口）
			if u, err := url.Parse(state); err == nil {
				// 使用配置中的后端端口
				cfg := config.GetConfig()
				// 修复：正确分割主机和端口
				hostParts := strings.Split(u.Host, ":")
				if len(hostParts) > 0 {
					u.Host = hostParts[0] + fmt.Sprintf(":%d", cfg.Server.Port)
					backendPublicURL = fmt.Sprintf("%s://%s", u.Scheme, u.Host)
					callbackURL = fmt.Sprintf("%s/api/auth/dingtalk/callback", backendPublicURL)
				}
			}
		}
		
		// 如果仍无法构造，则使用请求中的地址
		if callbackURL == "" {
			scheme := "http"
			if c.GetHeader("X-Forwarded-Proto") == "https" {
				scheme = "https"
			}
			host := c.GetHeader("X-Forwarded-Host")
			if host == "" {
				host = c.Request.Host
			}
			callbackURL = fmt.Sprintf("%s://%s/api/auth/dingtalk/callback", scheme, host)
		}
	}
	
	// 获取前端传递的state参数（前端希望登录后跳转的页面）
	frontendState := c.Query("state")
	
	// 获取钉钉登录URL，将前端state放入钉钉授权URL的state参数中
	loginURL := GetDingTalkLoginURL(callbackURL, frontendState)
	
	c.JSON(http.StatusOK, gin.H{
		"login_url": loginURL,
	})
}

// DingTalkCallback 钉钉回调处理
func (h *Handler) DingTalkCallback(c *gin.Context) {
	// 获取钉钉回调的code或authCode参数（钉钉可能返回其中任意一个）
	code := c.Query("code")
	if code == "" {
		code = c.Query("authCode")
	}
	state := c.Query("state")
	
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "未获取到授权码"})
		return
	}
	
	// 获取IP和User-Agent
	ip := getClientIP(c)
	userAgent := c.GetHeader("User-Agent")
	
	// 调用服务层处理钉钉登录
	req := &DingTalkLoginRequest{
		Code:  code,
		State: state,
	}
	
	resp, err := h.service.DingTalkLogin(req, ip, userAgent)
	if err != nil {
		// 登录失败，重定向到前端登录页，并带上错误信息
		errorMsg := url.QueryEscape(err.Error())
		frontendURL := getFrontendRedirectURL(state, "/login", "error", errorMsg)
		c.Redirect(http.StatusTemporaryRedirect, frontendURL)
		return
	}
	
	// 登录成功，重定向到前端页面（state中的URL），并带上token
	frontendURL := getFrontendRedirectURL(state, "/auth/dingtalk/callback", "token", resp.Token)
	c.Redirect(http.StatusTemporaryRedirect, frontendURL)
}

// getFrontendRedirectURL 获取前端重定向URL
// state: 钉钉回调的state参数（前端希望跳转的URL）
// defaultPath: 默认路径（当state无效时使用）
// paramKey: 要添加的查询参数名
// paramValue: 要添加的查询参数值
func getFrontendRedirectURL(state string, defaultPath string, paramKey string, paramValue string) string {
	// 尝试解析state为URL
	if state != "" && state != "STATE" {
		if u, err := url.Parse(state); err == nil && u.Scheme != "" && u.Host != "" {
			// state是有效的URL，添加或替换查询参数
			query := u.Query()
			query.Set(paramKey, paramValue)
			u.RawQuery = query.Encode()
			return u.String()
		}
	}
	
	// state无效，使用默认路径
	frontendBase := getFrontendURL()
	return fmt.Sprintf("%s%s?%s=%s", frontendBase, defaultPath, paramKey, paramValue)
}

// getFrontendURL 获取前端公开地址
func getFrontendURL() string {
	return config.GetConfig().Frontend.URL
}

// GetCurrentUser 获取当前登录用户信息
func (h *Handler) GetCurrentUser(c *gin.Context) {
	// 从JWT中间件设置的上下文获取用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未登录"})
		return
	}

	id, ok := userID.(int64)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "用户ID类型错误"})
		return
	}

	user, err := h.service.GetUserByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": user.ToResponse()})
}

// GuestLogin 游客登录
func (h *Handler) GuestLogin(c *gin.Context) {
	// 获取IP和User-Agent
	ip := getClientIP(c)
	userAgent := c.GetHeader("User-Agent")

	// 调用服务层游客登录
	resp, err := h.service.GuestLogin(ip, userAgent)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
		return
	}

	// 返回成功响应
	c.JSON(http.StatusOK, resp)
}

// getClientIP 获取客户端IP
func getClientIP(c *gin.Context) string {
	// 尝试从X-Forwarded-For获取
	forwarded := c.GetHeader("X-Forwarded-For")
	if forwarded != "" {
		// X-Forwarded-For可能包含多个IP，第一个是客户端IP
		ips := strings.Split(forwarded, ",")
		return strings.TrimSpace(ips[0])
	}

	// 尝试从X-Real-IP获取
	realIP := c.GetHeader("X-Real-IP")
	if realIP != "" {
		return realIP
	}

	// 使用RemoteAddr
	ip := c.RemoteIP()
	return ip
}
