package app

// server.go - 启动服务器
// 负责初始化、启动服务器

import (
	"fmt"
	"strconv"

	"sat-telemetry-eval/backend/internal/platform/config"
	"sat-telemetry-eval/backend/internal/platform/log"
	"sat-telemetry-eval/backend/internal/platform/migrations"
	redissubscriber "sat-telemetry-eval/backend/internal/platform/redis-subscriber"
)

func StartServer() {
	// 执行 PostgreSQL 数据库迁移
	migrations.RunMigrations()

	// 初始化依赖
	deps := InitDependencies()

	// 启动定时任务调度器
	deps.Scheduler.Start()
	defer deps.Scheduler.Stop()

	// 启动每日判读报告定时调度器
	deps.DailyReportScheduler.Start()
	defer deps.DailyReportScheduler.Stop()

	// 启动参数同步定时任务
	if deps.ParamSyncScheduler != nil {
		deps.ParamSyncScheduler.Start()
		defer deps.ParamSyncScheduler.Stop()
	}

	// 启动判读规则同步定时任务（每2小时一次）
	if deps.JudgeRuleSyncScheduler != nil {
		deps.JudgeRuleSyncScheduler.Start()
		defer deps.JudgeRuleSyncScheduler.Stop()
	}

	// 启动卫星指令同步定时任务（每2小时一次）
	if deps.InstructionSyncScheduler != nil {
		deps.InstructionSyncScheduler.Start()
		defer deps.InstructionSyncScheduler.Stop()
	}

	// 设置路由
	r := SetupRouter(deps)

	// 启动 WebSocket Hub
	go deps.WSHub.Run()

	// 启动遥测数据远程推送（异步攒批写入远程平台）
	if deps.TelemetryPusher != nil {
		deps.TelemetryPusher.Start()
		defer deps.TelemetryPusher.Stop()
	}

	// 启动 Redis 订阅（订阅所有卫星的遥测通道）
	startRedisSubscription(deps)

	// 启动消息中心队列管理器
	if deps.MessageCenterQueue != nil {
		go deps.MessageCenterQueue.Start()
		defer deps.MessageCenterQueue.Stop()
	}

	// 启动服务器
	cfg := config.GetConfig()
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Info("服务器启动在 %s", addr)
	r.Run(addr)
}

// startRedisSubscription 启动 Redis 订阅
func startRedisSubscription(deps *Dependencies) {
	if deps.RedisSubscriber == nil {
		log.Warn("Redis 订阅器未初始化，跳过")
		return
	}

	if deps.SatelliteService == nil {
		log.Warn("Satellite 模块未初始化，跳过 Redis 订阅")
		return
	}

	// 从数据库查询所有卫星的序列号
	satellites, err := deps.SatelliteService.QueryAllSatellitesWithSerialNum()
	if err != nil {
		log.Error("查询卫星列表失败: %v", err)
		return
	}

	if len(satellites) == 0 {
		log.Warn("没有找到有序列号的卫星，跳过 Redis 订阅")
		return
	}

	// 提取序列号列表
	serialNums := make([]string, 0, len(satellites))
	for _, sat := range satellites {
		if sat.SerialNum > 0 {
			serialNums = append(serialNums, strconv.FormatInt(int64(sat.SerialNum), 10))
		}
	}

	if len(serialNums) == 0 {
		log.Warn("没有有效的卫星序列号，跳过 Redis 订阅")
		return
	}

	// 订阅 Redis 通道
	log.Info("开始订阅 Redis 遥测通道，卫星数量: %d", len(serialNums))

	// 初始化帧数据解析缓存（对应 Java RunAtStart 中的 satCodeMap 初始化）
	if deps.DataSourceManager != nil {
		satInfos := make([]redissubscriber.SatelliteInfo, 0, len(satellites))
		for _, sat := range satellites {
			satInfos = append(satInfos, redissubscriber.SatelliteInfo{
				GUID:      sat.ID,
				SerialNum: sat.SerialNum,
				Code:      sat.Code,
			})
		}
		deps.RedisSubscriber.InitFrameCache(deps.DataSourceManager, satInfos)

		// 初始化参数解码器（从数据库加载 styleCode 映射和参数定义）
		if err := deps.RedisSubscriber.InitParamDecoder(deps.DataSourceManager); err != nil {
			log.Error("参数解码器初始化失败: %v", err)
			// 继续运行，参数解码失败不影响其他功能
		}

		// 挂载遥测数据远程推送（帧/包/参数 → 远程批量写入接口）
		if deps.TelemetryPusher != nil {
			deps.RedisSubscriber.SetRemotePush(deps.TelemetryPusher, satInfos)
		}
	}

	if err := deps.RedisSubscriber.SubscribeSatellites(serialNums); err != nil {
		log.Error("Redis 订阅失败: %v", err)
		return
	}
	log.Info("Redis 订阅成功")
}
