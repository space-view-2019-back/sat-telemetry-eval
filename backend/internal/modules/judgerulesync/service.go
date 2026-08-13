package judgerulesync

import (
	"context"
	"fmt"
	"strings"

	"sat-telemetry-eval/backend/internal/platform/log"
)

// Service 判读规则同步业务层
type Service struct {
	repo   *Repository
	client *Client
}

// NewService 创建 Service
func NewService(repo *Repository, client *Client) *Service {
	return &Service{repo: repo, client: client}
}

// SyncStats 同步统计
type SyncStats struct {
	TotalSatellites int
	TotalRules      int
	Published       int
	Skipped         int
	Failed          int
}

// SyncAll 执行同步：查卫星 → 按型号+卫星查判读规则 → 转换 → 发布
// serialNums 为空时同步全部有效卫星；非空时只同步指定 SATELITE_SERIALNUM 的卫星
func (s *Service) SyncAll(serialNums []int64) (*SyncStats, error) {
	stats := &SyncStats{}

	// 1. 查卫星 + styleCode（可按序列号过滤）
	satellites, err := s.repo.QuerySatelliteStyles(serialNums)
	if err != nil {
		return stats, err
	}
	if len(serialNums) > 0 {
		log.Info("[JudgeRuleSync] 查询到卫星数量: %d (serialNums=%v)", len(satellites), serialNums)
	} else {
		log.Info("[JudgeRuleSync] 查询到卫星数量: %d (全量)", len(satellites))
	}
	stats.TotalSatellites = len(satellites)
	if len(satellites) == 0 {
		log.Warn("[JudgeRuleSync] 未查询到任何卫星，跳过发布")
		return stats, nil
	}

	// 2. 加载算法表（主库，用于日志诊断）
	algList, err := s.repo.QueryAlgorithms()
	if err != nil {
		log.Warn("[JudgeRuleSync] 加载算法表失败(不影响同步): %v", err)
	}
	algMap := make(map[int64]*AlgorithmInfo, len(algList))
	for i := range algList {
		algMap[algList[i].AlgorithmGUID] = &algList[i]
	}

	// 3. 按卫星逐条处理
	for _, sat := range satellites {
		// 跳过无法路由的卫星（styleCode 对应子库未注册）
		judges, err := s.repo.QueryMonitorJudges(sat.StyleCode, sat.SatGUID)
		if err != nil {
			log.Error("[JudgeRuleSync] 查询判读规则失败 styleCode=%s satCode=%s: %v", sat.StyleCode, sat.SatCode, err)
			continue
		}
		if len(judges) == 0 {
			continue
		}
		log.Info("[JudgeRuleSync] 卫星 %s (styleCode=%s): 判读规则 %d 条", sat.SatCode, sat.StyleCode, len(judges))
		stats.TotalRules += len(judges)

		// 逐条转换并发布
		for _, row := range judges {
			req, err := ConvertMonitorJudge(row, sat.SatCode, algMap)
			if err != nil {
				// 不支持的算法或数据异常，跳过
				log.Debug("[JudgeRuleSync] 跳过规则 JUG_CODE=%s ALG_GUID=%d: %v", row.JugCode, row.AlgGUID, err)
				stats.Skipped++
				continue
			}

			result, err := s.client.Publish(context.Background(), req)
			if err != nil {
				log.Error("[JudgeRuleSync] 发布失败 ruleCode=%s: %v", req.RuleCode, err)
				stats.Failed++
				continue
			}
			if !result.Valid {
				log.Warn("[JudgeRuleSync] 校验失败 ruleCode=%s: %s", req.RuleCode, strings.Join(result.Errors, "; "))
				stats.Failed++
				continue
			}

			stats.Published++
		}
	}

	log.Info("[JudgeRuleSync] 同步完成: 卫星=%d, 规则=%d, 发布=%d, 跳过=%d, 失败=%d",
		stats.TotalSatellites, stats.TotalRules, stats.Published, stats.Skipped, stats.Failed)
	return stats, nil
}

// GetSupportedAlgorithms 返回当前支持的算法 GUID 列表（用于日志/调试）
func GetSupportedAlgorithms() string {
	var guids []string
	for guid := range algorithmOperatorMap {
		guids = append(guids, fmt.Sprintf("%d", guid))
	}
	return strings.Join(guids, ", ")
}
