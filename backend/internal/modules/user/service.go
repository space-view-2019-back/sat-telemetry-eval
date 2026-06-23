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
	SyncDingInfo(ctx *gin.Context, id int64) (*UserResponse, error)
	UpdatePhoneAndSyncDingInfo(ctx *gin.Context, id int64, phone string) (*UserResponse, error)
}

type service struct {
	repo       Repository
	authSvc    AuthService
	dingSvc    DingTalkService
}

// AuthService 认证服务接口（避免循环依赖）
type AuthService interface {
	InvalidateUserSessions(userID int64) error
	RestoreUserSessions(userID int64) error
}

// DingTalkUserInfo 钉钉用户查询结果
type DingTalkUserInfo struct {
	DingID string // 钉钉用户ID（unionId 或 userId）
	Avatar string // 头像URL
	Name   string // 用户姓名
}

// DingTalkService 钉钉服务接口（避免循环依赖）
type DingTalkService interface {
	GetUserByMobile(mobile string) (*DingTalkUserInfo, error)
}

// NewService 创建用户业务逻辑层
func NewService(repo Repository, authSvc AuthService, dingSvc DingTalkService) Service {
	return &service{repo: repo, authSvc: authSvc, dingSvc: dingSvc}
}

// CreateUser 创建用户
func (s *service) CreateUser(ctx *gin.Context, req *CreateUserRequest) (*UserResponse, error) {
	fmt.Printf("[CreateUser] 开始创建用户: username=%s, phone=%s, realName=%s\n", req.Username, req.Phone, req.RealName)

	// 检查用户名是否已存在
	fmt.Printf("[CreateUser] 步骤1: 检查用户名是否已存在: %s\n", req.Username)
	_, err := s.repo.GetByUsername(ctx, req.Username)
	if err == nil {
		fmt.Printf("[CreateUser] 用户名已存在: %s\n", req.Username)
		return nil, fmt.Errorf("用户名已存在")
	}
	fmt.Printf("[CreateUser] 用户名检查通过: %s (err=%v)\n", req.Username, err)

	// 检查手机号是否已存在
	fmt.Printf("[CreateUser] 步骤2: 检查手机号是否已存在: %s\n", req.Phone)
	_, err = s.repo.GetByPhone(ctx, req.Phone)
	if err == nil {
		fmt.Printf("[CreateUser] 手机号已被使用: %s\n", req.Phone)
		return nil, fmt.Errorf("手机号已被使用")
	}
	fmt.Printf("[CreateUser] 手机号检查通过: %s (err=%v)\n", req.Phone, err)

	// 加密密码
	fmt.Printf("[CreateUser] 步骤3: 加密密码\n")
	passwordHash, err := hashPassword(req.Password)
	if err != nil {
		fmt.Printf("[CreateUser] 加密密码失败: %v\n", err)
		return nil, fmt.Errorf("加密密码失败: %w", err)
	}
	fmt.Printf("[CreateUser] 密码加密成功\n")

	// 创建用户
	fmt.Printf("[CreateUser] 步骤4: 插入数据库\n")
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
		fmt.Printf("[CreateUser] 插入数据库失败: %v\n", err)
		return nil, err
	}

	user.ID = id
	fmt.Printf("[CreateUser] 插入数据库成功: userId=%d\n", id)

	// 根据手机号查询钉钉信息，如果存在则自动绑定
	fmt.Printf("[CreateUser] 步骤5: 查询钉钉信息, dingSvc=%v\n", s.dingSvc != nil)
	if s.dingSvc != nil {
		fmt.Printf("[CreateUser] 开始查询钉钉用户: phone=%s\n", req.Phone)
		dingUser, dingErr := s.dingSvc.GetUserByMobile(req.Phone)
		if dingErr != nil {
			// 查询失败不影响用户创建，仅记录日志
			fmt.Printf("[CreateUser] 查询钉钉用户失败: phone=%s, err=%v\n", req.Phone, dingErr)
		} else if dingUser != nil {
			fmt.Printf("[CreateUser] 找到钉钉用户: dingId=%s, avatar=%s, name=%s\n", dingUser.DingID, dingUser.Avatar, dingUser.Name)
			// 找到钉钉用户，更新 DingID 和头像
			if updateErr := s.repo.UpdateDingInfo(ctx, id, dingUser.DingID, dingUser.Avatar); updateErr != nil {
				fmt.Printf("[CreateUser] 更新钉钉信息失败: userId=%d, err=%v\n", id, updateErr)
			} else {
				user.DingID = dingUser.DingID
				user.Avatar = dingUser.Avatar
				fmt.Printf("[CreateUser] 自动绑定钉钉用户成功: userId=%d, dingId=%s\n", id, dingUser.DingID)
			}
		} else {
			fmt.Printf("[CreateUser] 手机号 %s 未找到钉钉用户\n", req.Phone)
		}
	} else {
		fmt.Printf("[CreateUser] 钉钉服务未配置，跳过钉钉查询\n")
	}

	fmt.Printf("[CreateUser] 创建用户完成: userId=%d, username=%s\n", user.ID, user.Username)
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

		// 查询用户的部门信息
		departments, err := s.repo.GetUserDepartmentNames(ctx, user.ID)
		if err != nil {
			// 查询失败不影响用户列表，记录日志继续
			fmt.Printf("[ListUsers] 获取用户部门失败: userID=%d, err=%v\n", user.ID, err)
		} else {
			userResponses[i].Departments = departments
		}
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

