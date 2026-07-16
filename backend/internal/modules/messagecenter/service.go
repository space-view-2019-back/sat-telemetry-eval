package messagecenter

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"sat-telemetry-eval/backend/internal/platform/log"
)

// Service 消息中心业务逻辑层接口
type Service interface {
	// 机器人管理
	CreateRobot(ctx context.Context, req *CreateRobotRequest) (*DingTalkRobot, error)
	UpdateRobot(ctx context.Context, id int64, req *UpdateRobotRequest) (*DingTalkRobot, error)
	UpdateRobotStatus(ctx context.Context, id int64, req *UpdateRobotStatusRequest) error
	DeleteRobot(ctx context.Context, id int64) error
	ListRobots(ctx context.Context) ([]*DingTalkRobot, error)
	GetRobot(ctx context.Context, id int64) (*DingTalkRobot, error)

	// 测试发送
	TestRobot(ctx context.Context, robotID int64) error

	// 消息历史
	ListMessages(ctx context.Context, req *MessageListRequest) (*MessageListResponse, error)

	// 批量模拟发送
	BulkSimulate(ctx context.Context, count int) (*BulkSimulateResponse, error)
}

type service struct {
	repo  Repository
	queue *QueueManager
}

// NewService 创建业务逻辑层
func NewService(repo Repository, queue *QueueManager) Service {
	return &service{
		repo:  repo,
		queue: queue,
	}
}

// CreateRobot 创建机器人
func (s *service) CreateRobot(ctx context.Context, req *CreateRobotRequest) (*DingTalkRobot, error) {
	robot := &DingTalkRobot{
		Name:      req.Name,
		WebhookURL: req.WebhookURL,
		SignKey:   req.SignKey,
	}

	id, err := s.repo.CreateRobot(ctx, robot)
	if err != nil {
		return nil, err
	}
	robot.ID = id

	log.Info("[MessageCenter] 创建机器人成功: id=%d, name=%s", id, robot.Name)
	return robot, nil
}

// UpdateRobot 更新机器人
func (s *service) UpdateRobot(ctx context.Context, id int64, req *UpdateRobotRequest) (*DingTalkRobot, error) {
	robot, err := s.repo.GetRobotByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if robot == nil {
		return nil, fmt.Errorf("机器人不存在")
	}

	robot.Name = req.Name
	robot.WebhookURL = req.WebhookURL
	robot.SignKey = req.SignKey

	if err := s.repo.UpdateRobot(ctx, robot); err != nil {
		return nil, err
	}

	log.Info("[MessageCenter] 更新机器人成功: id=%d, name=%s", id, robot.Name)
	return robot, nil
}

// UpdateRobotStatus 更新机器人状态
func (s *service) UpdateRobotStatus(ctx context.Context, id int64, req *UpdateRobotStatusRequest) error {
	robot, err := s.repo.GetRobotByID(ctx, id)
	if err != nil {
		return err
	}
	if robot == nil {
		return fmt.Errorf("机器人不存在")
	}

	if err := s.repo.UpdateRobotStatus(ctx, id, req.Status); err != nil {
		return err
	}

	statusStr := "启用"
	if req.Status == 0 {
		statusStr = "禁用"
	}
	log.Info("[MessageCenter] 机器人状态更新: id=%d, status=%s", id, statusStr)
	return nil
}

// DeleteRobot 删除机器人（软删除）
func (s *service) DeleteRobot(ctx context.Context, id int64) error {
	robot, err := s.repo.GetRobotByID(ctx, id)
	if err != nil {
		return err
	}
	if robot == nil {
		return fmt.Errorf("机器人不存在")
	}

	if err := s.repo.DeleteRobot(ctx, id); err != nil {
		return err
	}

	log.Info("[MessageCenter] 删除机器人成功: id=%d, name=%s", id, robot.Name)
	return nil
}

// ListRobots 获取机器人列表
func (s *service) ListRobots(ctx context.Context) ([]*DingTalkRobot, error) {
	return s.repo.ListRobots(ctx)
}

// GetRobot 获取单个机器人
func (s *service) GetRobot(ctx context.Context, id int64) (*DingTalkRobot, error) {
	robot, err := s.repo.GetRobotByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if robot == nil {
		return nil, fmt.Errorf("机器人不存在")
	}
	return robot, nil
}

