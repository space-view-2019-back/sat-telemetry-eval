package messagecenter

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
	"sat-telemetry-eval/backend/internal/platform/log"
)

const (
	// Redis 队列 key
	dingtalkQueueKey = "dingtalk:message:queue"
	// Redis 发布订阅通道
	dingtalkChannel = "dingtalk:message:channel"
	// 每个机器人每分钟限流key前缀
	rateLimitKeyPrefix = "dingtalk:ratelimit:"
	// 每个机器人每分钟最大发送数
	maxPerMinute = 15
	// 限流窗口
	rateLimitWindow = 60 * time.Second
)

// QueueManager Redis消息队列管理器
type QueueManager struct {
	redisClient *redis.Client
	sender      *DingTalkSender
	repo        Repository
	ctx         context.Context
	cancel      context.CancelFunc
	mu          sync.Mutex
	running     bool
	// 负载均衡：记录每个机器人上次使用的时间
	robotLastUsed map[int64]int64
	robotIndex    int
}

// NewQueueManager 创建队列管理器
func NewQueueManager(redisClient *redis.Client, repo Repository) *QueueManager {
	ctx, cancel := context.WithCancel(context.Background())
	return &QueueManager{
		redisClient:   redisClient,
		sender:        NewDingTalkSender(),
		repo:          repo,
		ctx:           ctx,
		cancel:        cancel,
		robotLastUsed: make(map[int64]int64),
	}
}

// Start 启动队列管理器
func (qm *QueueManager) Start() error {
	qm.mu.Lock()
	if qm.running {
		qm.mu.Unlock()
		return nil
	}
	qm.running = true
	qm.mu.Unlock()

	log.Info("[QueueManager] 启动钉钉消息队列管理器")

	// 启动时加载未发送消息到Redis队列
	go qm.loadPendingMessages()

	// 启动订阅监听器
	go qm.subscribeChannel()

	// 启动队列消费者
	go qm.consumeQueue()

	log.Info("[QueueManager] 钉钉消息队列管理器启动完成")
	return nil
}

// Stop 停止队列管理器
func (qm *QueueManager) Stop() {
	qm.mu.Lock()
	defer qm.mu.Unlock()
	if !qm.running {
		return
	}
	qm.running = false
	qm.cancel()
	log.Info("[QueueManager] 钉钉消息队列管理器已停止")
}

// loadPendingMessages 加载数据库中状态为pending的消息到Redis队列
func (qm *QueueManager) loadPendingMessages() {
	log.Info("[QueueManager] 开始加载未发送消息到Redis队列")

	// 查询所有pending状态的消息（通过数据库直接查询）
	// 使用带超时的context
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 使用原始SQL查询pending消息
	rows, err := qm.repo.(*repository).db.QueryContext(ctx, `
		SELECT dm.id, dm.robot_id, dm.title, dm.content
		FROM dingtalk_messages dm
		WHERE dm.status = 'pending'
		ORDER BY dm.created_at ASC
	`)
	if err != nil {
		log.Error("[QueueManager] 查询未发送消息失败: %v", err)
		return
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var msgID, robotID int64
		var title, content string
		if err := rows.Scan(&msgID, &robotID, &title, &content); err != nil {
			log.Error("[QueueManager] 扫描消息数据失败: %v", err)
			continue
		}

		queueMsg := &QueueMessage{
			MessageID: msgID,
			RobotID:   robotID,
			Title:     title,
			Content:   content,
		}

		msgBytes, _ := json.Marshal(queueMsg)
		err := qm.redisClient.RPush(qm.ctx, dingtalkQueueKey, string(msgBytes)).Err()
		if err != nil {
			log.Error("[QueueManager] 消息加入Redis队列失败: msgID=%d, err=%v", msgID, err)
			continue
		}

		count++
	}

	log.Info("[QueueManager] 加载未发送消息完成, 数量: %d", count)
}

