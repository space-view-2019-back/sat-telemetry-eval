package instructionsync

import (
	"fmt"
	"sync"

	"github.com/robfig/cron/v3"
	"sat-telemetry-eval/backend/internal/platform/log"
)

// Scheduler 卫星指令同步定时任务调度器
type Scheduler struct {
	cron     *cron.Cron
	service  *Service
	cronExpr string
	mu       sync.Mutex
	running  bool
}

// NewScheduler 创建调度器
// cronExpr 默认 "0 */2 * * *"（每2小时）
func NewScheduler(service *Service, cronExpr string) *Scheduler {
	if cronExpr == "" {
		cronExpr = "0 */2 * * *"
	}
	s := &Scheduler{
		cron:     cron.New(),
		service:  service,
		cronExpr: cronExpr,
	}
	s.cron.AddFunc(cronExpr, func() { s.runSync() })
	return s
}

// Start 启动定时任务
func (s *Scheduler) Start() {
	log.Info("[InstructionSync] 启动卫星指令同步调度器, cron=%q", s.cronExpr)
	s.cron.Start()
}

// Stop 停止定时任务
func (s *Scheduler) Stop() {
	log.Info("[InstructionSync] 停止卫星指令同步调度器")
	s.cron.Stop()
}

// runSync 执行同步（互斥防重入）
func (s *Scheduler) runSync() {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		log.Warn("[InstructionSync] 同步任务正在运行，跳过本次执行")
		return
	}
	s.running = true
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		s.running = false
		s.mu.Unlock()
	}()

	log.Info("[InstructionSync] 开始执行卫星指令同步")
	if _, err := s.service.SyncAll(nil); err != nil {
		log.Error("[InstructionSync] 同步失败: %v", err)
		return
	}
	log.Info("[InstructionSync] 卫星指令同步完成")
}

// TriggerSync 手动触发同步
// serialNums 为空时同步全部有效卫星；非空时只同步指定 SATELITE_SERIALNUM 的卫星
func (s *Scheduler) TriggerSync(serialNums []int64) error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return fmt.Errorf("卫星指令同步任务正在运行中")
	}
	s.mu.Unlock()

	if len(serialNums) > 0 {
		log.Info("[InstructionSync] 手动触发卫星指令同步（指定卫星 serialNums=%v）", serialNums)
	} else {
		log.Info("[InstructionSync] 手动触发卫星指令同步（全部卫星）")
	}
	_, err := s.service.SyncAll(serialNums)
	return err
}

// IsRunning 是否正在运行
func (s *Scheduler) IsRunning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}
