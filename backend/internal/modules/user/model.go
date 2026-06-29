package user

// User 用户模型 - 与数据库表 users 对应
type User struct {
	ID           int64   `db:"id" json:"id"`
	Username     string  `db:"username" json:"username"`
	PasswordHash string  `db:"password_hash" json:"-"` // 不返回给前端
	Email        string  `db:"email" json:"email"`
	Phone        string  `db:"phone" json:"phone"`
	RealName     string  `db:"real_name" json:"real_name"`
	Avatar       string  `db:"avatar" json:"avatar"`
	DingID       string  `db:"ding_id" json:"ding_id"`   // 钉钉用户ID
	Role         string  `db:"role" json:"role"`       // 用户角色: admin, user, guest
	Status       int     `db:"status" json:"status"`   // 1:正常 0:禁用
	LastLoginAt  *int64  `db:"last_login_at" json:"last_login_at"` // Unix时间戳，可能为NULL
	LastLoginIP  *string `db:"last_login_ip" json:"last_login_ip"` // 可能为NULL
	CreatedAt    int64   `db:"created_at" json:"created_at"` // Unix时间戳
	UpdatedAt    int64   `db:"updated_at" json:"updated_at"` // Unix时间戳
	DeletedAt    *int64  `db:"deleted_at" json:"deleted_at"` // Unix时间戳，软删除
}

// TableName 返回表名
func (User) TableName() string {
	return "users"
}