// subscribeChannel 订阅Redis发布通道，接收新消息
func (qm *QueueManager) subscribeChannel() {
	pubsub := qm.redisClient.Subscribe(qm.ctx, dingtalkChannel)
	defer pubsub.Close()

	ch := pubsub.Channel()
	log.Info("[QueueManager] 开始订阅Redis通道: %s", dingtalkChannel)

	for {
		select {
		case <-qm.ctx.Done():
			log.Info("[QueueManager] 订阅监听已停止")
			return
		case msg, ok := <-ch:
			if !ok {
				log.Warn("[QueueManager] 订阅通道已关闭，尝试重新订阅")
				time.Sleep(5 * time.Second)
				pubsub = qm.redisClient.Subscribe(qm.ctx, dingtalkChannel)
				ch = pubsub.Channel()
				continue
			}

			log.Info("[QueueManager] 收到新消息: %s", msg.Payload)

			// 解析消息
			var queueMsg QueueMessage
			if err := json.Unmarshal([]byte(msg.Payload), &queueMsg); err != nil {
				log.Error("[QueueManager] 解析消息失败: %v", err)
				continue
			}

			// 创建数据库记录
			dbMsg := &DingTalkMessage{
				RobotID: queueMsg.RobotID,
				Title:   queueMsg.Title,
				Content: queueMsg.Content,
				Status:  "pending",
			}
			if _, err := qm.repo.CreateMessage(qm.ctx, dbMsg); err != nil {
				log.Error("[QueueManager] 创建消息记录失败: %v", err)
				continue
			}

			// 将数据库ID写入队列消息后重新入队
			queueMsg.MessageID = dbMsg.ID
			updatedPayload, _ := json.Marshal(queueMsg)
			err := qm.redisClient.RPush(qm.ctx, dingtalkQueueKey, string(updatedPayload)).Err()
			if err != nil {
				log.Error("[QueueManager] 消息加入Redis队列失败: %v", err)
			}
		}
	}
}

// consumeQueue 消费Redis队列中的消息
func (qm *QueueManager) consumeQueue() {
	log.Info("[QueueManager] 开始消费消息队列")

	for {
		select {
		case <-qm.ctx.Done():
			log.Info("[QueueManager] 队列消费已停止")
			return
		default:
			// 从队列中取出消息（阻塞式）
			result, err := qm.redisClient.BLPop(qm.ctx, 5*time.Second, dingtalkQueueKey).Result()
			if err != nil {
				if err == redis.Nil {
					// 队列为空，继续等待
					continue
				}
				if qm.ctx.Err() != nil {
					return
				}
				log.Error("[QueueManager] 从队列取消息失败: %v", err)
				time.Sleep(1 * time.Second)
				continue
			}

			// result[0]是key，result[1]是值
			if len(result) < 2 {
				continue
			}

			var queueMsg QueueMessage
			if err := json.Unmarshal([]byte(result[1]), &queueMsg); err != nil {
				log.Error("[QueueManager] 解析队列消息失败: %v", err)
				continue
			}

			// 发送消息
			qm.sendWithRateLimit(queueMsg)
		}
	}
}

// sendWithRateLimit 带限流发送消息
func (qm *QueueManager) sendWithRateLimit(msg QueueMessage) {
	// 检查机器人是否存在且启用
	robot, _ := qm.repo.GetRobotByID(qm.ctx, msg.RobotID)
	if robot == nil || robot.Status != 1 {
		log.Warn("[QueueManager] 机器人不存在或已禁用: robotID=%d", msg.RobotID)
		// 删除该消息的数据库记录（调用repo的方法处理）
		return
	}

	// 限流检查
	rateLimitKey := fmt.Sprintf("%s%d", rateLimitKeyPrefix, msg.RobotID)
	currentCount, err := qm.redisClient.Get(qm.ctx, rateLimitKey).Int()
	if err != nil && err != redis.Nil {
		log.Error("[QueueManager] 检查限流失败: %v", err)
	}

	if currentCount >= maxPerMinute {
		// 超过限流，将消息重新放回队列末尾等待下一分钟
		log.Info("[QueueManager] 机器人限流: robotID=%d, 当前计数=%d, 等待下一分钟", msg.RobotID, currentCount)
		msgBytes, _ := json.Marshal(msg)
		qm.redisClient.RPush(qm.ctx, dingtalkQueueKey, string(msgBytes))

		// 检查限流key的TTL，等待到下一分钟窗口
		ttl, _ := qm.redisClient.TTL(qm.ctx, rateLimitKey).Result()
		if ttl <= 0 || ttl > rateLimitWindow {
			ttl = rateLimitWindow
		}
		time.Sleep(ttl + 100*time.Millisecond)
		return
	}

	// 更新限流计数
	pipe := qm.redisClient.Pipeline()
	pipe.Incr(qm.ctx, rateLimitKey)
	// 获取TTL检查是否需要设置过期时间
	ttl, _ := qm.redisClient.TTL(qm.ctx, rateLimitKey).Result()
	if ttl < 0 {
		pipe.Expire(qm.ctx, rateLimitKey, rateLimitWindow)
	}
	_, err = pipe.Exec(qm.ctx)
	if err != nil {
		log.Error("[QueueManager] 更新限流计数失败: %v", err)
	}

	// 发送消息
	now := time.Now().Unix()
	log.Info("[QueueManager] 发送消息: robotID=%d, title=%s", msg.RobotID, msg.Title)

	sendErr := qm.sender.SendTextMessage(robot.WebhookURL, robot.SignKey, msg.Title, msg.Content)
	if sendErr != nil {
		log.Error("[QueueManager] 发送消息失败: robotID=%d, err=%v", msg.RobotID, sendErr)
		// 更新消息状态为失败
		qm.repo.UpdateMessageStatus(qm.ctx, msg.MessageID, "failed", sendErr.Error(), now)
		return
	}

	// 更新消息状态为已发送
	qm.repo.UpdateMessageStatus(qm.ctx, msg.MessageID, "sent", "", now)
	log.Info("[QueueManager] 发送消息成功: robotID=%d, title=%s", msg.RobotID, msg.Title)
}

