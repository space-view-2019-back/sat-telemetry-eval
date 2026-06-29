package dingtalk_sync

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

// Repository 同步数据访问层接口
type Repository interface {
	// 部门相关
	CreateDepartment(ctx *gin.Context, dept *Department) (int64, error)
	GetDepartmentByDingID(ctx *gin.Context, dingDeptID int64) (*Department, error)
	UpdateDepartment(ctx *gin.Context, dept *Department) error
	ListDepartments(ctx *gin.Context) ([]*Department, error)
	DeactivateDepartments(ctx *gin.Context, excludeDingIDs []int64) (int64, error)

	// 用户-部门关联相关
	CreateUserDepartment(ctx *gin.Context, ud *UserDepartment) error
	DeleteUserDepartmentsByUserID(ctx *gin.Context, userID int64) error
	GetUserDepartments(ctx *gin.Context, userID int64) ([]*Department, error)
	GetDepartmentUsers(ctx *gin.Context, departmentID int64) ([]int64, error)

	// 同步日志相关
	CreateSyncLog(ctx *gin.Context, log *SyncLog) (int64, error)
	UpdateSyncLog(ctx *gin.Context, log *SyncLog) error
	GetLatestSyncLog(ctx *gin.Context) (*SyncLog, error)
	ListSyncLogs(ctx *gin.Context, req *SyncLogListRequest) ([]*SyncLog, int64, error)

	// 用户同步相关字段更新
	UpdateUserSyncInfo(ctx *gin.Context, userID int64, jobNumber, position, dingUnionID string, lastSyncTime int64) error
	GetUsersNotSyncedSince(ctx *gin.Context, sinceTimestamp int64) ([]int64, error)
	DeactivateUsers(ctx *gin.Context, userIDs []int64) error
}

type repository struct {
	db *sql.DB
}

// NewRepository 创建同步数据访问层
func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

// CreateDepartment 创建部门
func (r *repository) CreateDepartment(ctx *gin.Context, dept *Department) (int64, error) {
	query := `
		INSERT INTO departments (ding_dept_id, name, parent_ding_dept_id, parent_id, level, order_num, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id
	`
	now := time.Now().Unix()

	err := r.db.QueryRowContext(ctx, query,
		dept.DingDeptID, dept.Name, dept.ParentDingDeptID, dept.ParentID,
		dept.Level, dept.OrderNum, dept.Status, now, now,
	).Scan(&dept.ID)
	if err != nil {
		return 0, fmt.Errorf("创建部门失败: %w", err)
	}

	dept.CreatedAt = now
	dept.UpdatedAt = now
	return dept.ID, nil
}

// GetDepartmentByDingID 根据钉钉部门ID获取部门
func (r *repository) GetDepartmentByDingID(ctx *gin.Context, dingDeptID int64) (*Department, error) {
	query := `
		SELECT id, ding_dept_id, name, parent_ding_dept_id, parent_id, level, order_num, status, created_at, updated_at, deleted_at
		FROM departments
		WHERE ding_dept_id = $1 AND deleted_at IS NULL
	`
	dept := &Department{}
	err := r.db.QueryRowContext(ctx, query, dingDeptID).Scan(
		&dept.ID, &dept.DingDeptID, &dept.Name, &dept.ParentDingDeptID, &dept.ParentID,
		&dept.Level, &dept.OrderNum, &dept.Status, &dept.CreatedAt, &dept.UpdatedAt, &dept.DeletedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("查询部门失败: %w", err)
	}
	return dept, nil
}

// UpdateDepartment 更新部门
func (r *repository) UpdateDepartment(ctx *gin.Context, dept *Department) error {
	query := `
		UPDATE departments
		SET name = $1, parent_ding_dept_id = $2, parent_id = $3, level = $4, order_num = $5, status = $6, updated_at = $7
		WHERE id = $8 AND deleted_at IS NULL
	`
	now := time.Now().Unix()
	_, err := r.db.ExecContext(ctx, query,
		dept.Name, dept.ParentDingDeptID, dept.ParentID,
		dept.Level, dept.OrderNum, dept.Status, now, dept.ID,
	)
	if err != nil {
		return fmt.Errorf("更新部门失败: %w", err)
	}
	dept.UpdatedAt = now
	return nil
}

