package auth

import (
	"crypto/sha256"
	"database/sql"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"

	"sat-telemetry-eval/backend/internal/platform/jwt"

	"github.com/golang-module/base64Captcha"
	"github.com/golang-module/base64Captcha/driver"
	"github.com/golang-module/base64Captcha/store"
	"github.com/go-redis/redis/v8"
)

// 验证码全局实例：driver + 共享内存 store（不可每次请求新建 store，否则无法跨请求校验）
var captchaInstance = base64Captcha.NewCaptcha(
	driver.NewDriverDigit(driver.DriverDigit{
		Width:  120,
		Height: 40,
		Length: 4,
		Source: "0123456789",
	}),
	store.DefaultStoreMemory,
)

// Service 认证服务
type Service struct {
	db    *sql.DB
	redis *redis.Client
}

// NewService 创建认证服务
func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

// SetRedis 设置Redis客户端
func (s *Service) SetRedis(r *redis.Client) {
	s.redis = r
}

// SetDB 设置数据库连接（用于依赖注入）
func (s *Service) SetDB(db *sql.DB) {
	s.db = db
}

// Login 账号密码登录
func (s *Service) Login(req *LoginRequest, ip string, userAgent string) (*LoginResponse, error) {
	// 1. 验证验证码
	if !s.VerifyCaptcha(req.CaptchaID, req.CaptchaCode) {
		s.logLogin(0, ip, userAgent, "password", 0, "验证码错误")
		return nil, fmt.Errorf("验证码错误")
	}

	// 2. 查询用户
	var user User
	err := s.db.QueryRow(
		"SELECT id, username, password_hash, email, phone, real_name, avatar, ding_id, role, status, TO_TIMESTAMP(last_login_at), last_login_ip, TO_TIMESTAMP(created_at), TO_TIMESTAMP(updated_at) FROM users WHERE username = $1 AND deleted_at IS NULL",
		req.Username,
	).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.Email, &user.Phone, &user.RealName, &user.Avatar, &user.DingID, &user.Role, &user.Status, &user.LastLoginAt, &user.LastLoginIP, &user.CreatedAt, &user.UpdatedAt)

	if err == sql.ErrNoRows {
		s.logLogin(0, ip, userAgent, "password", 0, "用户不存在")
		return nil, fmt.Errorf("用户名或密码错误")
	}
	if err != nil {
		return nil, fmt.Errorf("查询用户失败: %v", err)
	}

	// 3. 检查用户状态
	if user.Status == 0 {
		s.logLogin(user.ID, ip, userAgent, "password", 0, "用户已被禁用")
		return nil, fmt.Errorf("用户已被禁用，请联系管理员")
	}

	// 4. 验证密码
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if err != nil {
		s.logLogin(user.ID, ip, userAgent, "password", 0, "密码错误")
		return nil, fmt.Errorf("用户名或密码错误")
	}

	// 5. 生成Token
	token := generateToken(user.ID, user.Username, user.Role)
	expiresIn := int64(86400) // 24小时

	// 6. 更新最后登录信息
	_, err = s.db.Exec(
		"UPDATE users SET last_login_at = EXTRACT(EPOCH FROM $1::timestamp), last_login_ip = $2, updated_at = EXTRACT(EPOCH FROM $3::timestamp) WHERE id = $4",
		time.Now(), ip, time.Now(), user.ID,
	)
	if err != nil {
		// 记录日志但不影响登录
		fmt.Printf("更新最后登录信息失败: %v\n", err)
	}

	// 7. 记录登录日志
	s.logLogin(user.ID, ip, userAgent, "password", 1, "")

	return &LoginResponse{
		Token:     token,
		User:      user.ToResponseWithRole(user.Role),
		ExpiresIn: expiresIn,
	}, nil
}

