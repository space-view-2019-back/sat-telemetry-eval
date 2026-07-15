package messagecenter

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Repository 消息中心数据访问层接口
type Repository interface {
	// 机器人相关
	CreateRobot(ctx context.Context, robot *DingTalkRobot) (int64, error)
	GetRobotByID(ctx context.Context, id int64) (*DingTalkRobot, error)
	UpdateRobot(ctx context.Context, robot *DingTalkRobot) error
	UpdateRobotStatus(ctx context.Context, id int64, status int) error
	DeleteRobot(ctx context.Context, id int64) error
	ListRobots(ctx context.Context) ([]*DingTalkRobot, error)
	ListEnabledRobots(ctx context.Context) ([]*DingTalkRobot, error)

	// 消息相关
	CreateMessage(ctx context.Context, msg *DingTalkMessage) (int64, error)
	UpdateMessageStatus(ctx context.Context, id int64, status string, errorMsg string, sendAt int64) error
	ListMessages(ctx context.Context, req *MessageListRequest) ([]*DingTalkMessage, int64, error)
}

type repository struct {
	db *sql.DB
}

// NewRepository 创建数据访问层
func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

// --- 机器人相关 ---

func (r *repository) CreateRobot(ctx context.Context, robot *DingTalkRobot) (int64, error) {
	query := `
		INSERT INTO dingtalk_robots (name, webhook_url, sign_key, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`
	now := time.Now().Unix()
	err := r.db.QueryRowContext(ctx, query,
		robot.Name, robot.WebhookURL, robot.SignKey, 1, now, now,
	).Scan(&robot.ID)
	if err != nil {
		return 0, fmt.Errorf("创建机器人失败: %w", err)
	}
	robot.CreatedAt = now
	robot.UpdatedAt = now
	robot.Status = 1
	return robot.ID, nil
}

func (r *repository) GetRobotByID(ctx context.Context, id int64) (*DingTalkRobot, error) {
	query := `
		SELECT id, name, webhook_url, sign_key, status, created_at, updated_at, deleted_at
		FROM dingtalk_robots
		WHERE id = $1 AND deleted_at IS NULL
	`
	robot := &DingTalkRobot{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&robot.ID, &robot.Name, &robot.WebhookURL, &robot.SignKey,
		&robot.Status, &robot.CreatedAt, &robot.UpdatedAt, &robot.DeletedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("查询机器人失败: %w", err)
	}
	return robot, nil
}

func (r *repository) UpdateRobot(ctx context.Context, robot *DingTalkRobot) error {
	query := `
		UPDATE dingtalk_robots
		SET name = $1, webhook_url = $2, sign_key = $3, updated_at = $4
		WHERE id = $5 AND deleted_at IS NULL
	`
	now := time.Now().Unix()
	_, err := r.db.ExecContext(ctx, query,
		robot.Name, robot.WebhookURL, robot.SignKey, now, robot.ID,
	)
	if err != nil {
		return fmt.Errorf("更新机器人失败: %w", err)
	}
	robot.UpdatedAt = now
	return nil
}

func (r *repository) UpdateRobotStatus(ctx context.Context, id int64, status int) error {
	query := `
		UPDATE dingtalk_robots
		SET status = $1, updated_at = $2
		WHERE id = $3 AND deleted_at IS NULL
	`
	now := time.Now().Unix()
	_, err := r.db.ExecContext(ctx, query, status, now, id)
	if err != nil {
		return fmt.Errorf("更新机器人状态失败: %w", err)
	}
	return nil
}

func (r *repository) DeleteRobot(ctx context.Context, id int64) error {
	query := `
		UPDATE dingtalk_robots
		SET deleted_at = $1, updated_at = $2
		WHERE id = $3 AND deleted_at IS NULL
	`
	now := time.Now().Unix()
	_, err := r.db.ExecContext(ctx, query, now, now, id)
	if err != nil {
		return fmt.Errorf("删除机器人失败: %w", err)
	}
	return nil
}