// ListDepartments 获取所有部门列表
func (r *repository) ListDepartments(ctx *gin.Context) ([]*Department, error) {
	query := `
		SELECT id, ding_dept_id, name, parent_ding_dept_id, parent_id, level, order_num, status, created_at, updated_at, deleted_at
		FROM departments
		WHERE deleted_at IS NULL
		ORDER BY level ASC, order_num ASC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("查询部门列表失败: %w", err)
	}
	defer rows.Close()

	departments := []*Department{}
	for rows.Next() {
		dept := &Department{}
		err := rows.Scan(
			&dept.ID, &dept.DingDeptID, &dept.Name, &dept.ParentDingDeptID, &dept.ParentID,
			&dept.Level, &dept.OrderNum, &dept.Status, &dept.CreatedAt, &dept.UpdatedAt, &dept.DeletedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("扫描部门数据失败: %w", err)
		}
		departments = append(departments, dept)
	}
	return departments, nil
}

// DeactivateDepartments 停用不在钉钉中的部门
func (r *repository) DeactivateDepartments(ctx *gin.Context, excludeDingIDs []int64) (int64, error) {
	if len(excludeDingIDs) == 0 {
		return 0, nil
	}

	// 构建 NOT IN 子句
	query := `
		UPDATE departments
		SET status = 0, updated_at = $1
		WHERE deleted_at IS NULL AND status = 1 AND ding_dept_id NOT IN (
	`
	now := time.Now().Unix()
	args := []interface{}{now}

	for i, id := range excludeDingIDs {
		if i > 0 {
			query += ", "
		}
		query += fmt.Sprintf("$%d", i+2)
		args = append(args, id)
	}
	query += ")"

	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, fmt.Errorf("停用部门失败: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	return rowsAffected, nil
}

// CreateUserDepartment 创建用户-部门关联
func (r *repository) CreateUserDepartment(ctx *gin.Context, ud *UserDepartment) error {
	query := `
		INSERT INTO user_departments (user_id, department_id, is_leader, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id, department_id) DO UPDATE SET is_leader = $3, updated_at = $5
	`
	now := time.Now().Unix()
	_, err := r.db.ExecContext(ctx, query, ud.UserID, ud.DepartmentID, ud.IsLeader, now, now)
	if err != nil {
		return fmt.Errorf("创建用户-部门关联失败: %w", err)
	}
	ud.CreatedAt = now
	ud.UpdatedAt = now
	return nil
}

// DeleteUserDepartmentsByUserID 删除用户的所有部门关联
func (r *repository) DeleteUserDepartmentsByUserID(ctx *gin.Context, userID int64) error {
	query := `DELETE FROM user_departments WHERE user_id = $1`
	_, err := r.db.ExecContext(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("删除用户部门关联失败: %w", err)
	}
	return nil
}

// GetUserDepartments 获取用户所属部门列表
func (r *repository) GetUserDepartments(ctx *gin.Context, userID int64) ([]*Department, error) {
	query := `
		SELECT d.id, d.ding_dept_id, d.name, d.parent_ding_dept_id, d.parent_id, d.level, d.order_num, d.status, d.created_at, d.updated_at, d.deleted_at
		FROM departments d
		INNER JOIN user_departments ud ON d.id = ud.department_id
		WHERE ud.user_id = $1 AND d.deleted_at IS NULL
		ORDER BY d.level ASC, d.order_num ASC
	`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("查询用户部门失败: %w", err)
	}
	defer rows.Close()

	departments := []*Department{}
	for rows.Next() {
		dept := &Department{}
		err := rows.Scan(
			&dept.ID, &dept.DingDeptID, &dept.Name, &dept.ParentDingDeptID, &dept.ParentID,
			&dept.Level, &dept.OrderNum, &dept.Status, &dept.CreatedAt, &dept.UpdatedAt, &dept.DeletedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("扫描部门数据失败: %w", err)
		}
		departments = append(departments, dept)
	}
	return departments, nil
}

// GetDepartmentUsers 获取部门下的用户ID列表
func (r *repository) GetDepartmentUsers(ctx *gin.Context, departmentID int64) ([]int64, error) {
	query := `SELECT user_id FROM user_departments WHERE department_id = $1`
	rows, err := r.db.QueryContext(ctx, query, departmentID)
	if err != nil {
		return nil, fmt.Errorf("查询部门用户失败: %w", err)
	}
	defer rows.Close()

	userIDs := []int64{}
	for rows.Next() {
		var userID int64
		if err := rows.Scan(&userID); err != nil {
			return nil, fmt.Errorf("扫描用户ID失败: %w", err)
		}
		userIDs = append(userIDs, userID)
	}
	return userIDs, nil
}

// CreateSyncLog 创建同步日志
func (r *repository) CreateSyncLog(ctx *gin.Context, log *SyncLog) (int64, error) {
	query := `
		INSERT INTO dingtalk_sync_logs (sync_type, status, start_at, total_departments, synced_departments, failed_departments, total_users, synced_users, failed_users, deactivated_users, error_message, details, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING id
	`
	now := time.Now().Unix()

	// 处理 details 字段：空字符串转为 null
	details := log.Details
	if details == "" {
		details = "null"
	}

	err := r.db.QueryRowContext(ctx, query,
		log.SyncType, log.Status, log.StartAt,
		log.TotalDepartments, log.SyncedDepartments, log.FailedDepartments,
		log.TotalUsers, log.SyncedUsers, log.FailedUsers, log.DeactivatedUsers,
		log.ErrorMessage, details, now,
	).Scan(&log.ID)
	if err != nil {
		return 0, fmt.Errorf("创建同步日志失败: %w", err)
	}
	log.CreatedAt = now
	return log.ID, nil
}

// UpdateSyncLog 更新同步日志
func (r *repository) UpdateSyncLog(ctx *gin.Context, log *SyncLog) error {
	query := `
		UPDATE dingtalk_sync_logs
		SET status = $1, end_at = $2, total_departments = $3, synced_departments = $4, failed_departments = $5,
		    total_users = $6, synced_users = $7, failed_users = $8, deactivated_users = $9, error_message = $10, details = $11
		WHERE id = $12
	`

	// 处理 details 字段：空字符串转为 null
	details := log.Details
	if details == "" {
		details = "null"
	}

	_, err := r.db.ExecContext(ctx, query,
		log.Status, log.EndAt,
		log.TotalDepartments, log.SyncedDepartments, log.FailedDepartments,
		log.TotalUsers, log.SyncedUsers, log.FailedUsers, log.DeactivatedUsers,
		log.ErrorMessage, details, log.ID,
	)
	if err != nil {
		return fmt.Errorf("更新同步日志失败: %w", err)
	}
	return nil
}

// GetLatestSyncLog 获取最新的同步日志
func (r *repository) GetLatestSyncLog(ctx *gin.Context) (*SyncLog, error) {
	query := `
		SELECT id, sync_type, status, start_at, end_at, total_departments, synced_departments, failed_departments,
		       total_users, synced_users, failed_users, deactivated_users, error_message, details, created_at
		FROM dingtalk_sync_logs
		ORDER BY created_at DESC
		LIMIT 1
	`
	log := &SyncLog{}
	err := r.db.QueryRowContext(ctx, query).Scan(
		&log.ID, &log.SyncType, &log.Status, &log.StartAt, &log.EndAt,
		&log.TotalDepartments, &log.SyncedDepartments, &log.FailedDepartments,
		&log.TotalUsers, &log.SyncedUsers, &log.FailedUsers, &log.DeactivatedUsers,
		&log.ErrorMessage, &log.Details, &log.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("查询最新同步日志失败: %w", err)
	}
	return log, nil
}

// ListSyncLogs 获取同步日志列表
func (r *repository) ListSyncLogs(ctx *gin.Context, req *SyncLogListRequest) ([]*SyncLog, int64, error) {
	where := "WHERE 1=1"
	args := []interface{}{}
	argIndex := 1

	if req.SyncType != "" {
		where += fmt.Sprintf(" AND sync_type = $%d", argIndex)
		args = append(args, req.SyncType)
		argIndex++
	}
	if req.Status != "" {
		where += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, req.Status)
		argIndex++
	}

	// 查询总数
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM dingtalk_sync_logs %s", where)
	var total int64
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("查询同步日志总数失败: %w", err)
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
		SELECT id, sync_type, status, start_at, end_at, total_departments, synced_departments, failed_departments,
		       total_users, synced_users, failed_users, deactivated_users, error_message, details, created_at
		FROM dingtalk_sync_logs
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, where, argIndex, argIndex+1)
	args = append(args, pageSize, offset)

	rows, err := r.db.QueryContext(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("查询同步日志列表失败: %w", err)
	}
	defer rows.Close()

	logs := []*SyncLog{}
	for rows.Next() {
		log := &SyncLog{}
		err := rows.Scan(
			&log.ID, &log.SyncType, &log.Status, &log.StartAt, &log.EndAt,
			&log.TotalDepartments, &log.SyncedDepartments, &log.FailedDepartments,
			&log.TotalUsers, &log.SyncedUsers, &log.FailedUsers, &log.DeactivatedUsers,
			&log.ErrorMessage, &log.Details, &log.CreatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("扫描同步日志数据失败: %w", err)
		}
		logs = append(logs, log)
	}
	return logs, total, nil
}

// UpdateUserSyncInfo 更新用户同步信息
func (r *repository) UpdateUserSyncInfo(ctx *gin.Context, userID int64, jobNumber, position, dingUnionID string, lastSyncTime int64) error {
	query := `
		UPDATE users
		SET job_number = $1, position = $2, ding_union_id = $3, last_sync_time = $4, updated_at = $5
		WHERE id = $6 AND deleted_at IS NULL
	`
	now := time.Now().Unix()
	_, err := r.db.ExecContext(ctx, query, jobNumber, position, dingUnionID, lastSyncTime, now, userID)
	if err != nil {
		return fmt.Errorf("更新用户同步信息失败: %w", err)
	}
	return nil
}

// GetUsersNotSyncedSince 获取指定时间后未同步的用户（仅限有钉钉ID的用户，内部用户不判断离职）
func (r *repository) GetUsersNotSyncedSince(ctx *gin.Context, sinceTimestamp int64) ([]int64, error) {
	query := `
		SELECT id FROM users
		WHERE deleted_at IS NULL AND status = 1 AND ding_id != '' AND (last_sync_time IS NULL OR last_sync_time < $1)
	`
	rows, err := r.db.QueryContext(ctx, query, sinceTimestamp)
	if err != nil {
		return nil, fmt.Errorf("查询未同步用户失败: %w", err)
	}
	defer rows.Close()

	userIDs := []int64{}
	for rows.Next() {
		var userID int64
		if err := rows.Scan(&userID); err != nil {
			return nil, fmt.Errorf("扫描用户ID失败: %w", err)
		}
		userIDs = append(userIDs, userID)
	}
	return userIDs, nil
}

// DeactivateUsers 批量禁用用户
func (r *repository) DeactivateUsers(ctx *gin.Context, userIDs []int64) error {
	if len(userIDs) == 0 {
		return nil
	}

	query := `
		UPDATE users
		SET status = 0, updated_at = $1
		WHERE id IN (
	`
	now := time.Now().Unix()
	args := []interface{}{now}

	for i, id := range userIDs {
		if i > 0 {
			query += ", "
		}
		query += fmt.Sprintf("$%d", i+2)
		args = append(args, id)
	}
	query += ")"

	_, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("禁用用户失败: %w", err)
	}
	return nil
}