// DingTalkLogin 钉钉登录（新版 OAuth2.0 流程）
func (s *Service) DingTalkLogin(req *DingTalkLoginRequest, ip string, userAgent string) (*LoginResponse, error) {
	// 1. 使用authCode换取钉钉用户信息（新版OAuth2.0流程）
	dingTalkUser, err := GetDingTalkUserInfo(req.Code)
	if err != nil {
		s.logLogin(0, ip, userAgent, "dingtalk", 0, "获取钉钉用户信息失败: "+err.Error())
		return nil, fmt.Errorf("钉钉登录失败: %v", err)
	}

	// 2. 根据ding_id查询用户
	// 新版API返回 OpenID 和 UnionID，优先使用 UnionID 匹配（跨应用稳定）
	// 兼容：如果 UnionID 匹配不到，再用 OpenID 匹配
	var user User
	var matchField string

	fmt.Printf("[DingTalk] 开始匹配用户: unionId=%q, openId=%q\n", dingTalkUser.UnionID, dingTalkUser.OpenID)

	// 优先用 UnionID 匹配
	if dingTalkUser.UnionID != "" {
		fmt.Printf("[DingTalk] 尝试用 unionId=%q 查询 users.ding_id\n", dingTalkUser.UnionID)
		err = s.db.QueryRow(
			"SELECT id, username, password_hash, email, phone, real_name, avatar, ding_id, role, status, TO_TIMESTAMP(last_login_at), last_login_ip, TO_TIMESTAMP(created_at), TO_TIMESTAMP(updated_at) FROM users WHERE ding_id = $1 AND deleted_at IS NULL",
			dingTalkUser.UnionID,
		).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.Email, &user.Phone, &user.RealName, &user.Avatar, &user.DingID, &user.Role, &user.Status, &user.LastLoginAt, &user.LastLoginIP, &user.CreatedAt, &user.UpdatedAt)
		if err == sql.ErrNoRows {
			fmt.Printf("[DingTalk] unionId=%q 未匹配到用户\n", dingTalkUser.UnionID)
		} else if err != nil {
			fmt.Printf("[DingTalk] unionId=%q 查询出错: %v\n", dingTalkUser.UnionID, err)
		} else {
			fmt.Printf("[DingTalk] unionId=%q 匹配成功: userId=%d, username=%s\n", dingTalkUser.UnionID, user.ID, user.Username)
			matchField = "unionId"
		}
	}

	// UnionID 未匹配到，尝试 OpenID
	if (err == sql.ErrNoRows || dingTalkUser.UnionID == "") && dingTalkUser.OpenID != "" {
		fmt.Printf("[DingTalk] 尝试用 openId=%q 查询 users.ding_id\n", dingTalkUser.OpenID)
		err = s.db.QueryRow(
			"SELECT id, username, password_hash, email, phone, real_name, avatar, ding_id, role, status, TO_TIMESTAMP(last_login_at), last_login_ip, TO_TIMESTAMP(created_at), TO_TIMESTAMP(updated_at) FROM users WHERE ding_id = $1 AND deleted_at IS NULL",
			dingTalkUser.OpenID,
		).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.Email, &user.Phone, &user.RealName, &user.Avatar, &user.DingID, &user.Role, &user.Status, &user.LastLoginAt, &user.LastLoginIP, &user.CreatedAt, &user.UpdatedAt)
		if err == sql.ErrNoRows {
			fmt.Printf("[DingTalk] openId=%q 未匹配到用户\n", dingTalkUser.OpenID)
		} else if err != nil {
			fmt.Printf("[DingTalk] openId=%q 查询出错: %v\n", dingTalkUser.OpenID, err)
		} else {
			fmt.Printf("[DingTalk] openId=%q 匹配成功: userId=%d, username=%s\n", dingTalkUser.OpenID, user.ID, user.Username)
			matchField = "openId"
		}
	}

	if err == sql.ErrNoRows {
		fmt.Printf("[DingTalk] 用户匹配失败: unionId=%q, openId=%q 均未在数据库中找到\n", dingTalkUser.UnionID, dingTalkUser.OpenID)
		// 用户不存在，返回错误
		s.logLogin(0, ip, userAgent, "dingtalk", 0, fmt.Sprintf("用户不存在或未绑定钉钉账号 (unionId=%s, openId=%s)", dingTalkUser.UnionID, dingTalkUser.OpenID))
		return nil, fmt.Errorf("用户不存在或未绑定钉钉账号，请联系管理员")
	} else if err != nil {
		return nil, fmt.Errorf("查询用户失败: %v", err)
	}

	fmt.Printf("[DingTalk] 用户匹配完成: matchField=%s, userId=%d, username=%s, ding_id=%s\n", matchField, user.ID, user.Username, user.DingID.String)

	// 如果用户存在但 ding_id 为空，自动绑定钉钉账号
	if user.DingID.String == "" {
		bindID := dingTalkUser.UnionID
		if bindID == "" {
			bindID = dingTalkUser.OpenID
		}
		_, updateErr := s.db.Exec("UPDATE users SET ding_id = $1, updated_at = EXTRACT(EPOCH FROM $2::timestamp) WHERE id = $3", bindID, time.Now(), user.ID)
		if updateErr != nil {
			// 记录日志但不影响登录
			fmt.Printf("自动绑定钉钉账号失败: %v\n", updateErr)
		} else {
			fmt.Printf("自动绑定钉钉账号成功: userId=%d, dingId=%s\n", user.ID, bindID)
		}
	}

	// 3. 检查用户状态
	if user.Status == 0 {
		s.logLogin(user.ID, ip, userAgent, "dingtalk", 0, "用户已被禁用")
		return nil, fmt.Errorf("用户已被禁用，请联系管理员")
	}

	// 4. 生成Token
	token := generateToken(user.ID, user.Username, user.Role)
	expiresIn := int64(86400)

	// 5. 更新最后登录信息
	_, err = s.db.Exec(
		"UPDATE users SET last_login_at = EXTRACT(EPOCH FROM $1::timestamp), last_login_ip = $2, updated_at = EXTRACT(EPOCH FROM $3::timestamp) WHERE id = $4",
		time.Now(), ip, time.Now(), user.ID,
	)
	if err != nil {
		fmt.Printf("更新最后登录信息失败: %v\n", err)
	}

	// 6. 记录登录日志
	s.logLogin(user.ID, ip, userAgent, "dingtalk", 1, "")

	return &LoginResponse{
		Token:     token,
		User:      user.ToResponseWithRole(user.Role),
		ExpiresIn: expiresIn,
	}, nil
}

