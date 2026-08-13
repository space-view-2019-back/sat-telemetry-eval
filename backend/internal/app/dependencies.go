package app

import (
	"context"
	"fmt"

	"sat-telemetry-eval/backend/internal/modules/auth"
	"sat-telemetry-eval/backend/internal/modules/dingtalk_sync"
	"sat-telemetry-eval/backend/internal/modules/judgerulesync"
	"sat-telemetry-eval/backend/internal/modules/messagecenter"
	"sat-telemetry-eval/backend/internal/modules/judge"
	"sat-telemetry-eval/backend/internal/modules/paramsync"
	"sat-telemetry-eval/backend/internal/modules/ruleengine"
	"sat-telemetry-eval/backend/internal/modules/satellite"
	"sat-telemetry-eval/backend/internal/modules/telemetry"
	"sat-telemetry-eval/backend/internal/modules/user"
	"sat-telemetry-eval/backend/internal/platform/config"
	"sat-telemetry-eval/backend/internal/platform/database"
	"sat-telemetry-eval/backend/internal/platform/redis"
	redissubscriber "sat-telemetry-eval/backend/internal/platform/redis-subscriber"
	"sat-telemetry-eval/backend/internal/platform/websocket"
)

// Dependencies 应用依赖
type Dependencies struct {
	AuthHandler            *auth.Handler
	UserHandler            *user.Handler
	RuleEngineHandler      *ruleengine.Handler
	DingTalkSyncHandler    *dingtalk_sync.Handler
	Scheduler              *dingtalk_sync.Scheduler
	SatelliteHandler       *satellite.Handler
	SatelliteService       *satellite.Service
	TelemetryHandler       *telemetry.Handler
	MessageCenterHandler   *messagecenter.Handler
	MessageCenterQueue     *messagecenter.QueueManager
	WSHub                  *websocket.Hub
	JudgeHandler        *judge.Handler
	RedisSubscriber        *redissubscriber.Subscriber
	ParamSyncScheduler     *paramsync.Scheduler
	ParamSyncHandler       *paramsync.Handler
	JudgeRuleSyncScheduler *judgerulesync.Scheduler
	JudgeRuleSyncHandler   *judgerulesync.Handler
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
	var judgeHandler *judge.Handler
	if manager := database.GetManager(); manager != nil {
		_, judgeHandler, err = judge.NewWithManager(manager)
		if err != nil {
			panic(fmt.Sprintf("初始化judge模块失败: %v", err))
		}
	} else {
		fmt.Println("警告: SQL Server 未启用，跳过judge模块初始化")
	}

	// 初始化参数同步模块（依赖 SQL Server 数据源管理器）
	var paramSyncScheduler *paramsync.Scheduler
	var paramSyncHandler *paramsync.Handler
	cfg := config.GetConfig()
	if manager := database.GetManager(); manager != nil && cfg.ParamSync.Enabled {
		psRepo := paramsync.NewRepository(manager)
		psClient := paramsync.NewClient(cfg.ParamSync.BaseURL, cfg.ParamSync.Headers)
		psService := paramsync.NewService(psRepo, psClient)
		paramSyncScheduler = paramsync.NewScheduler(psService, cfg.ParamSync.CronExpr)
		paramSyncHandler = paramsync.NewHandler(paramSyncScheduler)
	} else {
		fmt.Println("警告: 参数同步模块未启用（SQL Server 未连接或配置 disabled）")
	}

	// 初始化判读规则同步模块（依赖 SQL Server 数据源管理器）
	// 鉴权复用 paramsync.headers（保持 Authorization 一致）
	var judgeRuleSyncScheduler *judgerulesync.Scheduler
	var judgeRuleSyncHandler *judgerulesync.Handler
	if manager := database.GetManager(); manager != nil && cfg.JudgeRuleSync.Enabled {
		jrRepo := judgerulesync.NewRepository(manager)
		jrClient := judgerulesync.NewClient(cfg.JudgeRuleSync.BaseURL, cfg.ParamSync.Headers)
		jrService := judgerulesync.NewService(jrRepo, jrClient)
		judgeRuleSyncScheduler = judgerulesync.NewScheduler(jrService, cfg.JudgeRuleSync.CronExpr)
		judgeRuleSyncHandler = judgerulesync.NewHandler(judgeRuleSyncScheduler)
	} else {
		fmt.Println("警告: 判读规则同步模块未启用（SQL Server 未连接或配置 disabled）")
	}

	// 初始化 WebSocket Hub
	wsHub := websocket.NewHub(cfg.WebSocket)

	// 初始化 Redis 订阅器
	redisSub := redissubscriber.NewSubscriber(redis.RedisClient, wsHub)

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
		AuthHandler:          authHandler,
		UserHandler:          userHandler,
		RuleEngineHandler:    ruleEngineHandler,
		DingTalkSyncHandler:  dingTalkSyncHandler,
		Scheduler:            dingTalkSyncScheduler,
		SatelliteHandler:     satHandler,
		SatelliteService:     satService,
		TelemetryHandler:     telHandler,
		MessageCenterHandler: messageCenterHandler,
		MessageCenterQueue:   messageCenterQueue,
		WSHub:                wsHub,
		RedisSubscriber:      redisSub,
		JudgeHandler:        judgeHandler,
		ParamSyncScheduler:   paramSyncScheduler,
		ParamSyncHandler:     paramSyncHandler,
		JudgeRuleSyncScheduler: judgeRuleSyncScheduler,
		JudgeRuleSyncHandler:   judgeRuleSyncHandler,
		DataSourceManager:    database.GetManager(),
	}
}
