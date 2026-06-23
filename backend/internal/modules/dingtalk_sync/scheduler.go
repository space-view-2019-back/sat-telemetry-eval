package dingtalk_sync

import (
	"context"
	"fmt"
	"sync"

	"github.com/robfig/cron/v3"
	"sat-telemetry-eval/backend/internal/platform/log"
)

// Scheduler 定时任务调度器
type Scheduler struct {
	cron    *cron.Cron
	service Service
	mu      sync.Mutex
	running bool
}

// NewScheduler 创建定时任务调度器
func NewScheduler(service Service) *Scheduler {
	return &Scheduler{
		cron:    cron.New(),
		service: service,
	}
}

// Start 启动定时任务
func (s *Scheduler) Start() {
	log.Info("[Scheduler] 启动定时任务调度器")

	// 每2小时执行一次完整同步
	s.cron.AddFunc("0 */2 * * *", func() {
		s.runSync()
	})

	s.cron.Start()
	log.Info("[Scheduler] 定时任务调度器已启动，每2小时执行一次同步")
}

// Stop 停止定时任务
func (s *Scheduler) Stop() {
	log.Info("[Scheduler] 停止定时任务调度器")
	s.cron.Stop()
}

// runSync 执行同步任务
func (s *Scheduler) runSync() {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		log.Warn("[Scheduler] 同步任务正在运行，跳过本次执行")
		return
	}
	s.running = true
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		s.running = false
		s.mu.Unlock()
	}()

	log.Info("[Scheduler] 开始执行定时同步任务")

	ctx := context.Background()
	ginCtx := &gin.Context{} // 创建一个空的gin.Context用于定时任务

	result, err := s.service.SyncAll(ginCtx)
	if err != nil {
		log.Error("[Scheduler] 同步任务执行失败: %v", err)
		return
	}

	log.Info("[Scheduler] 同步任务执行完成: status=%s, depts=%d/%d, users=%d/%d, deactivated=%d",
		result.Status, result.SyncedDepartments, result.TotalDepartments,
		result.SyncedUsers, result.TotalUsers, result.DeactivatedUsers)
}

// IsRunning 检查是否正在运行
func (s *Scheduler) IsRunning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}

// TriggerSync 手动触发同步
func (s *Scheduler) TriggerSync() (*SyncLog, error) {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return nil, fmt.Errorf("同步任务正在运行中")
	}
	s.mu.Unlock()

	log.Info("[Scheduler] 手动触发同步任务")
	ginCtx := &gin.Context{}
	return s.service.SyncAll(ginCtx)
}
