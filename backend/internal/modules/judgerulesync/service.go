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

	// 以下细分到来源，便于诊断
	MonitorPublished int
	FrameIntPublished int
	PacketStopPublished int
	FrameIntSkipped  int
	PacketStopSkipped int
	PacketInterruptPublished int
	PacketInterruptSkipped int
}

// SyncAll 执行同步：查卫星 → 按型号+卫星查判读规则 → 转换 → 发布
// 同步过程中会额外叠加两类规则：
//   1. 帧中断判定（mod_add）— 来自主库 B_CODEC（TM_PERIOD），每个有效卫星一条
//   2. 包停止判定（skip_update）— 来自子库 B_PARA_CLASS（CLASS_NAME），每个参数包一条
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

	// 3. 批量加载帧中断所需的 B_CODEC（主库）
	satGUIDs := make([]int64, 0, len(satellites))
	for _, sat := range satellites {
		satGUIDs = append(satGUIDs, sat.SatGUID)
	}
	codecMap, err := s.repo.QueryCodecBySatGUIDs(satGUIDs)
	if err != nil {
		log.Warn("[JudgeRuleSync] 查询 B_CODEC 失败(将跳过帧中断规则): %v", err)
		codecMap = map[int64]CodecInfo{}
	}

	// 4. 按卫星逐条处理
	processedStyles := make(map[string]struct{})
	for _, sat := range satellites {
		// ---- 4a. 常监视判读规则（B_USU_JUDGE + B_NOCMD_JUDGE） ----
		judges, err := s.repo.QueryMonitorJudges(sat.StyleCode, sat.SatGUID)
		if err != nil {
			log.Error("[JudgeRuleSync] 查询判读规则失败 styleCode=%s satCode=%s: %v", sat.StyleCode, sat.SatCode, err)
			judges = nil
		}
		if len(judges) > 0 {
			log.Info("[JudgeRuleSync] 卫星 %s (styleCode=%s): 判读规则 %d 条", sat.SatCode, sat.StyleCode, len(judges))
			stats.TotalRules += len(judges)
			for _, row := range judges {
				req, err := ConvertMonitorJudge(row, sat.SatCode, algMap)
				if err != nil {
					log.Debug("[JudgeRuleSync] 跳过规则 JUG_CODE=%s ALG_GUID=%d: %v", row.JugCode, row.AlgGUID, err)
					stats.Skipped++
					continue
				}
				if s.publishOne("常监视", req, stats) {
					stats.MonitorPublished++
				}
			}
		}

		// ---- 4b. 帧中断判定（mod_add） ----
		if codec, ok := codecMap[sat.SatGUID]; ok && codec.TMPeriod > 1 {
			req, err := BuildFrameInterruptRule(sat.SatCode, codec)
			if err != nil {
				log.Warn("[JudgeRuleSync] 跳过帧中断规则 satCode=%s: %v", sat.SatCode, err)
				stats.FrameIntSkipped++
			} else if s.publishOne("帧中断(硬编码)", req, stats) {
				stats.FrameIntPublished++
			}
		} else if ok {
			// B_CODEC 存在但 TM_PERIOD 缺失/非法 → 记录一次跳过
			log.Debug("[JudgeRuleSync] 卫星 %s B_CODEC 缺少 TM_PERIOD，跳过帧中断规则", sat.SatCode)
			stats.FrameIntSkipped++
		}
		// else: B_CODEC 无该卫星记录，正常情况（部分卫星不参与帧中断）

		// ---- 4c. 包停止判定（skip_update）— 按 styleCode 去重，每个包只发一次 ----
		if _, dup := processedStyles[sat.StyleCode]; !dup {
			pkgs, err := s.repo.QueryMonitorParaClasses(sat.StyleCode)
			if err != nil {
				log.Warn("[JudgeRuleSync] 查询 B_PARA_CLASS 失败 styleCode=%s: %v", sat.StyleCode, err)
				processedStyles[sat.StyleCode] = struct{}{}
			} else {
				processedStyles[sat.StyleCode] = struct{}{}
				for _, pkg := range pkgs {
					req, err := BuildPacketStopRule(pkg)
					if err != nil {
						log.Warn("[JudgeRuleSync] 跳过包停止规则: %v", err)
						stats.PacketStopSkipped++
						continue
					}
					if s.publishOne("包停止(硬编码)", req, stats) {
						stats.PacketStopPublished++
					}
				}

				// ---- 4d. 包中断判定（mod_add，硬编码 1/0/255）— 复用 pkgs，去重口径同上 ----
				for _, pkg := range pkgs {
					req, err := BuildPacketInterruptRule(pkg)
					if err != nil {
						log.Warn("[JudgeRuleSync] 跳过包中断规则: %v", err)
						stats.PacketInterruptSkipped++
						continue
					}
					if s.publishOne("包中断(硬编码)", req, stats) {
						stats.PacketInterruptPublished++
					}
				}
			}
		}
	}

	log.Info("[JudgeRuleSync] 同步完成: 卫星=%d, 规则=%d, 监控=%d, 帧中断=%d, 包停止=%d, 包中断=%d, 失败=%d, 跳过=%d",
		stats.TotalSatellites, stats.TotalRules,
		stats.MonitorPublished, stats.FrameIntPublished, stats.PacketStopPublished, stats.PacketInterruptPublished,
		stats.Failed, stats.Skipped+stats.FrameIntSkipped+stats.PacketStopSkipped+stats.PacketInterruptSkipped)
	return stats, nil
}

// publishOne 发布单条规则并更新 stats，返回是否真正"有效发布"（含幂等成功）。
// 用于复用 SyncAll 中的失败/成功计数逻辑。
func (s *Service) publishOne(ruleType string, req *PublishRuleReq, stats *SyncStats) bool {
	result, err := s.client.Publish(context.Background(), req)
	if err != nil {
		log.Error("[JudgeRuleSync] %s 发布失败 ruleCode=%s: %v", ruleType, req.RuleCode, err)
		stats.Failed++
		return false
	}
	if !result.Valid {
		log.Warn("[JudgeRuleSync] %s 校验失败 ruleCode=%s: %s", ruleType, req.RuleCode, strings.Join(result.Errors, "; "))
		stats.Failed++
		return false
	}
	stats.Published++
	return true
}

// GetSupportedAlgorithms 返回当前支持的算法 GUID 列表（用于日志/调试）
func GetSupportedAlgorithms() string {
	var guids []string
	for guid := range algorithmOperatorMap {
		guids = append(guids, fmt.Sprintf("%d", guid))
	}
	return strings.Join(guids, ", ")
}
