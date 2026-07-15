package messagecenter

// DingTalkRobot 钉钉机器人模型
type DingTalkRobot struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	WebhookURL string `json:"webhook_url"`
	SignKey   string `json:"sign_key"`
	Status    int    `json:"status"` // 1:启用 0:禁用
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
	DeletedAt *int64 `json:"deleted_at,omitempty"`
}

// DingTalkMessage 钉钉消息模型
type DingTalkMessage struct {
	ID           int64  `json:"id"`
	RobotID      int64  `json:"robot_id"`
	RobotName    string `json:"robot_name,omitempty"`
	Title        string `json:"title"`
	Content      string `json:"content"`
	Status       string `json:"status"` // pending/sending/sent/failed
	SendAt       *int64 `json:"send_at,omitempty"`
	ErrorMessage string `json:"error_message,omitempty"`
	CreatedAt    int64  `json:"created_at"`
}

// --- 请求 DTO ---

// CreateRobotRequest 创建机器人请求
type CreateRobotRequest struct {
	Name      string `json:"name" binding:"required"`
	WebhookURL string `json:"webhook_url" binding:"required"`
	SignKey   string `json:"sign_key" binding:"required"`
}

// UpdateRobotRequest 更新机器人请求
type UpdateRobotRequest struct {
	Name      string `json:"name" binding:"required"`
	WebhookURL string `json:"webhook_url" binding:"required"`
	SignKey   string `json:"sign_key" binding:"required"`
}

// UpdateRobotStatusRequest 更新机器人状态请求
type UpdateRobotStatusRequest struct {
	Status int `json:"status" binding:"oneof=0 1"`
}

// TestRobotRequest 测试机器人请求
type TestRobotRequest struct {
	RobotID int64 `json:"robot_id" binding:"required"`
}

// MessageListRequest 消息列表请求
type MessageListRequest struct {
	RobotID int64  `form:"robot_id"`
	Status  string `form:"status"`
	Page    int    `form:"page"`
	PageSize int   `form:"page_size"`
}

// MessageListResponse 消息列表响应
type MessageListResponse struct {
	List  []*DingTalkMessage `json:"list"`
	Total int64              `json:"total"`
	Page  int                `json:"page"`
	Limit int                `json:"limit"`
}

// QueueMessage 队列消息结构
type QueueMessage struct {
	MessageID int64  `json:"message_id"`
	RobotID   int64  `json:"robot_id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
}

// BulkSimulateResponse 批量模拟响应
type BulkSimulateResponse struct {
	Total       int    `json:"total"`
	QueuedCount int    `json:"queued_count"`
	Message     string `json:"message"`
}
