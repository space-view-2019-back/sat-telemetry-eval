package instructionsync

import (
	"context"
	"strings"

	"sat-telemetry-eval/backend/internal/platform/log"
)

// maxFieldLen 平台侧字段长度限制（《卫星指令数据同步 API 开发文档》第 8/9 节：最大 32 个字符）
const maxFieldLen = 32

// Service 卫星指令同步业务层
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
	TotalSatellites   int
	TotalGroups       int
	TotalInstructions int
	Published         int
	Failed            int
	Skipped           int
}

// SyncAll 执行同步：查卫星 → 按型号路由子库查指令 → 按指令分类组装 insGroups → 逐卫星推送
// serialNums 为空时同步全部有效卫星；非空时只同步指定 SATELITE_SERIALNUM 的卫星
func (s *Service) SyncAll(serialNums []int64) (*SyncStats, error) {
	stats := &SyncStats{}

	satellites, err := s.repo.QuerySatellites(serialNums)
	if err != nil {
		return stats, err
	}
	if len(serialNums) > 0 {
		log.Info("[InstructionSync] 查询到卫星数量: %d (serialNums=%v)", len(satellites), serialNums)
	} else {
		log.Info("[InstructionSync] 查询到卫星数量: %d (全量)", len(satellites))
	}
	stats.TotalSatellites = len(satellites)
	if len(satellites) == 0 {
		log.Warn("[InstructionSync] 未查询到任何卫星（serialNums=%v），跳过推送", serialNums)
		return stats, nil
	}

	// 按 styleCode 分组，保证同型号只路由一个子库连接；
	// 同型号内一次性批量查询所有卫星的指令（消除逐卫星 N+1 查询），再在内存按挂载键归组
	for styleCode, satGroup := range groupByStyleCode(satellites) {
		// 收集组内所有卫星的挂载键（卫星 GUID / 批次 GUID）并去重，一次查回该型号全部指令
		mountSet := make(map[int64]struct{}, len(satGroup)*2)
		for _, sat := range satGroup {
			mountSet[sat.SatGUID] = struct{}{}
			if sat.BathGUID > 0 && sat.BathGUID != sat.SatGUID {
				mountSet[sat.BathGUID] = struct{}{}
			}
		}
		allMounts := make([]int64, 0, len(mountSet))
		for g := range mountSet {
			allMounts = append(allMounts, g)
		}

		allRows, err := s.repo.QueryCommands(styleCode, allMounts)
		if err != nil {
			// 同一子库同一条语句，失败即该型号下全部卫星都取不到数据
			log.Error("[InstructionSync] 批量查询指令失败 styleCode=%s mounts=%d: %v", styleCode, len(allMounts), err)
			stats.Failed += len(satGroup)
			continue
		}

		for _, sat := range satGroup {
			// 平台按 (source, satelliteCode) 定位卫星，缺少可用编码时无法同步
			if sat.SatCode == "" {
				log.Warn("[InstructionSync] 卫星 %s 缺少 SATELITE_CODE，跳过推送", sat.SatName)
				stats.Skipped++
				continue
			}
			if len([]rune(sat.SatCode)) > maxFieldLen {
				log.Warn("[InstructionSync] 卫星 %s 的 SATELITE_CODE=%q 超过 %d 个字符（超出平台限制），跳过推送",
					sat.SatName, sat.SatCode, maxFieldLen)
				stats.Skipped++
				continue
			}

			// 指令可能挂在卫星上，也可能挂在卫星所属批次上：
			// 用本卫星的挂载键从批量结果中筛出，等价于原来的 WHERE PARENT_GUID IN (mounts)
			mounts := []int64{sat.SatGUID}
			if sat.BathGUID > 0 && sat.BathGUID != sat.SatGUID {
				mounts = append(mounts, sat.BathGUID)
			}
			rows := filterCommandsByMount(allRows, mounts)

			insGroups := buildInsGroups(rows)
			if len(insGroups) == 0 {
				// 平台为全量覆盖语义，空 insGroups 会清空该卫星已有指令，这里跳过更安全
				log.Warn("[InstructionSync] 卫星 %s(%s) 未查询到指令，跳过推送（避免平台全量同步清空历史数据）",
					sat.SatName, sat.SatCode)
				stats.Skipped++
				continue
			}

			req := &SyncInstructionsReq{
				SatelliteName: sat.SatName,
				SatelliteCode: sat.SatCode,
				Source:        0,
				InsGroups:     insGroups,
			}
			if err := s.client.Push(context.Background(), req); err != nil {
				log.Error("[InstructionSync] 卫星 %s(%s) 指令推送失败: %v", sat.SatName, sat.SatCode, err)
				stats.Failed++
				continue
			}

			insCount := countInstructions(insGroups)
			stats.Published++
			stats.TotalGroups += len(insGroups)
			stats.TotalInstructions += insCount
			log.Info("[InstructionSync] 卫星 %s(%s) 同步完成: 指令组=%d, 指令=%d", sat.SatName, sat.SatCode, len(insGroups), insCount)
		}
	}

	log.Info("[InstructionSync] 同步完成: 卫星=%d, 已推送=%d, 跳过=%d, 失败=%d, 指令组=%d, 指令=%d",
		stats.TotalSatellites, stats.Published, stats.Skipped, stats.Failed, stats.TotalGroups, stats.TotalInstructions)
	return stats, nil
}

