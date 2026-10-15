package app

import (
	"context"
	"fmt"

	"sat-telemetry-eval/backend/internal/modules/auth"
	"sat-telemetry-eval/backend/internal/modules/dailyreport"
	"sat-telemetry-eval/backend/internal/modules/dingtalk_sync"
	"sat-telemetry-eval/backend/internal/modules/instructionsync"
	"sat-telemetry-eval/backend/internal/modules/judge"
	"sat-telemetry-eval/backend/internal/modules/judgerulesync"
	"sat-telemetry-eval/backend/internal/modules/messagecenter"
	"sat-telemetry-eval/backend/internal/modules/paramsync"
	"sat-telemetry-eval/backend/internal/modules/ruleengine"
	"sat-telemetry-eval/backend/internal/modules/satellite"
	"sat-telemetry-eval/backend/internal/modules/telemetry"
	"sat-telemetry-eval/backend/internal/modules/user"
	"sat-telemetry-eval/backend/internal/platform/config"
	"sat-telemetry-eval/backend/internal/platform/database"
	"sat-telemetry-eval/backend/internal/platform/redis"
	redissubscriber "sat-telemetry-eval/backend/internal/platform/redis-subscriber"
	"sat-telemetry-eval/backend/internal/platform/remotepush"
	"sat-telemetry-eval/backend/internal/platform/tdengine"
	"sat-telemetry-eval/backend/internal/platform/websocket"
)

// Dependencies 应用依赖
type Dependencies struct {
	AuthHandler              *auth.Handler
	UserHandler              *user.Handler
	RuleEngineHandler        *ruleengine.Handler
	DingTalkSyncHandler      *dingtalk_sync.Handler
	Scheduler                *dingtalk_sync.Scheduler
	SatelliteHandler         *satellite.Handler
	SatelliteService         *satellite.Service
	TelemetryHandler         *telemetry.Handler
	MessageCenterHandler     *messagecenter.Handler
	MessageCenterQueue       *messagecenter.QueueManager
	WSHub                    *websocket.Hub
	JudgeHandler             *judge.Handler
	DailyReportHandler       *dailyreport.Handler
	DailyReportScheduler     *dailyreport.Scheduler
	RedisSubscriber          *redissubscriber.Subscriber
	TelemetryPusher          *remotepush.Pusher
	ParamSyncScheduler       *paramsync.Scheduler
	ParamSyncHandler         *paramsync.Handler
	JudgeRuleSyncScheduler   *judgerulesync.Scheduler
	JudgeRuleSyncHandler     *judgerulesync.Handler
	InstructionSyncScheduler *instructionsync.Scheduler
	InstructionSyncHandler   *instructionsync.Handler
	// SQL Server 数据源管理器（供需要访问 SQL Server 的业务模块使用）
	DataSourceManager *database.DataSourceManager
}