// Logout 退出登录，将Token加入Redis黑名单
func (s *Service) Logout(tokenString string, userID int64) error {
	if s.redis == nil {
		// Redis不可用时仅返回成功（降级处理）
		return nil
	}

	// 解析Token获取过期时间
	claims, err := jwt.ValidateToken(tokenString)
	if err != nil {
		// Token已无效，无需黑名单
		return nil
	}

	// 计算Token的SHA256哈希作为黑名单Key
	tokenHash := fmt.Sprintf("%x", sha256.Sum256([]byte(tokenString)))
	blacklistKey := fmt.Sprintf("blacklist:token:%s", tokenHash)

	// 计算剩余过期时间作为TTL
	ttl := time.Until(claims.ExpiresAt.Time)
	if ttl <= 0 {
		return nil
	}

	// 将Token加入黑名单
	ctx := s.redis.Context()
	return s.redis.Set(ctx, blacklistKey, "1", ttl).Err()
}

// GuestLogin 游客登录（从1W游客用户池中分配一个未占用的用户）
func (s *Service) GuestLogin(ip string, userAgent string) (*LoginResponse, error) {
	if s.redis == nil {
		return nil, fmt.Errorf("Redis不可用，无法分配游客用户")
	}

	ctx := s.redis.Context()

	// 遍历游客用户池，查找未占用的用户
	var user User
	var found bool

	for i := 1; i <= 10000; i++ {
		username := fmt.Sprintf("guest_%d", i)

		// 查询用户是否存在
		err := s.db.QueryRow(
			"SELECT id, username, password_hash, email, phone, real_name, avatar, ding_id, role, status, TO_TIMESTAMP(last_login_at), last_login_ip, TO_TIMESTAMP(created_at), TO_TIMESTAMP(updated_at) FROM users WHERE username = $1 AND deleted_at IS NULL",
			username,
		).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.Email, &user.Phone, &user.RealName, &user.Avatar, &user.DingID, &user.Role, &user.Status, &user.LastLoginAt, &user.LastLoginIP, &user.CreatedAt, &user.UpdatedAt)

		if err != nil {
			continue
		}

		// 检查用户状态
		if user.Status == 0 {
			continue
		}

		// 检查Redis中是否被占用
		occupiedKey := fmt.Sprintf("guest:occupied:%d", user.ID)
		exists, _ := s.redis.Exists(ctx, occupiedKey).Result()
		if exists > 0 {
			continue
		}

		// 找到可用的游客用户
		found = true
		break
	}

	if !found {
		return nil, fmt.Errorf("游客用户已满，请稍后再试")
	}

	// 生成Token（游客角色，有效期4小时）
	token := s.generateGuestToken(user.ID, user.Username)
	expiresIn := int64(14400) // 4小时

	// 在Redis中标记该游客用户已占用（4小时过期）
	occupiedKey := fmt.Sprintf("guest:occupied:%d", user.ID)
	s.redis.Set(ctx, occupiedKey, "1", 4*time.Hour)

	// 更新最后登录信息
	_, err := s.db.Exec(
		"UPDATE users SET last_login_at = EXTRACT(EPOCH FROM $1::timestamp), last_login_ip = $2, updated_at = EXTRACT(EPOCH FROM $3::timestamp) WHERE id = $4",
		time.Now(), ip, time.Now(), user.ID,
	)
	if err != nil {
		fmt.Printf("更新游客登录信息失败: %v\n", err)
	}

	// 记录登录日志
	s.logLogin(user.ID, ip, userAgent, "guest", 1, "")

	return &LoginResponse{
		Token:     token,
		User:      user.ToResponseWithRole("guest"),
		ExpiresIn: expiresIn,
	}, nil
}

