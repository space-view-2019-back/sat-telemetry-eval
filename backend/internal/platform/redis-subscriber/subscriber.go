package redissubscriber

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/go-redis/redis/v8"
	"sat-telemetry-eval/backend/internal/platform/database"
	"sat-telemetry-eval/backend/internal/platform/remotepush"
	ws "sat-telemetry-eval/backend/internal/platform/websocket"
)

// Topic pattern constants (对应 Java RedisTelemetryTopicRegistrar)
// These are patterns for psubscribe - use {serialNum} as wildcard
const (
	TopicTmParam        = "MTP:TM:TM_PARAM:%s:ALL:*"                    // 遥测参数
	TopicSendCommand    = "MTP:MTP_SEND_COMMAND:%s"                      // 发送指令
	TopicCommandCack    = "MTP:MTP_COMMAND_CACK:%s"                      // 指令确认
	TopicJudgeResult    = "MTP:MTP_JUDGE_RESULT:%s:*"                    // 判读结果
	TopicTmFrame        = "MTP:TM:TM_FRAME:%s"                           // 遥测帧
	TopicTmPackage      = "MTP:TM:TM_PACKAGE:%s:*"                       // 遥测包
	TopicFrameJumpAlert = "MTP:TM:TM_FRAME:%s:FRAME_JUMP_ALERT"         // 帧中断报警
)

// Subscriber 订阅 Redis Pub/Sub 通道并将消息分发到 WebSocket Hub
type Subscriber struct {
	client  *redis.Client
	hub     *ws.Hub
	handler *Handler
	pusher  *remotepush.Pusher
	ctx     context.Context
}

// NewSubscriber 创建 Subscriber 实例
func NewSubscriber(client *redis.Client, hub *ws.Hub) *Subscriber {
	return &Subscriber{
		client:  client,
		hub:     hub,
		handler: NewHandler(hub),
		ctx:     context.Background(),
	}
}

// InitFrameCache 初始化帧数据解析缓存（对应 Java RunAtStart 中的 satCodeMap 初始化）
// 必须在 SubscribeSatellites 之前调用
func (s *Subscriber) InitFrameCache(manager *database.DataSourceManager, satellites []SatelliteInfo) {
	fc := NewFrameCache(manager)
	fc.InitSatCodeMap(satellites)
	s.handler.SetFrameCache(fc)
	log.Printf("[Redis] FrameCache 已初始化，卫星数量: %d", len(satellites))
}

// InitParamDecoder 初始化参数解码器
// 必须在 SubscribeSatellites 之前调用
func (s *Subscriber) InitParamDecoder(manager *database.DataSourceManager) error {
	pd := NewParamDecoder(manager)
	if err := pd.InitStyleCodeMapFromDB(); err != nil {
		return fmt.Errorf("初始化 ParamDecoder 失败: %w", err)
	}
	s.handler.SetParamDecoder(pd)
	log.Printf("[Redis] ParamDecoder 已初始化")
	return nil
}

// SetRemotePush 挂载遥测数据远程推送入口
// pusher 为统一推送入口，satellites 提供 序列号 → 卫星编码 映射（用于填充目标接口 satelliteCode）
func (s *Subscriber) SetRemotePush(pusher *remotepush.Pusher, satellites []SatelliteInfo) {
	if pusher == nil {
		return
	}
	codes := make(map[string]string, len(satellites))
	for _, sat := range satellites {
		if sat.SerialNum > 0 && sat.Code != "" {
			codes[fmt.Sprintf("%d", sat.SerialNum)] = sat.Code
		}
	}
	pusher.SetSatelliteCodes(codes)

	// 帧计数（seq）解算：复用 FrameCache 的 satCodeMap + B_CODEC(TM_NUMPOS) 缓存，
	// 与 WebSocket 展示的 frameIdx 完全同源。需在 InitFrameCache 之后调用。
	if s.handler != nil && s.handler.frameCache != nil {
		pusher.SetFrameIdxResolver(s.handler.frameCache.FrameIdx)
	}

	s.pusher = pusher
	log.Printf("[Redis] 遥测远程推送已挂载，卫星编码映射 %d 条", len(codes))
}

// SubscribeAll 订阅指定卫星的所有遥测通道
// serialNum 是 Redis 通道名中使用的卫星序列号
// 该方法启动一个 goroutine 来接收消息
func (s *Subscriber) SubscribeAll(serialNum string) error {
	patterns := []string{
		fmt.Sprintf(TopicTmParam, serialNum),
		fmt.Sprintf(TopicSendCommand, serialNum),
		fmt.Sprintf(TopicCommandCack, serialNum),
		fmt.Sprintf(TopicJudgeResult, serialNum),
		fmt.Sprintf(TopicTmFrame, serialNum),
		fmt.Sprintf(TopicTmPackage, serialNum),
		fmt.Sprintf(TopicFrameJumpAlert, serialNum),
	}

	// 使用 PSubscribe 支持通配符模式匹配
	pubsub := s.client.PSubscribe(s.ctx, patterns...)
	// 验证订阅
	_, err := pubsub.Receive(s.ctx)
	if err != nil {
		return fmt.Errorf("Redis订阅失败: %w", err)
	}

	go s.receiveMessages(pubsub)
	log.Printf("[Redis] 已订阅卫星 %s 的遥测通道", serialNum)
	return nil
}

// SubscribeSatellites 批量订阅多个卫星
func (s *Subscriber) SubscribeSatellites(serialNums []string) error {
	for _, sn := range serialNums {
		if err := s.SubscribeAll(sn); err != nil {
			return err
		}
	}
	return nil
}

func (s *Subscriber) receiveMessages(pubsub *redis.PubSub) {
	ch := pubsub.Channel()
	for msg := range ch {
		s.handleMessage(msg.Channel, msg.Payload)
	}
}

// handleMessage 根据 channel 前缀分发消息
func (s *Subscriber) handleMessage(channel, payload string) {
	log.Printf("[Redis] 收到消息: channel=%s, payload长度=%d", channel, len(payload))

	// 统一入口：解析并异步推送到远程平台（不阻塞后续 WebSocket 广播）
	if s.pusher != nil {
		s.pusher.Submit(channel, payload)
	}

	switch {
	case strings.Contains(channel, "FRAME_JUMP_ALERT"):
		s.handler.handleFrameJumpAlert(channel, payload)
	case strings.Contains(channel, "TM_PARAM"):
		s.handler.handleTmParam(channel, payload)
	case strings.Contains(channel, "TM_FRAME"):
		s.handler.handleTmFrame(channel, payload)
	case strings.Contains(channel, "TM_PACKAGE"):
		s.handler.handleTmPackage(channel, payload)
	case strings.Contains(channel, "MTP_SEND_COMMAND"):
		s.handler.handleCommand(channel, payload)
	case strings.Contains(channel, "MTP_COMMAND_CACK"):
		s.handler.handleCommandCack(channel, payload)
	case strings.Contains(channel, "MTP_JUDGE_RESULT"):
		s.handler.handleJudgeResult(channel, payload)
	default:
		log.Printf("[Redis] 未知channel: %s", channel)
	}
}
