package ruleengine

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// Repository 规则引擎数据访问层接口
type Repository interface {
	// 规则集
	CreateRuleSet(ctx context.Context, rs *RuleSet) (int64, error)
	GetRuleSetByCode(ctx context.Context, code string) (*RuleSet, error)
	GetRuleSetByID(ctx context.Context, id int64) (*RuleSet, error)
	ListRuleSets(ctx context.Context, algorithmCode, status string, page, pageSize int) ([]*RuleSet, int64, error)
	UpdateRuleSet(ctx context.Context, rs *RuleSet) error
	UpdateRuleSetStatus(ctx context.Context, code string, status RuleSetStatus) error
	UpdateRuleSetCurrentVersion(ctx context.Context, code string, version int64) error
	DeleteRuleSet(ctx context.Context, code string) error

	// 规则版本
	CreateRuleVersion(ctx context.Context, rv *RuleVersion) (int64, error)
	GetRuleVersion(ctx context.Context, ruleSetID, version int64) (*RuleVersion, error)
	GetLatestRuleVersion(ctx context.Context, ruleSetID int64) (*RuleVersion, error)
	GetPublishedRuleVersion(ctx context.Context, ruleSetID int64) (*RuleVersion, error)
	ListRuleVersions(ctx context.Context, ruleSetID int64, page, pageSize int) ([]*RuleVersion, int64, error)
	UpdateRuleVersionStatus(ctx context.Context, id int64, status RuleVersionStatus) error
	DeleteRuleVersion(ctx context.Context, id int64) error
	GetMaxVersion(ctx context.Context, ruleSetID int64) (int64, error)

	// 批量加载
	ListPublishedRuleSets(ctx context.Context) ([]*RuleSet, error)
	// 批量获取最新规则定义
	GetLatestDefinitions(ctx context.Context, ruleSetIDs []int64) (map[int64]string, error)
	// 批量获取版本数量
	GetVersionCounts(ctx context.Context, ruleSetIDs []int64) (map[int64]int64, error)

	// 条件组合
	CreateConditionGroup(ctx context.Context, cg *ConditionGroup) (int64, error)
	GetConditionGroupByCode(ctx context.Context, code string) (*ConditionGroup, error)
	ListConditionGroups(ctx context.Context, status string, page, pageSize int) ([]*ConditionGroup, int64, error)
	UpdateConditionGroup(ctx context.Context, cg *ConditionGroup) error
	UpdateConditionGroupStatus(ctx context.Context, code string, status string) error
	DeleteConditionGroup(ctx context.Context, code string) error
	ListPublishedConditionGroups(ctx context.Context) ([]*ConditionGroup, error)
}

type repository struct {
	db *sql.DB
}

// NewRepository 创建规则引擎数据访问层
func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

// ==================== 规则集 ====================

func (r *repository) CreateRuleSet(ctx context.Context, rs *RuleSet) (int64, error) {
	query := `
		INSERT INTO rule_set (code, name, algorithm_code, rule_type, target_object, consecutive_count, current_version, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id`
	now := time.Now()
	err := r.db.QueryRowContext(ctx, query,
		rs.Code, rs.Name, rs.AlgorithmCode, rs.RuleType, rs.TargetObject, rs.ConsecutiveCount, rs.CurrentVersion, rs.Status, now, now,
	).Scan(&rs.ID)
	if err != nil {
		return 0, fmt.Errorf("创建规则集失败: %w", err)
	}
	return rs.ID, nil
}

func (r *repository) GetRuleSetByCode(ctx context.Context, code string) (*RuleSet, error) {
	query := `
		SELECT id, code, name, algorithm_code, rule_type, target_object, consecutive_count, current_version, status, created_at, updated_at
		FROM rule_set WHERE code = $1`
	rs := &RuleSet{}
	err := r.db.QueryRowContext(ctx, query, code).Scan(
		&rs.ID, &rs.Code, &rs.Name, &rs.AlgorithmCode, &rs.RuleType, &rs.TargetObject, &rs.ConsecutiveCount, &rs.CurrentVersion,
		&rs.Status, &rs.CreatedAt, &rs.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("规则集不存在: %s", code)
		}
		return nil, fmt.Errorf("查询规则集失败: %w", err)
	}
	return rs, nil
}

