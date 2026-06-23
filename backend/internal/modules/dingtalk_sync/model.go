package dingtalk_sync

// Department 部门模型 - 与数据库表 departments 对应
type Department struct {
	ID               int64  `db:"id" json:"id"`
	DingDeptID       int64  `db:"ding_dept_id" json:"ding_dept_id"`
	Name             string `db:"name" json:"name"`
	ParentDingDeptID int64  `db:"parent_ding_dept_id" json:"parent_ding_dept_id"`
	ParentID         *int64 `db:"parent_id" json:"parent_id"`
	Level            int    `db:"level" json:"level"`
	OrderNum         int    `db:"order_num" json:"order_num"`
	Status           int    `db:"status" json:"status"` // 1:正常 0:停用
	CreatedAt        int64  `db:"created_at" json:"created_at"`
	UpdatedAt        int64  `db:"updated_at" json:"updated_at"`
	DeletedAt        *int64 `db:"deleted_at" json:"deleted_at"`
}

// TableName 返回表名
func (Department) TableName() string {
	return "departments"
}

// UserDepartment 用户-部门关联模型
type UserDepartment struct {
	ID           int64 `db:"id" json:"id"`
	UserID       int64 `db:"user_id" json:"user_id"`
	DepartmentID int64 `db:"department_id" json:"department_id"`
	IsLeader     bool  `db:"is_leader" json:"is_leader"`
	CreatedAt    int64 `db:"created_at" json:"created_at"`
	UpdatedAt    int64 `db:"updated_at" json:"updated_at"`
}

// TableName 返回表名
func (UserDepartment) TableName() string {
	return "user_departments"
}

// SyncLog 同步日志模型
type SyncLog struct {
	ID                int64  `db:"id" json:"id"`
	SyncType          string `db:"sync_type" json:"sync_type"`     // 'department', 'user', 'full'
	Status            string `db:"status" json:"status"`           // 'running', 'success', 'failed'
	StartAt           int64  `db:"start_at" json:"start_at"`
	EndAt             *int64 `db:"end_at" json:"end_at"`
	TotalDepartments  int    `db:"total_departments" json:"total_departments"`
	SyncedDepartments int    `db:"synced_departments" json:"synced_departments"`
	FailedDepartments int    `db:"failed_departments" json:"failed_departments"`
	TotalUsers        int    `db:"total_users" json:"total_users"`
	SyncedUsers       int    `db:"synced_users" json:"synced_users"`
	FailedUsers       int    `db:"failed_users" json:"failed_users"`
	DeactivatedUsers  int    `db:"deactivated_users" json:"deactivated_users"`
	ErrorMessage      string `db:"error_message" json:"error_message"`
	Details           string `db:"details" json:"details"` // JSON格式详细信息
	CreatedAt         int64  `db:"created_at" json:"created_at"`
}

// TableName 返回表名
func (SyncLog) TableName() string {
	return "dingtalk_sync_logs"
}

// SyncLogListRequest 同步日志列表请求
type SyncLogListRequest struct {
	SyncType string `form:"sync_type" binding:"omitempty,oneof=department user full"`
	Status   string `form:"status" binding:"omitempty,oneof=running success failed"`
	Page     int    `form:"page" binding:"omitempty,min=1" default:"1"`
	PageSize int    `form:"page_size" binding:"omitempty,min=1,max=100" default:"20"`
}

// SyncLogListResponse 同步日志列表响应
type SyncLogListResponse struct {
	List  []*SyncLog `json:"list"`
	Total int64      `json:"total"`
	Page  int        `json:"page"`
	Limit int        `json:"limit"`
}

// SyncStatusResponse 同步状态响应
type SyncStatusResponse struct {
	IsRunning      bool   `json:"is_running"`
	LastSyncAt     *int64 `json:"last_sync_at"`
	LastSyncStatus string `json:"last_sync_status"`
}

// DingTalkDepartment 钉钉部门数据结构
type DingTalkDepartment struct {
	DeptID      int64  `json:"dept_id"`
	Name        string `json:"name"`
	ParentID    int64  `json:"parent_id"`
	Order       string `json:"order"`
	CreateDept  bool   `json:"createDept"`
	AutoAddUser bool   `json:"autoAddUser"`
}

// DingTalkDeptListResponse 钉钉部门列表响应
type DingTalkDeptListResponse struct {
	ErrCode int                   `json:"errcode"`
	ErrMsg  string                `json:"errmsg"`
	Result  []*DingTalkDepartment `json:"result"`
}

// DingTalkUserListItem 钉钉部门用户列表项
type DingTalkUserListItem struct {
	UserID string `json:"userid"`
	Name   string `json:"name"`
}

// DingTalkDeptUserListResponse 钉钉部门用户列表响应
type DingTalkDeptUserListResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
	Result  struct {
		HasMore  bool                   `json:"hasMore"`
		Cursor   int64                  `json:"cursor"`
		UserList []*DingTalkUserListItem `json:"list"`
	} `json:"result"`
}

// DingTalkUserDetail 钉钉用户详情
type DingTalkUserDetail struct {
	UserID   string `json:"userid"`
	UnionID  string `json:"unionid"`
	Name     string `json:"name"`
	Avatar   string `json:"avatar"`
	Mobile   string `json:"mobile"`
	Email    string `json:"email"`
	JobNumber string `json:"jobnumber"`
	Position string `json:"position"`
	DeptIDList []int64 `json:"dept_id_list"`
	DeptOrderList []struct {
		DeptID int64 `json:"dept_id"`
		Order  int64 `json:"order"`
	} `json:"dept_order_list"`
	IsLeader  bool   `json:"isLeader"`
	HiredDate int64  `json:"hiredDate"`
	StateCode string `json:"stateCode"`
}
