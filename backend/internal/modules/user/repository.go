package user

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

// Repository 用户数据访问层接口
type Repository interface {
	Create(ctx *gin.Context, user *User) (int64, error)
	GetByID(ctx *gin.Context, id int64) (*User, error)
	GetByUsername(ctx *gin.Context, username string) (*User, error)
	Update(ctx *gin.Context, user *User) error
	Delete(ctx *gin.Context, id int64) error
	List(ctx *gin.Context, req *UserListRequest) ([]*User, int64, error)
	UpdatePassword(ctx *gin.Context, id int64, passwordHash string) error
	UpdateLastLogin(ctx *gin.Context, id int64, loginAt int64, loginIP string) error
}

type repository struct {
	db *sql.DB
}

// NewRepository 创建用户数据访问层
func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

// Create 创建用户
func (r *repository) Create(ctx *gin.Context, user *User) (int64, error) {
	query := `
		INSERT INTO users (username, password_hash, email, phone, real_name, avatar, role, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id
	`
	now := time.Now().Unix()
	err := r.db.QueryRowContext(ctx, query,
		user.Username, user.PasswordHash, user.Email, user.Phone,
		user.RealName, user.Avatar, user.Role, user.Status, now, now,
	).Scan(&user.ID)
	if err != nil {
		return 0, fmt.Errorf("创建用户失败: %w", err)
	}
	return user.ID, nil
}

// GetByID 根据ID获取用户
func (r *repository) GetByID(ctx *gin.Context, id int64) (*User, error) {
	query := `
		SELECT id, username, password_hash, email, phone, real_name, avatar, role, status,
		       last_login_at, last_login_ip, created_at, updated_at, deleted_at
		FROM users
		WHERE id = $1 AND deleted_at IS NULL
	`
	user := &User{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID, &user.Username, &user.PasswordHash, &user.Email, &user.Phone,
		&user.RealName, &user.Avatar, &user.Role, &user.Status, &user.LastLoginAt,
		&user.LastLoginIP, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("用户不存在")
		}
		return nil, fmt.Errorf("获取用户失败: %w", err)
	}
	return user, nil
}

// GetByUsername 根据用户名获取用户
func (r *repository) GetByUsername(ctx *gin.Context, username string) (*User, error) {
	query := `
		SELECT id, username, password_hash, email, phone, real_name, avatar, role, status,
		       last_login_at, last_login_ip, created_at, updated_at, deleted_at
		FROM users
		WHERE username = $1 AND deleted_at IS NULL
	`
	user := &User{}
	err := r.db.QueryRowContext(ctx, query, username).Scan(
		&user.ID, &user.Username, &user.PasswordHash, &user.Email, &user.Phone,
		&user.RealName, &user.Avatar, &user.Role, &user.Status, &user.LastLoginAt,
		&user.LastLoginIP, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("用户不存在")
		}
		return nil, fmt.Errorf("获取用户失败: %w", err)
	}
	return user, nil
}

// Update 更新用户
func (r *repository) Update(ctx *gin.Context, user *User) error {
	query := `
		UPDATE users
		SET email = $1, phone = $2, real_name = $3, avatar = $4, role = $5, status = $6, updated_at = $7
		WHERE id = $8 AND deleted_at IS NULL
	`
	now := time.Now().Unix()
	_, err := r.db.ExecContext(ctx, query,
		user.Email, user.Phone, user.RealName, user.Avatar, user.Role, user.Status, now, user.ID,
	)
	if err != nil {
		return fmt.Errorf("更新用户失败: %w", err)
	}
	return nil
}

// Delete 删除用户（软删除）
func (r *repository) Delete(ctx *gin.Context, id int64) error {
	query := `
		UPDATE users
		SET deleted_at = $1, updated_at = $2
		WHERE id = $3 AND deleted_at IS NULL
	`
	now := time.Now().Unix()
	_, err := r.db.ExecContext(ctx, query, now, now, id)
	if err != nil {
		return fmt.Errorf("删除用户失败: %w", err)
	}
	return nil
}

// List 获取用户列表（分页、过滤）
func (r *repository) List(ctx *gin.Context, req *UserListRequest) ([]*User, int64, error) {
	// 构建查询条件
	where := "WHERE deleted_at IS NULL"
	args := []interface{}{}
	argIndex := 1

	if req.Username != "" {
		where += fmt.Sprintf(" AND username LIKE $%d", argIndex)
		args = append(args, "%"+req.Username+"%")
		argIndex++
	}

	if req.RealName != "" {
		where += fmt.Sprintf(" AND real_name LIKE $%d", argIndex)
		args = append(args, "%"+req.RealName+"%")
		argIndex++
	}

	if req.Status != nil {
		where += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, *req.Status)
		argIndex++
	}

	// 查询总数
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM users %s", where)
	var total int64
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("查询用户总数失败: %w", err)
	}

	// 查询列表
	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	listQuery := fmt.Sprintf(`
		SELECT id, username, password_hash, email, phone, real_name, avatar, role, status,
		       last_login_at, last_login_ip, created_at, updated_at, deleted_at
		FROM users
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, where, argIndex, argIndex+1)
	args = append(args, pageSize, offset)

	rows, err := r.db.QueryContext(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("查询用户列表失败: %w", err)
	}
	defer rows.Close()

	users := []*User{}
	for rows.Next() {
		user := &User{}
		err := rows.Scan(
			&user.ID, &user.Username, &user.PasswordHash, &user.Email, &user.Phone,
			&user.RealName, &user.Avatar, &user.Role, &user.Status, &user.LastLoginAt,
			&user.LastLoginIP, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("扫描用户数据失败: %w", err)
		}
		users = append(users, user)
	}

	return users, total, nil
}

// UpdatePassword 更新密码
func (r *repository) UpdatePassword(ctx *gin.Context, id int64, passwordHash string) error {
	query := `
		UPDATE users
		SET password_hash = $1, updated_at = $2
		WHERE id = $3 AND deleted_at IS NULL
	`
	now := time.Now().Unix()
	_, err := r.db.ExecContext(ctx, query, passwordHash, now, id)
	if err != nil {
		return fmt.Errorf("更新密码失败: %w", err)
	}
	return nil
}

// UpdateLastLogin 更新最后登录信息
func (r *repository) UpdateLastLogin(ctx *gin.Context, id int64, loginAt int64, loginIP string) error {
	query := `
		UPDATE users
		SET last_login_at = $1, last_login_ip = $2, updated_at = $3
		WHERE id = $4
	`
	now := time.Now().Unix()
	_, err := r.db.ExecContext(ctx, query, loginAt, loginIP, now, id)
	if err != nil {
		return fmt.Errorf("更新最后登录信息失败: %w", err)
	}
	return nil
}