func (r *repository) GetRuleSetByID(ctx context.Context, id int64) (*RuleSet, error) {
	query := `
		SELECT id, code, name, algorithm_code, rule_type, target_object, consecutive_count, current_version, status, created_at, updated_at
		FROM rule_set WHERE id = $1`
	rs := &RuleSet{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&rs.ID, &rs.Code, &rs.Name, &rs.AlgorithmCode, &rs.RuleType, &rs.TargetObject, &rs.ConsecutiveCount, &rs.CurrentVersion,
		&rs.Status, &rs.CreatedAt, &rs.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("规则集不存在: %d", id)
		}
		return nil, fmt.Errorf("查询规则集失败: %w", err)
	}
	return rs, nil
}

func (r *repository) ListRuleSets(ctx context.Context, algorithmCode, status string, page, pageSize int) ([]*RuleSet, int64, error) {
	baseWhere := "WHERE 1=1"
	args := []interface{}{}
	argIdx := 1

	if algorithmCode != "" {
		baseWhere += fmt.Sprintf(" AND algorithm_code = $%d", argIdx)
		args = append(args, algorithmCode)
		argIdx++
	}
	if status != "" {
		baseWhere += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, status)
		argIdx++
	}

	// 查询总数
	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM rule_set %s", baseWhere)
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("查询规则集总数失败: %w", err)
	}

	// 查询列表
	offset := (page - 1) * pageSize
	listQuery := fmt.Sprintf(`
		SELECT id, code, name, algorithm_code, rule_type, target_object, consecutive_count, current_version, status, created_at, updated_at
		FROM rule_set %s ORDER BY updated_at DESC LIMIT $%d OFFSET $%d`,
		baseWhere, argIdx, argIdx+1)
	args = append(args, pageSize, offset)

	rows, err := r.db.QueryContext(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("查询规则集列表失败: %w", err)
	}
	defer rows.Close()

	var list []*RuleSet
	for rows.Next() {
		rs := &RuleSet{}
		if err := rows.Scan(&rs.ID, &rs.Code, &rs.Name, &rs.AlgorithmCode, &rs.RuleType, &rs.TargetObject, &rs.ConsecutiveCount, &rs.CurrentVersion,
			&rs.Status, &rs.CreatedAt, &rs.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("扫描规则集失败: %w", err)
		}
		list = append(list, rs)
	}
	return list, total, nil
}

func (r *repository) UpdateRuleSet(ctx context.Context, rs *RuleSet) error {
	query := `UPDATE rule_set SET name=$1, algorithm_code=$2, rule_type=$3, target_object=$4, consecutive_count=$5, status=$6, updated_at=$7 WHERE id=$8`
	_, err := r.db.ExecContext(ctx, query, rs.Name, rs.AlgorithmCode, rs.RuleType, rs.TargetObject, rs.ConsecutiveCount, rs.Status, time.Now(), rs.ID)
	if err != nil {
		return fmt.Errorf("更新规则集失败: %w", err)
	}
	return nil
}

func (r *repository) UpdateRuleSetStatus(ctx context.Context, code string, status RuleSetStatus) error {
	query := `UPDATE rule_set SET status=$1, updated_at=$2 WHERE code=$3`
	_, err := r.db.ExecContext(ctx, query, status, time.Now(), code)
	if err != nil {
		return fmt.Errorf("更新规则集状态失败: %w", err)
	}
	return nil
}

func (r *repository) DeleteRuleSet(ctx context.Context, code string) error {
	// 先删除关联的规则版本
	rs, err := r.GetRuleSetByCode(ctx, code)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, `DELETE FROM rule_version WHERE rule_set_id=$1`, rs.ID)
	if err != nil {
		return fmt.Errorf("删除规则版本失败: %w", err)
	}
	_, err = r.db.ExecContext(ctx, `DELETE FROM rule_set WHERE code=$1`, code)
	if err != nil {
		return fmt.Errorf("删除规则集失败: %w", err)
	}
	return nil
}

func (r *repository) UpdateRuleSetCurrentVersion(ctx context.Context, code string, version int64) error {
	query := `UPDATE rule_set SET current_version=$1, updated_at=$2 WHERE code=$3`
	_, err := r.db.ExecContext(ctx, query, version, time.Now(), code)
	if err != nil {
		return fmt.Errorf("更新规则集当前版本失败: %w", err)
	}
	return nil
}

// ==================== 规则版本 ====================

