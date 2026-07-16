package ruleengine

import (
	"database/sql"
	"log"

	"sat-telemetry-eval/backend/internal/modules/ruleengine/algorithm"
	"sat-telemetry-eval/backend/internal/modules/ruleengine/algorithm/change"
	"sat-telemetry-eval/backend/internal/modules/ruleengine/algorithm/count"
	"sat-telemetry-eval/backend/internal/modules/ruleengine/algorithm/multiparam"
	"sat-telemetry-eval/backend/internal/modules/ruleengine/algorithm/stat"
	"sat-telemetry-eval/backend/internal/modules/ruleengine/algorithm/status"
	"sat-telemetry-eval/backend/internal/modules/ruleengine/algorithm/threshold"
	"sat-telemetry-eval/backend/internal/modules/ruleengine/algorithm/trend"
)

// NewWithDB 使用数据库连接创建完整的规则引擎服务
func NewWithDB(db *sql.DB) (*Service, *Handler, error) {
	// 1. 创建算法注册表
	registry := algorithm.NewRegistry()

	// 2. 注册所有算法执行器（Go 原生 + JS 脚本）
	registerAlgorithms(registry)

	// 3. 验证所有 24 个标准 Go 算法已注册（JS 算法不在此约束内）
	if err := registry.ValidateAll(); err != nil {
		return nil, nil, err
	}

	// 4. 创建数据访问层
	repo := NewRepository(db)

	// 5. 创建业务逻辑层
	service := NewService(repo, registry)

	// 6. 创建HTTP处理器
	handler := NewHandler(service)

	return service, handler, nil
}

// registerAlgorithms 注册所有算法执行器（Go 原生 24 种 + 内置 JS 脚本）
func registerAlgorithms(registry *algorithm.Registry) {
	// ========== Go 原生算法（24 种，高性能执行）==========

	// 计数类
	registry.Register(count.NewModAddExecutor())
	registry.Register(count.NewFrameInterruptExecutor())
	registry.Register(count.NewPacketInterruptExecutor())
	registry.Register(count.NewAccumulatedInterruptExecutor())
	registry.Register(count.NewSecondPulseExecutor())

	// 变化类
	registry.Register(change.NewDeltaExecutor())
	registry.Register(change.NewDigitalValueExecutor())
	registry.Register(change.NewCyclicExecutor())
	registry.Register(change.NewPacketStopExecutor())

	// 趋势类
	registry.Register(trend.NewIncreasingExecutor())
	registry.Register(trend.NewDecreasingExecutor())
	registry.Register(trend.NewUnchangedExecutor())

	// 状态类
	registry.Register(status.NewInValuesExecutor())
	registry.Register(status.NewNotInValuesExecutor())

	// 阈值类
	registry.Register(threshold.NewGTEExecutor())
	registry.Register(threshold.NewLTEExecutor())
	registry.Register(threshold.NewInRangeExecutor())
	registry.Register(threshold.NewOutOfRangeExecutor())

	// 统计类
	registry.Register(stat.NewSlopeChangeExecutor())
	registry.Register(stat.NewParameterAggregationExecutor())

	// 多参数计算类
	registry.Register(multiparam.NewRangeCheckExecutor())
	registry.Register(multiparam.NewArithmeticEvalExecutor())
	registry.Register(multiparam.NewConditionEvalExecutor())
	registry.Register(multiparam.NewCompareEvalExecutor())

	// ========== 内置 JS 算法（可扩展，脚本定义）==========
	jsExecutors, err := algorithm.LoadBuiltinJS()
	if err != nil {
		log.Printf("[规则引擎] 加载内置 JS 算法失败: %v", err)
		return
	}
	for _, executor := range jsExecutors {
		registry.Register(executor)
	}
	log.Printf("[规则引擎] 已加载 %d 个内置 JS 算法", len(jsExecutors))
}