// TestRobot 测试发送消息
func (s *service) TestRobot(ctx context.Context, robotID int64) error {
	robot, err := s.repo.GetRobotByID(ctx, robotID)
	if err != nil {
		return err
	}
	if robot == nil {
		return fmt.Errorf("机器人不存在")
	}

	sender := NewDingTalkSender()
	now := time.Now().Format("2006-01-02 15:04:05")
	testTitle := "测试消息"
	testContent := fmt.Sprintf("这是一条来自卫星遥测数据评估系统的测试消息，发送时间: %s", now)

	if err := sender.SendTextMessage(robot.WebhookURL, robot.SignKey, testTitle, testContent); err != nil {
		log.Error("[MessageCenter] 测试发送失败: robotID=%d, err=%v", robotID, err)
		return fmt.Errorf("测试发送失败: %w", err)
	}

	// 记录测试消息
	msg := &DingTalkMessage{
		RobotID: robotID,
		Title:   testTitle,
		Content: testContent,
		Status:  "sent",
	}
	sendAt := time.Now().Unix()
	msg.SendAt = &sendAt
	s.repo.CreateMessage(ctx, msg)

	log.Info("[MessageCenter] 测试发送成功: robotID=%d", robotID)
	return nil
}

// ListMessages 获取消息历史
func (s *service) ListMessages(ctx context.Context, req *MessageListRequest) (*MessageListResponse, error) {
	messages, total, err := s.repo.ListMessages(ctx, req)
	if err != nil {
		return nil, err
	}

	return &MessageListResponse{
		List:  messages,
		Total: total,
		Page:  req.Page,
		Limit: req.PageSize,
	}, nil
}

// BulkSimulate 批量模拟发送消息
func (s *service) BulkSimulate(ctx context.Context, count int) (*BulkSimulateResponse, error) {
	if count <= 0 || count > 1000 {
		return nil, fmt.Errorf("模拟数量必须在1-1000之间")
	}

	// 获取所有启用的机器人
	robots, err := s.repo.ListEnabledRobots(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取机器人列表失败: %w", err)
	}

	if len(robots) == 0 {
		return nil, fmt.Errorf("没有启用的机器人，请先配置并启用机器人")
	}

	log.Info("[MessageCenter] 开始批量模拟发送: count=%d, robots=%d", count, len(robots))

	queuedCount := 0
	for i := 1; i <= count; i++ {
		// 根据机器人闲置状态选择：取当前Redis限流计数最低的机器人
		robot, err := s.queue.GetAvailableRobot()
		if err != nil {
			log.Warn("[MessageCenter] 无可用机器人，第%d条及之后的消息跳过: %v", i, err)
			break
		}

		title := fmt.Sprintf("模拟消息%d", i)
		content := generateRandomContent(50)

		// 创建数据库记录
		msg := &DingTalkMessage{
			RobotID: robot.ID,
			Title:   title,
			Content: content,
			Status:  "pending",
		}
		msgID, err := s.repo.CreateMessage(ctx, msg)
		if err != nil {
			log.Error("[MessageCenter] 创建消息记录失败: %v", err)
			continue
		}

		// 直接入队
		queueMsg := &QueueMessage{
			MessageID: msgID,
			RobotID:   robot.ID,
			Title:     title,
			Content:   content,
		}
		if err := s.queue.PublishMessageDirect(queueMsg); err != nil {
			log.Error("[MessageCenter] 消息入队失败: msgID=%d, err=%v", msgID, err)
			// 更新状态为失败
			s.repo.UpdateMessageStatus(ctx, msgID, "failed", err.Error(), 0)
			continue
		}

		queuedCount++

		// 每10条打印一次日志
		if i%50 == 0 {
			log.Info("[MessageCenter] 批量模拟进度: %d/%d", i, count)
		}
	}

	log.Info("[MessageCenter] 批量模拟发送完成: total=%d, queued=%d", count, queuedCount)

	return &BulkSimulateResponse{
		Total:       count,
		QueuedCount: queuedCount,
		Message:     fmt.Sprintf("已成功将%d条消息加入发送队列，将通过%d个机器人发送", queuedCount, len(robots)),
	}, nil
}

// generateRandomContent 生成随机内容
func generateRandomContent(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*()_+-=[]{}|;:,.<>?/~`"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}
