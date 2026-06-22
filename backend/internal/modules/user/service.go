package user

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// Service 用户业务逻辑层接口
type Service interface {
	CreateUser(ctx *gin.Context, req *CreateUserRequest) (*UserResponse, error)
	GetUserByID(ctx *gin.Context, id int64) (*UserResponse, error)
	UpdateUser(ctx *gin.Context, id int64, req *UpdateUserRequest) (*UserResponse, error)
	ToggleUserStatus(ctx *gin.Context, id int64, status int) (*UserResponse, error)
	DeleteUser(ctx *gin.Context, id int64) error
	ListUsers(ctx *gin.Context, req *UserListRequest) (*UserListResponse, error)
	ResetPassword(ctx *gin.Context, id int64, req *ResetPasswordRequest) error
	GetUserByUsername(ctx *gin.Context, username string) (*User, error)
}

type service struct {
	repo       Repository
	authSvc    AuthService
}

// AuthService 认证服务接口（避免循环依赖）
type AuthService interface {
	InvalidateUserSessions(userID int64) error
	RestoreUserSessions(userID int64) error
}

// NewService 创建用户业务逻辑层
func NewService(repo Repository, authSvc AuthService) Service {
	return &service{repo: repo, authSvc: authSvc}
}

// CreateUser 创建用户
func (s *service) CreateUser(ctx *gin.Context, req *CreateUserRequest) (*UserResponse, error) {
	// 检查用户名是否已存在
	_, err := s.repo.GetByUsername(ctx, req.Username)
	if err == nil {
		return nil, fmt.Errorf("用户名已存在")
	}

	// 加密密码
	passwordHash, err := hashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("加密密码失败: %w", err)
	}

	// 创建用户
	user := &User{
		Username:     req.Username,
		PasswordHash: passwordHash,
		Email:        req.Email,
		Phone:        req.Phone,
		RealName:     req.RealName,
		Avatar:       req.Avatar,
		Role:         "user", // 默认用户角色
		Status:       1,      // 默认正常状态
	}

	id, err := s.repo.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	user.ID = id
	return toUserResponse(user), nil
}

// GetUserByID 根据ID获取用户
func (s *service) GetUserByID(ctx *gin.Context, id int64) (*UserResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return toUserResponse(user), nil
}

// GetUserByUsername 根据用户名获取用户
func (s *service) GetUserByUsername(ctx *gin.Context, username string) (*User, error) {
	return s.repo.GetByUsername(ctx, username)
}

// UpdateUser 更新用户
func (s *service) UpdateUser(ctx *gin.Context, id int64, req *UpdateUserRequest) (*UserResponse, error) {
	// 获取用户
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// 更新用户信息（状态变更请使用 ToggleUserStatus）
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.Phone != "" {
		user.Phone = req.Phone
	}
	if req.RealName != "" {
		user.RealName = req.RealName
	}
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}

	// 保存更新
	err = s.repo.Update(ctx, user)
	if err != nil {
		return nil, err
	}

	return toUserResponse(user), nil
}

// ToggleUserStatus 切换用户状态（启用/禁用），禁用时注销该用户所有会话
func (s *service) ToggleUserStatus(ctx *gin.Context, id int64, status int) (*UserResponse, error) {
	// 获取用户
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// 状态未变化则直接返回
	if user.Status == status {
		return toUserResponse(user), nil
	}

	// 更新状态
	user.Status = status
	err = s.repo.Update(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("更新用户状态失败: %w", err)
	}

	// 禁用用户时，注销该用户的所有会话
	if status == 0 && s.authSvc != nil {
		if err := s.authSvc.InvalidateUserSessions(id); err != nil {
			// 记录日志但不影响状态更新
			fmt.Printf("注销用户会话失败: userId=%d, err=%v\n", id, err)
		}
	}

	// 启用用户时，恢复会话有效性
	if status == 1 && s.authSvc != nil {
		if err := s.authSvc.RestoreUserSessions(id); err != nil {
			fmt.Printf("恢复用户会话失败: userId=%d, err=%v\n", id, err)
		}
	}

	return toUserResponse(user), nil
}

// DeleteUser 删除用户
func (s *service) DeleteUser(ctx *gin.Context, id int64) error {
	// 检查用户是否存在
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// 软删除用户
	return s.repo.Delete(ctx, id)
}

// ListUsers 获取用户列表
func (s *service) ListUsers(ctx *gin.Context, req *UserListRequest) (*UserListResponse, error) {
	users, total, err := s.repo.List(ctx, req)
	if err != nil {
		return nil, err
	}

	// 转换为响应格式
	userResponses := make([]*UserResponse, len(users))
	for i, user := range users {
		userResponses[i] = toUserResponse(user)
	}

	return &UserListResponse{
		List:  userResponses,
		Total: total,
		Page:  req.Page,
		Limit: req.PageSize,
	}, nil
}

// ResetPassword 重置密码
func (s *service) ResetPassword(ctx *gin.Context, id int64, req *ResetPasswordRequest) error {
	// 检查用户是否存在
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// 加密新密码
	passwordHash, err := hashPassword(req.NewPassword)
	if err != nil {
		return fmt.Errorf("加密密码失败: %w", err)
	}

	// 更新密码
	return s.repo.UpdatePassword(ctx, id, passwordHash)
}

// hashPassword 加密密码
func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// GenerateRandomPassword 生成随机密码
func GenerateRandomPassword(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes)[:length], nil
}

// toUserResponse 将用户模型转换为响应格式
func toUserResponse(user *User) *UserResponse {
	return &UserResponse{
		ID:          user.ID,
		Username:    user.Username,
		Email:       user.Email,
		Phone:       user.Phone,
		RealName:    user.RealName,
		Avatar:      user.Avatar,
		Role:        user.Role,
		Status:      user.Status,
		LastLoginAt: user.LastLoginAt,
		LastLoginIP: user.LastLoginIP,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
	}
}