func (r *repository) ListRobots(ctx context.Context) ([]*DingTalkRobot, error) {
	query := `
		SELECT id, name, webhook_url, sign_key, status, created_at, updated_at, deleted_at
		FROM dingtalk_robots
		WHERE deleted_at IS NULL
		ORDER BY created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("查询机器人列表失败: %w", err)
	}
	defer rows.Close()

	robots := []*DingTalkRobot{}
	for rows.Next() {
		robot := &DingTalkRobot{}
		err := rows.Scan(
			&robot.ID, &robot.Name, &robot.WebhookURL, &robot.SignKey,
			&robot.Status, &robot.CreatedAt, &robot.UpdatedAt, &robot.DeletedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("扫描机器人数据失败: %w", err)
		}
		robots = append(robots, robot)
	}
	return robots, nil
}

func (r *repository) ListEnabledRobots(ctx context.Context) ([]*DingTalkRobot, error) {
	query := `
		SELECT id, name, webhook_url, sign_key, status, created_at, updated_at, deleted_at
		FROM dingtalk_robots
		WHERE deleted_at IS NULL AND status = 1
		ORDER BY created_at ASC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("查询启用的机器人列表失败: %w", err)
	}
	defer rows.Close()

	robots := []*DingTalkRobot{}
	for rows.Next() {
		robot := &DingTalkRobot{}
		err := rows.Scan(
			&robot.ID, &robot.Name, &robot.WebhookURL, &robot.SignKey,
			&robot.Status, &robot.CreatedAt, &robot.UpdatedAt, &robot.DeletedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("扫描机器人数据失败: %w", err)
		}
		robots = append(robots, robot)
	}
	return robots, nil
}

// --- 消息相关 ---

func (r *repository) CreateMessage(ctx context.Context, msg *DingTalkMessage) (int64, error) {
	query := `
		INSERT INTO dingtalk_messages (robot_id, title, content, status, created_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`
	now := time.Now().Unix()
	err := r.db.QueryRowContext(ctx, query,
		msg.RobotID, msg.Title, msg.Content, msg.Status, now,
	).Scan(&msg.ID)
	if err != nil {
		return 0, fmt.Errorf("创建消息记录失败: %w", err)
	}
	msg.CreatedAt = now
	return msg.ID, nil
}

func (r *repository) UpdateMessageStatus(ctx context.Context, id int64, status string, errorMsg string, sendAt int64) error {
	query := `
		UPDATE dingtalk_messages
		SET status = $1, error_message = $2, send_at = $3
		WHERE id = $4
	`
	_, err := r.db.ExecContext(ctx, query, status, errorMsg, sendAt, id)
	if err != nil {
		return fmt.Errorf("更新消息状态失败: %w", err)
	}
	return nil
}

func (r *repository) ListMessages(ctx context.Context, req *MessageListRequest) ([]*DingTalkMessage, int64, error) {
	where := "WHERE 1=1"
	args := []interface{}{}
	argIndex := 1

	if req.RobotID > 0 {
		where += fmt.Sprintf(" AND dm.robot_id = $%d", argIndex)
		args = append(args, req.RobotID)
		argIndex++
	}
	if req.Status != "" {
		where += fmt.Sprintf(" AND dm.status = $%d", argIndex)
		args = append(args, req.Status)
		argIndex++
	}

	// 查询总数
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM dingtalk_messages dm %s
	`, where)
	var total int64
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("查询消息总数失败: %w", err)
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
		SELECT dm.id, dm.robot_id, COALESCE(dr.name, ''), dm.title, dm.content,
		       dm.status, dm.send_at, COALESCE(dm.error_message, ''), dm.created_at
		FROM dingtalk_messages dm
		LEFT JOIN dingtalk_robots dr ON dm.robot_id = dr.id
		%s
		ORDER BY dm.created_at DESC
		LIMIT $%d OFFSET $%d
	`, where, argIndex, argIndex+1)
	args = append(args, pageSize, offset)

	rows, err := r.db.QueryContext(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("查询消息列表失败: %w", err)
	}
	defer rows.Close()

	messages := []*DingTalkMessage{}
	for rows.Next() {
		msg := &DingTalkMessage{}
		err := rows.Scan(
			&msg.ID, &msg.RobotID, &msg.RobotName, &msg.Title, &msg.Content,
			&msg.Status, &msg.SendAt, &msg.ErrorMessage, &msg.CreatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("扫描消息数据失败: %w", err)
		}
		messages = append(messages, msg)
	}
	return messages, total, nil
}