// groupByStyleCode 按 styleCode 对卫星分组
func groupByStyleCode(satellites []SatelliteSourceInfo) map[string][]SatelliteSourceInfo {
	groups := make(map[string][]SatelliteSourceInfo)
	for _, sat := range satellites {
		groups[sat.StyleCode] = append(groups[sat.StyleCode], sat)
	}
	return groups
}

// filterCommandsByMount 从批量查询结果中筛出挂在指定挂载键（卫星 GUID / 批次 GUID）下的指令行。
// 保持原查询顺序（ORDER BY CMD_CLASS_NAME, CMD_CODE 的子序列），
// 与原先"逐卫星单独查询 WHERE PARENT_GUID IN (mounts)"的结果完全一致。
func filterCommandsByMount(rows []CommandRow, mounts []int64) []CommandRow {
	if len(rows) == 0 || len(mounts) == 0 {
		return nil
	}
	want := make(map[int64]struct{}, len(mounts))
	for _, g := range mounts {
		want[g] = struct{}{}
	}
	out := make([]CommandRow, 0, len(rows))
	for _, row := range rows {
		if _, ok := want[row.ParentGUID]; ok {
			out = append(out, row)
		}
	}
	return out
}

// buildInsGroups 把指令行按指令分类（B_CMD_CLASS）归类成 insGroups
// 组内按 insCode 去重并保持查询顺序；组和指令名称/编码按平台限制截断到 32 个字符
func buildInsGroups(rows []CommandRow) []InsGroupSync {
	order := make([]string, 0)
	groupMap := make(map[string]*InsGroupSync)
	seenIns := make(map[string]map[string]struct{})

	for _, row := range rows {
		groupCode := truncateRunes(strings.TrimSpace(row.GroupCode), maxFieldLen)
		insCode := truncateRunes(strings.TrimSpace(row.CmdCode), maxFieldLen)
		if groupCode == "" || insCode == "" {
			// 缺少业务编码时无法在平台上唯一定位，跳过该行
			continue
		}
		insName := truncateRunes(strings.TrimSpace(row.CmdName), maxFieldLen)
		if insName == "" {
			// 平台要求 insName 必填，缺失时退回用编码兜底，保证请求体可被接收
			insName = insCode
		}

		group, ok := groupMap[groupCode]
		if !ok {
			group = &InsGroupSync{
				InsGroupName: truncateRunes(strings.TrimSpace(row.GroupName), maxFieldLen),
				InsGroupCode: groupCode,
				Tags:         0, // AIT 库无标签字段来源，统一按平台默认 0 推送
				Instructions: []InstructionSync{},
			}
			groupMap[groupCode] = group
			seenIns[groupCode] = make(map[string]struct{})
			order = append(order, groupCode)
		}
		if _, dup := seenIns[groupCode][insCode]; dup {
			continue
		}
		seenIns[groupCode][insCode] = struct{}{}
		group.Instructions = append(group.Instructions, InstructionSync{InsName: insName, InsCode: insCode})
	}

	list := make([]InsGroupSync, 0, len(order))
	for _, code := range order {
		list = append(list, *groupMap[code])
	}
	return list
}

// countInstructions 统计 insGroups 中的指令总数
func countInstructions(insGroups []InsGroupSync) int {
	n := 0
	for _, g := range insGroups {
		n += len(g.Instructions)
	}
	return n
}

// truncateRunes 按字符（rune）截断字符串，避免中文被截半
func truncateRunes(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max])
}