// InitDependencies 初始化应用依赖
func InitDependencies() *Dependencies {
	// 初始化认证模块
	authService := auth.NewService(database.DB)
	// 注入Redis（用于Token黑名单和会话管理）
	if redis.RedisClient != nil {
		authService.SetRedis(redis.RedisClient)
	}
	authHandler := auth.NewHandler(authService)

	// 初始化用户管理模块（注入authService用于会话管理，dingTalkService用于钉钉集成）
	userRepo := user.NewRepository(database.DB)
	dingTalkSvc := user.NewDingTalkService()
	userService := user.NewService(userRepo, authService, dingTalkSvc)
	userHandler := user.NewHandler(userService)

	// 初始化钉钉同步模块
	dingTalkSyncRepo := dingtalk_sync.NewRepository(database.DB)
	dingTalkSyncService := dingtalk_sync.NewService(dingTalkSyncRepo, userRepo)
	dingTalkSyncScheduler := dingtalk_sync.NewScheduler(dingTalkSyncService)
	dingTalkSyncHandler := dingtalk_sync.NewHandler(dingTalkSyncService, dingTalkSyncScheduler)

	// 初始化规则引擎模块
	ruleEngineService, ruleEngineHandler, err := ruleengine.NewWithDB(database.DB)
	if err != nil {
		panic(fmt.Sprintf("初始化规则引擎失败: %v", err))
	}
	// 加载已发布规则到内存快照
	if err := ruleEngineService.Init(context.Background()); err != nil {
		fmt.Printf("警告: 规则引擎加载已发布规则失败: %v\n", err)
	}

	// 初始化卫星模块（依赖 SQL Server 数据源管理器）
	var satHandler *satellite.Handler
	var satService *satellite.Service
	if manager := database.GetManager(); manager != nil {
		satService, satHandler, err = satellite.NewWithManager(manager)
		if err != nil {
			panic(fmt.Sprintf("初始化satellite模块失败: %v", err))
		}
	} else {
		fmt.Println("警告: SQL Server 未启用，跳过satellite模块初始化")
	}

	// 初始化遥测模块（依赖 SQL Server 数据源管理器）
	var telHandler *telemetry.Handler
	if manager := database.GetManager(); manager != nil {
		_, telHandler, err = telemetry.NewWithManager(manager)
		if err != nil {
			panic(fmt.Sprintf("初始化telemetry模块失败: %v", err))
		}
	} else {
		fmt.Println("警告: SQL Server 未启用，跳过telemetry模块初始化")
	}

	// 初始化判读模块（依赖 SQL Server 数据源管理器）
	// judgeSvc 保留供 dailyreport 模块只读复用（规则全集查询），judge 模块本身零改动
	var judgeHandler *judge.Handler
	var judgeSvc *judge.Service
	if manager := database.GetManager(); manager != nil {
		judgeSvc, judgeHandler, err = judge.NewWithManager(manager)
		if err != nil {
			panic(fmt.Sprintf("初始化judge模块失败: %v", err))
		}
	} else {
		fmt.Println("警告: SQL Server 未启用，跳过judge模块初始化")
	}

	// 初始化每日判读报告配置模块（仅依赖 PostgreSQL；judge 不可用时相关操作返回明确错误）
	dailyReportSvc, dailyReportScheduler, dailyReportHandler, err := dailyreport.NewWithDB(database.DB)
	if err != nil {
		panic(fmt.Sprintf("初始化dailyreport模块失败: %v", err))
	}
	dailyReportSvc.SetJudgeService(judgeSvc)
	if cfg := config.GetConfig(); cfg.Database.TDengine.Enabled {
		tdClient := tdengine.NewClient(cfg.Database.TDengine)
		dailyReportSvc.SetTDengine(tdClient)
		fmt.Printf("TDengine 过程库已接入: %s:%d db=%s\n", cfg.Database.TDengine.Host, cfg.Database.TDengine.Port, tdClient.Database())
	}

	// 初始化参数同步模块（依赖 SQL Server 数据源管理器）
	var paramSyncScheduler *paramsync.Scheduler
	var paramSyncHandler *paramsync.Handler
	cfg := config.GetConfig()
	// 四个推送模块（paramsync / judgerulesync / instructionsync / telemetrypush）
	// 统一使用 sat-telemetry-center.headers 做鉴权，共用同一个 token
	remoteHeaders := cfg.SatTelemetryCenter.Headers
	if manager := database.GetManager(); manager != nil && cfg.ParamSync.Enabled {
		psRepo := paramsync.NewRepository(manager)
		psClient := paramsync.NewClient(cfg.ParamSync.BaseURL, remoteHeaders)
		psService := paramsync.NewService(psRepo, psClient)
		paramSyncScheduler = paramsync.NewScheduler(psService, cfg.ParamSync.CronExpr)
		paramSyncHandler = paramsync.NewHandler(paramSyncScheduler)
	} else {
		fmt.Println("警告: 参数同步模块未启用（SQL Server 未连接或配置 disabled）")
	}

	// 初始化判读规则同步模块（依赖 SQL Server 数据源管理器）
	// 鉴权统一取 sat-telemetry-center.headers
	var judgeRuleSyncScheduler *judgerulesync.Scheduler
	var judgeRuleSyncHandler *judgerulesync.Handler
	if manager := database.GetManager(); manager != nil && cfg.JudgeRuleSync.Enabled {
		jrRepo := judgerulesync.NewRepository(manager)
		jrClient := judgerulesync.NewClient(cfg.JudgeRuleSync.BaseURL, remoteHeaders)
		jrService := judgerulesync.NewService(jrRepo, jrClient)
		judgeRuleSyncScheduler = judgerulesync.NewScheduler(jrService, cfg.JudgeRuleSync.CronExpr)
		judgeRuleSyncHandler = judgerulesync.NewHandler(judgeRuleSyncScheduler)
	} else {
		fmt.Println("警告: 判读规则同步模块未启用（SQL Server 未连接或配置 disabled）")
	}

	// 初始化卫星指令同步模块（依赖 SQL Server 数据源管理器）
	// 鉴权统一取 sat-telemetry-center.headers
	var instructionSyncScheduler *instructionsync.Scheduler
	var instructionSyncHandler *instructionsync.Handler
	if manager := database.GetManager(); manager != nil && cfg.InstructionSync.Enabled {
		isRepo := instructionsync.NewRepository(manager)
		isClient := instructionsync.NewClient(cfg.InstructionSync.BaseURL, remoteHeaders)
		isService := instructionsync.NewService(isRepo, isClient)
		instructionSyncScheduler = instructionsync.NewScheduler(isService, cfg.InstructionSync.CronExpr)
		instructionSyncHandler = instructionsync.NewHandler(instructionSyncScheduler)
	} else {
		fmt.Println("警告: 卫星指令同步模块未启用（SQL Server 未连接或配置 disabled）")
	}

	// 初始化 WebSocket Hub
	wsHub := websocket.NewHub(cfg.WebSocket)

	// 初始化 Redis 订阅器
	redisSub := redissubscriber.NewSubscriber(redis.RedisClient, wsHub)

	// 初始化遥测数据远程推送器（统一入口：把 Redis 订阅到的帧/包/参数异步批量写入远程平台）
	var telemetryPusher *remotepush.Pusher
	if cfg.TelemetryPush.Enabled {
		telemetryPusher = remotepush.NewPusher(remotepush.Config{
			BaseURL:       cfg.TelemetryPush.BaseURL,
			FramePath:     cfg.TelemetryPush.FramePath,
			PackagePath:   cfg.TelemetryPush.PackagePath,
			ParamPath:     cfg.TelemetryPush.ParamPath,
			BatchSize:     cfg.TelemetryPush.BatchSize,
			FlushInterval: cfg.TelemetryPush.FlushInterval,
			Timeout:       cfg.TelemetryPush.Timeout,
			Headers:       remoteHeaders,
		})
		fmt.Printf("遥测远程推送已启用: base_url=%s\n", cfg.TelemetryPush.BaseURL)
	} else {
		fmt.Println("遥测远程推送未启用（telemetrypush.enabled=false）")
	}

	// 初始化消息中心模块
	messageCenterRepo := messagecenter.NewRepository(database.DB)
	var messageCenterQueue *messagecenter.QueueManager
	var messageCenterHandler *messagecenter.Handler
	if redis.RedisClient != nil {
		messageCenterQueue = messagecenter.NewQueueManager(redis.RedisClient, messageCenterRepo)
		messageCenterService := messagecenter.NewService(messageCenterRepo, messageCenterQueue)
		messageCenterHandler = messagecenter.NewHandler(messageCenterService)
	}

	return &Dependencies{
		AuthHandler:              authHandler,
		UserHandler:              userHandler,
		RuleEngineHandler:        ruleEngineHandler,
		DingTalkSyncHandler:      dingTalkSyncHandler,
		Scheduler:                dingTalkSyncScheduler,
		SatelliteHandler:         satHandler,
		SatelliteService:         satService,
		TelemetryHandler:         telHandler,
		MessageCenterHandler:     messageCenterHandler,
		MessageCenterQueue:       messageCenterQueue,
		WSHub:                    wsHub,
		RedisSubscriber:          redisSub,
		TelemetryPusher:          telemetryPusher,
		JudgeHandler:             judgeHandler,
		DailyReportHandler:       dailyReportHandler,
		DailyReportScheduler:     dailyReportScheduler,
		ParamSyncScheduler:       paramSyncScheduler,
		ParamSyncHandler:         paramSyncHandler,
		JudgeRuleSyncScheduler:   judgeRuleSyncScheduler,
		JudgeRuleSyncHandler:     judgeRuleSyncHandler,
		InstructionSyncScheduler: instructionSyncScheduler,
		InstructionSyncHandler:   instructionSyncHandler,
		DataSourceManager:        database.GetManager(),
	}
}