// SyncDingInfo 同步用户的钉钉信息
func (s *service) SyncDingInfo(ctx *gin.Context, id int64) (*UserResponse, error) {
	fmt.Printf("[SyncDingInfo] 开始同步钉钉信息: userId=%d\n", id)

	// 获取用户
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// 检查是否有手机号
	if user.Phone == "" {
		return nil, fmt.Errorf("用户没有手机号，无法同步钉钉信息")
	}

	// 检查钉钉服务是否可用
	if s.dingSvc == nil {
		return nil, fmt.Errorf("钉钉服务未配置")
	}

	// 调用钉钉接口查询用户信息
	fmt.Printf("[SyncDingInfo] 查询钉钉用户: phone=%s\n", user.Phone)
	dingUser, err := s.dingSvc.GetUserByMobile(user.Phone)
	if err != nil {
		fmt.Printf("[SyncDingInfo] 查询钉钉用户失败: %v\n", err)
		return nil, fmt.Errorf("查询钉钉用户失败: %w", err)
	}

	if dingUser == nil {
		return nil, fmt.Errorf("手机号 %s 在钉钉中未找到对应用户", user.Phone)
	}

	// 更新用户的钉钉信息
	fmt.Printf("[SyncDingInfo] 找到钉钉用户:\n")
	fmt.Printf("  - dingId: %s\n", dingUser.DingID)
	fmt.Printf("  - name: %s\n", dingUser.Name)
	fmt.Printf("  - avatar: %s\n", dingUser.Avatar)
	fmt.Printf("  - 旧avatar: %s\n", user.Avatar)

	if err := s.repo.UpdateDingInfo(ctx, id, dingUser.DingID, dingUser.Avatar); err != nil {
		fmt.Printf("[SyncDingInfo] 更新钉钉信息失败: %v\n", err)
		return nil, fmt.Errorf("更新钉钉信息失败: %w", err)
	}

	// 更新用户对象返回
	user.DingID = dingUser.DingID
	user.Avatar = dingUser.Avatar

	fmt.Printf("[SyncDingInfo] 同步钉钉信息成功: userId=%d, dingId=%s, avatar已更新\n", id, dingUser.DingID)
	return toUserResponse(user), nil
}

// UpdatePhoneAndSyncDingInfo 修改手机号并同步钉钉信息
func (s *service) UpdatePhoneAndSyncDingInfo(ctx *gin.Context, id int64, phone string) (*UserResponse, error) {
	fmt.Printf("[UpdatePhone] 开始修改手机号: userId=%d, newPhone=%s\n", id, phone)

	// 获取用户
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// 检查新手机号是否与其他用户重复
	existingUser, _ := s.repo.GetByPhone(ctx, phone)
	if existingUser != nil && existingUser.ID != id {
		return nil, fmt.Errorf("手机号 %s 已被其他用户使用", phone)
	}

	// 更新手机号
	oldPhone := user.Phone
	user.Phone = phone
	if err := s.repo.Update(ctx, user); err != nil {
		fmt.Printf("[UpdatePhone] 更新手机号失败: %v\n", err)
		return nil, fmt.Errorf("更新手机号失败: %w", err)
	}
	fmt.Printf("[UpdatePhone] 手机号更新成功: %s -> %s\n", oldPhone, phone)

	// 自动同步钉钉信息
	if s.dingSvc != nil && phone != "" {
		fmt.Printf("[UpdatePhone] 自动同步钉钉信息: phone=%s\n", phone)
		dingUser, dingErr := s.dingSvc.GetUserByMobile(phone)
		if dingErr != nil {
			fmt.Printf("[UpdatePhone] 查询钉钉用户失败: %v\n", dingErr)
			// 查询失败不影响手机号更新，返回当前用户信息
			return toUserResponse(user), nil
		}

		if dingUser != nil {
			fmt.Printf("[UpdatePhone] 找到钉钉用户: dingId=%s, avatar=%s\n", dingUser.DingID, dingUser.Avatar)
			if updateErr := s.repo.UpdateDingInfo(ctx, id, dingUser.DingID, dingUser.Avatar); updateErr != nil {
				fmt.Printf("[UpdatePhone] 更新钉钉信息失败: %v\n", updateErr)
			} else {
				user.DingID = dingUser.DingID
				user.Avatar = dingUser.Avatar
				fmt.Printf("[UpdatePhone] 钉钉信息同步成功\n")
			}
		} else {
			fmt.Printf("[UpdatePhone] 手机号 %s 在钉钉中未找到对应用户，清除钉钉信息\n", phone)
			// 手机号变更后如果钉钉中找不到用户，清除旧的钉钉信息
			if updateErr := s.repo.UpdateDingInfo(ctx, id, "", ""); updateErr != nil {
				fmt.Printf("[UpdatePhone] 清除钉钉信息失败: %v\n", updateErr)
			} else {
				user.DingID = ""
				user.Avatar = ""
			}
		}
	}

	fmt.Printf("[UpdatePhone] 修改手机号完成: userId=%d\n", id)
	return toUserResponse(user), nil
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
		DingID:      user.DingID,
		Role:        user.Role,
		Status:      user.Status,
		LastLoginAt: user.LastLoginAt,
		LastLoginIP: user.LastLoginIP,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
	}
}
