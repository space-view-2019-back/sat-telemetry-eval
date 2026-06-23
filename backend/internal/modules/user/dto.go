package user

// CreateUserRequest 创建用户请求
type CreateUserRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Password string `json:"password" binding:"required,min=6,max=50"`
	Email    string `json:"email" binding:"omitempty,email"`
	Phone    string `json:"phone" binding:"required,len=11"`
	RealName string `json:"real_name" binding:"omitempty,max=50"`
	Avatar   string `json:"avatar" binding:"omitempty,url"`
	Status   int    `json:"status" binding:"omitempty,oneof=0 1"`
}

// UpdateUserRequest 更新用户请求
type UpdateUserRequest struct {
	Email    string `json:"email" binding:"omitempty,email"`
	Phone    string `json:"phone" binding:"omitempty,len=11"`
	RealName string `json:"real_name" binding:"omitempty,max=50"`
	Avatar   string `json:"avatar" binding:"omitempty,url"`
	Role     string `json:"role" binding:"omitempty,oneof=admin user guest"`
	Status   int    `json:"status" binding:"omitempty,oneof=0 1"`
}

// ResetPasswordRequest 重置密码请求
type ResetPasswordRequest struct {
	NewPassword string `json:"new_password" binding:"required,min=6,max=50"`
}

// UserResponse 用户响应
type UserResponse struct {
	ID          int64   `json:"id"`
	Username    string  `json:"username"`
	Email       string  `json:"email"`
	Phone       string  `json:"phone"`
	RealName    string  `json:"real_name"`
	Avatar      string  `json:"avatar"`
	DingID      string  `json:"ding_id"`
	Role        string  `json:"role"`
	Status      int     `json:"status"`
	LastLoginAt *int64 `json:"last_login_at"`
	LastLoginIP *string `json:"last_login_ip"` // 可能为NULL
	CreatedAt   int64   `json:"created_at"`
	UpdatedAt   int64   `json:"updated_at"`
	Departments []string `json:"departments"` // 用户所属部门名称列表
}

// UserListRequest 用户列表请求（查询参数）
type UserListRequest struct {
	Keyword string `form:"keyword" binding:"omitempty,max=100"` // 统一搜索关键词（用户名、姓名、手机号）
	Status  *int   `form:"status" binding:"omitempty,oneof=0 1"`
	Page    int    `form:"page" binding:"omitempty,min=1" default:"1"`
	PageSize int    `form:"page_size" binding:"omitempty,min=1,max=100" default:"20"`
}

// UserListResponse 用户列表响应
type UserListResponse struct {
	List  []*UserResponse `json:"list"`
	Total int64           `json:"total"`
	Page  int             `json:"page"`
	Limit int             `json:"limit"`
}