// generateGuestToken 生成游客JWT Token（4小时有效期）
func (s *Service) generateGuestToken(userID int64, username string) string {
	token, err := jwt.GenerateTokenWithExpiration(userID, username, "guest", 4*time.Hour)
	if err != nil {
		fmt.Printf("生成游客Token失败: %v\n", err)
		return ""
	}
	return token
}

// ReleaseGuest 释放游客用户占用（退出登录时调用）
func (s *Service) ReleaseGuest(userID int64) {
	if s.redis == nil {
		return
	}
	ctx := s.redis.Context()
	occupiedKey := fmt.Sprintf("guest:occupied:%d", userID)
	s.redis.Del(ctx, occupiedKey)
}

// getUserRole 获取用户角色（从用户结构体中获取）
func (s *Service) getUserRole(userID int64) string {
	// 从数据库查询用户角色
	var role string
	err := s.db.QueryRow("SELECT role FROM users WHERE id = $1 AND deleted_at IS NULL", userID).Scan(&role)
	if err != nil {
		return "user" // 默认返回user角色
	}
	return role
}

// InvalidateUserSessions 禁用用户时，使其所有会话失效
func (s *Service) InvalidateUserSessions(userID int64) error {
	if s.redis == nil {
		return nil
	}

	ctx := s.redis.Context()
	key := fmt.Sprintf("user:session:disabled:%d", userID)
	// 设置7天过期（足够覆盖JWT有效期）
	return s.redis.Set(ctx, key, "1", 7*24*time.Hour).Err()
}

// RestoreUserSessions 启用用户时，恢复会话有效性
func (s *Service) RestoreUserSessions(userID int64) error {
	if s.redis == nil {
		return nil
	}

	ctx := s.redis.Context()
	key := fmt.Sprintf("user:session:disabled:%d", userID)
	return s.redis.Del(ctx, key).Err()
}

// GenerateCaptcha 生成验证码
func (s *Service) GenerateCaptcha() (*CaptchaResponse, error) {
	captchaId, captchaSrc, _, err := captchaInstance.Generate()
	if err != nil {
		return nil, fmt.Errorf("生成验证码失败: %v", err)
	}

	return &CaptchaResponse{
		CaptchaID:    captchaId,
		CaptchaImage: captchaSrc,
	}, nil
}

// VerifyCaptcha 校验验证码（校验成功后清除，一次性使用）
func (s *Service) VerifyCaptcha(captchaID, captchaCode string) bool {
	if captchaID == "" || captchaCode == "" {
		return false
	}
	return captchaInstance.Verify(captchaID, captchaCode, true)
}

// peekCaptchaAnswer 仅供测试读取 store 中的答案（不清除）
func peekCaptchaAnswer(captchaID string) string {
	return captchaInstance.Store.Get(captchaID, false)
}

// logLogin 记录登录日志
func (s *Service) logLogin(userID int64, ip string, userAgent string, loginType string, status int, failReason string) {
	var userIDNull sql.NullInt64
	if userID > 0 {
		userIDNull = sql.NullInt64{Int64: userID, Valid: true}
	}

	_, err := s.db.Exec(
		"INSERT INTO login_logs (user_id, ip, user_agent, login_type, status, fail_reason, login_at) VALUES ($1, $2, $3, $4, $5, $6, $7)",
		userIDNull, ip, userAgent, loginType, status, failReason, time.Now(),
	)
	if err != nil {
		fmt.Printf("记录登录日志失败: %v\n", err)
	}
}

// generateToken 生成JWT Token
func generateToken(userID int64, username string, role string) string {
	token, err := jwt.GenerateToken(userID, username, role)
	if err != nil {
		fmt.Printf("生成Token失败: %v\n", err)
		return ""
	}

	return token
}

// HashPassword 加密密码
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

// GetUserByID 根据ID获取用户
func (s *Service) GetUserByID(id int64) (*User, error) {
	var user User
	err := s.db.QueryRow(
		"SELECT id, username, password_hash, email, phone, real_name, avatar, ding_id, role, status, TO_TIMESTAMP(last_login_at), last_login_ip, TO_TIMESTAMP(created_at), TO_TIMESTAMP(updated_at) FROM users WHERE id = $1 AND deleted_at IS NULL",
		id,
	).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.Email, &user.Phone, &user.RealName, &user.Avatar, &user.DingID, &user.Role, &user.Status, &user.LastLoginAt, &user.LastLoginIP, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		return nil, err
	}
	return &user, nil
}