func (r *repository) CreateRuleVersion(ctx context.Context, rv *RuleVersion) (int64, error) {
	query := `
		INSERT INTO rule_version (rule_set_id, version, definition, generated_js, checksum, status, created_by, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id`
	now := time.Now()
	err := r.db.QueryRowContext(ctx, query,
		rv.RuleSetID, rv.Version, rv.Definition, rv.GeneratedJS, rv.Checksum, rv.Status, rv.CreatedBy, now,
	).Scan(&rv.ID)
	if err != nil {
		return 0, fmt.Errorf("创建规则版本失败: %w", err)
	}
	return rv.ID, nil
}

func (r *repository) GetRuleVersion(ctx context.Context, ruleSetID, version int64) (*RuleVersion, error) {
	query := `
		SELECT id, rule_set_id, version, definition, generated_js, checksum, status, created_by, created_at
		FROM rule_version WHERE rule_set_id=$1 AND version=$2`
	rv := &RuleVersion{}
	err := r.db.QueryRowContext(ctx, query, ruleSetID, version).Scan(
		&rv.ID, &rv.RuleSetID, &rv.Version, &rv.Definition, &rv.GeneratedJS,
		&rv.Checksum, &rv.Status, &rv.CreatedBy, &rv.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("规则版本不存在: ruleSetID=%d, version=%d", ruleSetID, version)
		}
		return nil, fmt.Errorf("查询规则版本失败: %w", err)
	}
	return rv, nil
}

func (r *repository) GetLatestRuleVersion(ctx context.Context, ruleSetID int64) (*RuleVersion, error) {
	query := `
		SELECT id, rule_set_id, version, definition, generated_js, checksum, status, created_by, created_at
		FROM rule_version WHERE rule_set_id=$1 ORDER BY version DESC LIMIT 1`
	rv := &RuleVersion{}
	err := r.db.QueryRowContext(ctx, query, ruleSetID).Scan(
		&rv.ID, &rv.RuleSetID, &rv.Version, &rv.Definition, &rv.GeneratedJS,
		&rv.Checksum, &rv.Status, &rv.CreatedBy, &rv.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("规则版本不存在: ruleSetID=%d", ruleSetID)
		}
		return nil, fmt.Errorf("查询最新规则版本失败: %w", err)
	}
	return rv, nil
}

func (r *repository) GetPublishedRuleVersion(ctx context.Context, ruleSetID int64) (*RuleVersion, error) {
	query := `
		SELECT id, rule_set_id, version, definition, generated_js, checksum, status, created_by, created_at
		FROM rule_version WHERE rule_set_id=$1 AND status='PUBLISHED' ORDER BY version DESC LIMIT 1`
	rv := &RuleVersion{}
	err := r.db.QueryRowContext(ctx, query, ruleSetID).Scan(
		&rv.ID, &rv.RuleSetID, &rv.Version, &rv.Definition, &rv.GeneratedJS,
		&rv.Checksum, &rv.Status, &rv.CreatedBy, &rv.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("已发布规则版本不存在: ruleSetID=%d", ruleSetID)
		}
		return nil, fmt.Errorf("查询已发布规则版本失败: %w", err)
	}
	return rv, nil
}

func (r *repository) ListRuleVersions(ctx context.Context, ruleSetID int64, page, pageSize int) ([]*RuleVersion, int64, error) {
	var total int64
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM rule_version WHERE rule_set_id=$1", ruleSetID).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("查询规则版本总数失败: %w", err)
	}

	offset := (page - 1) * pageSize
	query := `
		SELECT id, rule_set_id, version, definition, generated_js, checksum, status, created_by, created_at
		FROM rule_version WHERE rule_set_id=$1 ORDER BY version DESC LIMIT $2 OFFSET $3`
	rows, err := r.db.QueryContext(ctx, query, ruleSetID, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("查询规则版本列表失败: %w", err)
	}
	defer rows.Close()

	var list []*RuleVersion
	for rows.Next() {
		rv := &RuleVersion{}
		if err := rows.Scan(&rv.ID, &rv.RuleSetID, &rv.Version, &rv.Definition, &rv.GeneratedJS,
			&rv.Checksum, &rv.Status, &rv.CreatedBy, &rv.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("扫描规则版本失败: %w", err)
		}
		list = append(list, rv)
	}
	return list, total, nil
}

func (r *repository) UpdateRuleVersionStatus(ctx context.Context, id int64, status RuleVersionStatus) error {
	query := `UPDATE rule_version SET status=$1 WHERE id=$2`
	_, err := r.db.ExecContext(ctx, query, status, id)
	if err != nil {
		return fmt.Errorf("更新规则版本状态失败: %w", err)
	}
	return nil
}