// PublishMessage 发布消息到Redis通道（供其他模块调用）
func (qm *QueueManager) PublishMessage(msg *QueueMessage) error {
	msgBytes, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化消息失败: %w", err)
	}

	err = qm.redisClient.Publish(qm.ctx, dingtalkChannel, string(msgBytes)).Err()
	if err != nil {
		return fmt.Errorf("发布消息失败: %w", err)
	}

	log.Info("[QueueManager] 消息已发布到Redis: robotID=%d, title=%s", msg.RobotID, msg.Title)
	return nil
}

// PublishMessageDirect 直接入队（同时发布到Pub/Sub通道和RPush到队列）
func (qm *QueueManager) PublishMessageDirect(msg *QueueMessage) error {
	msgBytes, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化消息失败: %w", err)
	}

	// 直接RPush到队列
	err = qm.redisClient.RPush(qm.ctx, dingtalkQueueKey, string(msgBytes)).Err()
	if err != nil {
		return fmt.Errorf("消息入队失败: %w", err)
	}

	log.Info("[QueueManager] 消息已直接入队: robotID=%d, title=%s", msg.RobotID, msg.Title)
	return nil
}

// GetAvailableRobot 根据闲置状态选择可用机器人
// 检查每个机器人的 Redis 限流计数，返回当前可用配额最多的机器人
func (qm *QueueManager) GetAvailableRobot() (*DingTalkRobot, error) {
	robots, err := qm.repo.ListEnabledRobots(qm.ctx)
	if err != nil {
		return nil, fmt.Errorf("获取机器人列表失败: %w", err)
	}
	if len(robots) == 0 {
		return nil, fmt.Errorf("没有启用的机器人")
	}

	// 查询所有机器人的当前限流计数，选择可用配额最多的
	var bestRobot *DingTalkRobot
	bestCount := -1

	for _, robot := range robots {
		rateLimitKey := fmt.Sprintf("%s%d", rateLimitKeyPrefix, robot.ID)
		count, err := qm.redisClient.Get(qm.ctx, rateLimitKey).Int()
		if err != nil && err != redis.Nil {
			log.Error("[QueueManager] 获取机器人限流计数失败: robotID=%d, err=%v", robot.ID, err)
			continue
		}
		// redis.Nil 表示未设置，当前计数为 0
		if err == redis.Nil {
			count = 0
		}

		if count < maxPerMinute {
			// 该机器人还有可用配额，选择计数最低的（最空闲）
			if bestRobot == nil || count < bestCount {
				bestRobot = robot
				bestCount = count
			}
		}
	}

	if bestRobot == nil {
		log.Warn("[QueueManager] 所有机器人已达到限流上限")
		return nil, fmt.Errorf("所有机器人均已达每分钟%d条上限，请等待下一分钟", maxPerMinute)
	}

	return bestRobot, nil
}

// GetEnabledRobots 获取所有启用的机器人
func (qm *QueueManager) GetEnabledRobots() ([]*DingTalkRobot, error) {
	return qm.repo.ListEnabledRobots(qm.ctx)
}
