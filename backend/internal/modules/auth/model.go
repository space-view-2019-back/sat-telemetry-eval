package auth

import (
	"database/sql"
	"time"
)

// User 用户模型
type User struct {
	ID           int64          `json:"id"`
	Username     string         `json:"username"`
	PasswordHash string         `json:"-"` // 不返回密码哈希
	Email        sql.NullString `json:"email"`
	Phone        sql.NullString `json:"phone"`
	RealName     sql.NullString `json:"real_name"`
	Avatar       sql.NullString `json:"avatar"`
	DingID       sql.NullString `json:"ding_id"` // 钉钉用户ID
	Role         string         `json:"role"`    // 用户角色: admin, user, guest
	Status       int            `json:"status"`  // 1:正常 0:禁用
	LastLoginAt  sql.NullTime   `json:"last_login_at"`
	LastLoginIP  sql.NullString `json:"last_login_ip"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    sql.NullTime   `json:"-"`
}

// LoginLog 登录日志模型
type LoginLog struct {
	ID         int64      `json:"id"`
	UserID     sql.NullInt64 `json:"user_id"`
	IP         string      `json:"ip"`
	UserAgent  string      `json:"user_agent"`
	LoginType  string      `json:"login_type"` // password, dingtalk
	Status     int         `json:"status"`     // 1:成功 0:失败
	FailReason string      `json:"fail_reason"`
	LoginAt    time.Time   `json:"login_at"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username    string `json:"username" binding:"required"`
	Password    string `json:"password" binding:"required"`
	CaptchaID   string `json:"captcha_id" binding:"required"`
	CaptchaCode string `json:"captcha_code" binding:"required"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	Token     string       `json:"token"`
	User      UserResponse `json:"user"`
	ExpiresIn int64        `json:"expires_in"`
}

// UserResponse 用户响应（用于API返回，将 sql.NullString 转为普通 string）
type UserResponse struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email,omitempty"`
	Phone    string `json:"phone,omitempty"`
	RealName string `json:"real_name,omitempty"`
	Avatar   string `json:"avatar,omitempty"`
	Status   int    `json:"status"`
	Role     string `json:"role"`
}

// ToResponse 将 User 转换为 UserResponse（解决 sql.NullString JSON 序列化问题）
// 使用用户结构体中存储的角色
func (u *User) ToResponse() UserResponse {
	return u.ToResponseWithRole(u.Role)
}

// ToResponseWithRole 将 User 转换为 UserResponse 并指定角色
func (u *User) ToResponseWithRole(role string) UserResponse {
	return UserResponse{
		ID:       u.ID,
		Username: u.Username,
		Email:    u.Email.String,
		Phone:    u.Phone.String,
		RealName: u.RealName.String,
		Avatar:   u.Avatar.String,
		Status:   u.Status,
		Role:     role,
	}
}

// DingTalkLoginRequest 钉钉登录请求
type DingTalkLoginRequest struct {
	Code string `json:"code" binding:"required"`
	State string `json:"state"`
}

// CaptchaResponse 验证码响应
type CaptchaResponse struct {
	CaptchaID string `json:"captcha_id"`
	CaptchaImage string `json:"captcha_image"` // base64编码的图片
}