func (r *repository) DeleteRuleVersion(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM rule_version WHERE id=$1`, id)
	if err != nil {
		return fmt.Errorf("删除规则版本失败: %w", err)
	}
	return nil
}

func (r *repository) GetMaxVersion(ctx context.Context, ruleSetID int64) (int64, error) {
	var maxVersion sql.NullInt64
	err := r.db.QueryRowContext(ctx, "SELECT MAX(version) FROM rule_version WHERE rule_set_id=$1", ruleSetID).Scan(&maxVersion)
	if err != nil {
		return 0, fmt.Errorf("查询最大版本号失败: %w", err)
	}
	if !maxVersion.Valid {
		return 0, nil
	}
	return maxVersion.Int64, nil
}

func (r *repository) ListPublishedRuleSets(ctx context.Context) ([]*RuleSet, error) {
	query := `
		SELECT id, code, name, algorithm_code, rule_type, target_object, consecutive_count, current_version, status, created_at, updated_at
		FROM rule_set WHERE status='ENABLED' AND current_version > 0`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("查询已启用规则集失败: %w", err)
	}
	defer rows.Close()

	var list []*RuleSet
	for rows.Next() {
		rs := &RuleSet{}
		if err := rows.Scan(&rs.ID, &rs.Code, &rs.Name, &rs.AlgorithmCode, &rs.RuleType, &rs.TargetObject, &rs.ConsecutiveCount, &rs.CurrentVersion,
			&rs.Status, &rs.CreatedAt, &rs.UpdatedAt); err != nil {
			return nil, fmt.Errorf("扫描规则集失败: %w", err)
		}
		list = append(list, rs)
	}
	return list, nil
}

// GetLatestDefinitions 批量获取规则集的最新规则定义
func (r *repository) GetLatestDefinitions(ctx context.Context, ruleSetIDs []int64) (map[int64]string, error) {
	if len(ruleSetIDs) == 0 {
		return map[int64]string{}, nil
	}

	// 为每个规则集获取最新版本的 definition
	placeholders := make([]string, len(ruleSetIDs))
	args := make([]interface{}, len(ruleSetIDs))
	for i, id := range ruleSetIDs {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}

	// 使用 DISTINCT ON 获取每个 rule_set_id 的最新版本
	query := fmt.Sprintf(`
		SELECT DISTINCT ON (rule_set_id) rule_set_id, definition
		FROM rule_version
		WHERE rule_set_id IN (%s)
		ORDER BY rule_set_id, version DESC`, strings.Join(placeholders, ","))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("批量查询规则定义失败: %w", err)
	}
	defer rows.Close()

	result := make(map[int64]string, len(ruleSetIDs))
	for rows.Next() {
		var ruleSetID int64
		var definition string
		if err := rows.Scan(&ruleSetID, &definition); err != nil {
			return nil, fmt.Errorf("扫描规则定义失败: %w", err)
		}
		result[ruleSetID] = definition
	}
	return result, nil
}

// GetVersionCounts 批量获取规则集的版本数量
func (r *repository) GetVersionCounts(ctx context.Context, ruleSetIDs []int64) (map[int64]int64, error) {
	if len(ruleSetIDs) == 0 {
		return map[int64]int64{}, nil
	}

	placeholders := make([]string, len(ruleSetIDs))
	args := make([]interface{}, len(ruleSetIDs))
	for i, id := range ruleSetIDs {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}

	query := fmt.Sprintf(`
		SELECT rule_set_id, COUNT(*) FROM rule_version
		WHERE rule_set_id IN (%s) GROUP BY rule_set_id`, strings.Join(placeholders, ","))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("批量查询版本数量失败: %w", err)
	}
	defer rows.Close()

	result := make(map[int64]int64, len(ruleSetIDs))
	for rows.Next() {
		var ruleSetID, count int64
		if err := rows.Scan(&ruleSetID, &count); err != nil {
			return nil, fmt.Errorf("扫描版本数量失败: %w", err)
		}
		result[ruleSetID] = count
	}
	return result, nil
}

// ==================== 条件组合 ====================

func (r *repository) CreateConditionGroup(ctx context.Context, cg *ConditionGroup) (int64, error) {
	query := `
		INSERT INTO condition_group (code, name, rule_type, target_object, expression, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id`
	now := time.Now()
	err := r.db.QueryRowContext(ctx, query,
		cg.Code, cg.Name, cg.RuleType, cg.TargetObject, cg.Expression, cg.Status, now, now,
	).Scan(&cg.ID)
	if err != nil {
		return 0, fmt.Errorf("创建条件组合失败: %w", err)
	}
	return cg.ID, nil
}

func (r *repository) GetConditionGroupByCode(ctx context.Context, code string) (*ConditionGroup, error) {
	query := `
		SELECT id, code, name, rule_type, target_object, expression, status, created_at, updated_at
		FROM condition_group WHERE code = $1`
	cg := &ConditionGroup{}
	err := r.db.QueryRowContext(ctx, query, code).Scan(
		&cg.ID, &cg.Code, &cg.Name, &cg.RuleType, &cg.TargetObject, &cg.Expression,
		&cg.Status, &cg.CreatedAt, &cg.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("条件组合不存在: %s", code)
		}
		return nil, fmt.Errorf("查询条件组合失败: %w", err)
	}
	return cg, nil
}

func (r *repository) ListConditionGroups(ctx context.Context, status string, page, pageSize int) ([]*ConditionGroup, int64, error) {
	baseWhere := "WHERE 1=1"
	args := []interface{}{}
	argIdx := 1

	if status != "" {
		baseWhere += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, status)
		argIdx++
	}

	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM condition_group %s", baseWhere)
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("查询条件组合总数失败: %w", err)
	}

	offset := (page - 1) * pageSize
	listQuery := fmt.Sprintf(`
		SELECT id, code, name, rule_type, target_object, expression, status, created_at, updated_at
		FROM condition_group %s ORDER BY updated_at DESC LIMIT $%d OFFSET $%d`,
		baseWhere, argIdx, argIdx+1)
	args = append(args, pageSize, offset)

	rows, err := r.db.QueryContext(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("查询条件组合列表失败: %w", err)
	}
	defer rows.Close()

	var list []*ConditionGroup
	for rows.Next() {
		cg := &ConditionGroup{}
		if err := rows.Scan(&cg.ID, &cg.Code, &cg.Name, &cg.RuleType, &cg.TargetObject, &cg.Expression,
			&cg.Status, &cg.CreatedAt, &cg.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("扫描条件组合失败: %w", err)
		}
		list = append(list, cg)
	}
	return list, total, nil
}

func (r *repository) UpdateConditionGroup(ctx context.Context, cg *ConditionGroup) error {
	query := `UPDATE condition_group SET name=$1, rule_type=$2, target_object=$3, expression=$4, status=$5, updated_at=$6 WHERE id=$7`
	_, err := r.db.ExecContext(ctx, query, cg.Name, cg.RuleType, cg.TargetObject, cg.Expression, cg.Status, time.Now(), cg.ID)
	if err != nil {
		return fmt.Errorf("更新条件组合失败: %w", err)
	}
	return nil
}

func (r *repository) UpdateConditionGroupStatus(ctx context.Context, code string, status string) error {
	query := `UPDATE condition_group SET status=$1, updated_at=$2 WHERE code=$3`
	_, err := r.db.ExecContext(ctx, query, status, time.Now(), code)
	if err != nil {
		return fmt.Errorf("更新条件组合状态失败: %w", err)
	}
	return nil
}

func (r *repository) DeleteConditionGroup(ctx context.Context, code string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM condition_group WHERE code=$1`, code)
	if err != nil {
		return fmt.Errorf("删除条件组合失败: %w", err)
	}
	return nil
}

func (r *repository) ListPublishedConditionGroups(ctx context.Context) ([]*ConditionGroup, error) {
	query := `
		SELECT id, code, name, rule_type, target_object, expression, status, created_at, updated_at
		FROM condition_group WHERE status='ENABLED'`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("查询已启用条件组合失败: %w", err)
	}
	defer rows.Close()

	var list []*ConditionGroup
	for rows.Next() {
		cg := &ConditionGroup{}
		if err := rows.Scan(&cg.ID, &cg.Code, &cg.Name, &cg.RuleType, &cg.TargetObject, &cg.Expression,
			&cg.Status, &cg.CreatedAt, &cg.UpdatedAt); err != nil {
			return nil, fmt.Errorf("扫描条件组合失败: %w", err)
		}
		list = append(list, cg)
	}
	return list, nil
}
