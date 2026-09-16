package judgerulesync

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"sat-telemetry-eval/backend/internal/platform/log"
)

// 算法 GUID → 发布接口 operator 映射
// 数据来源：B_ALGORITHM 表（主库 HT2_GLOBAL）
var algorithmOperatorMap = map[int64]string{
	8154264036143202304: "in_range",    // 区间范围 LNSRangeCheck
	8154267740036595712: "in_values",   // 状态 LNSStateCheck
	8154265349337841664: "mod_add",     // 模加类型 LNSModeAddInterrupt
	8258218526944329728: "increasing",  // 分层原码值连续增加或减小 LNSRawChangeCheck
	8258218820671438848: "mod_add",     // 累加值中断检测 LNSIncrementInterrupt
	8258219891095568384: "multi_range", // 多参数状态检测 LNSMultiStateCheck（特殊：展开为 GROUP）
}

// leadingNumberRe 匹配字符串开头的数字（含负号和小数）
var leadingNumberRe = regexp.MustCompile(`^-?\d+(?:\.\d+)?`)

// ===== 帧中断 / 包停止 / 包中断 专用构造 =====

// 帧中断默认步长：协议规定相邻帧计数器逐帧递增 +1（与 C:\Users\AA\Desktop\帧中断计算20260814.md 一致）
const frameInterruptStepDefault = 1

// 包中断默认参数：固定步长 + 模 256 域（业务约定，仅用于包级计数连续性校验）
const (
	packetInterruptStepDefault = "1"
	packetInterruptLowerDefault = "0"
	packetInterruptUpperDefault = "255"
)

// ComputeFrameInterruptParams 计算帧中断 mod_add 三参数
//   v01 = 步长（默认 1，逐帧递增）
//   v02 = 下限（始终 0，协议计数从 0 开始）
//   v03 = 上限 = Period - 1
// period <= 1 时返回错误（无效周期，无法形成模加域）
func ComputeFrameInterruptParams(period int) (step, lower, upper string, err error) {
	if period <= 1 {
		return "", "", "", fmt.Errorf("帧计数周期无效: %d（必须 > 1）", period)
	}
	return strconv.Itoa(frameInterruptStepDefault), "0", strconv.Itoa(period - 1), nil
}

// BuildFrameInterruptRule 为单颗卫星构造"帧中断判定"规则（operator=mod_add）
//   - parameterCode = 卫星 code（业务约定）
//   - v01=步长, v02=下限, v03=上限 按 ComputeFrameInterruptParams 计算
//   - ruleCode 前缀 FI_ 便于与 MON_* 区分，全局唯一
// 若 codec.TMPeriod 缺失或非法则返回 error，由 service 决定跳过策略
func BuildFrameInterruptRule(satCode string, codec CodecInfo) (*PublishRuleReq, error) {
	step, lower, upper, err := ComputeFrameInterruptParams(codec.TMPeriod)
	if err != nil {
		return nil, fmt.Errorf("卫星 %s: %w", satCode, err)
	}

	ruleName := fmt.Sprintf("%s_帧中断判定", satCode)
	if n := len([]rune(ruleName)); n > 256 {
		ruleName = string([]rune(ruleName)[:256])
	}

	return &PublishRuleReq{
		RuleID:            "",
		RuleName:          ruleName,
		Priority:          0,
		MissingDataPolicy: "ON_ACCESS",
		RuleTree: &RuleNode{
			ID:   "root",
			Type: "GROUP",
			Group: &GroupNode{
				Connector: "ALL",
				Children: []RuleNode{
					{
						ID:   "c1",
						Type: "CONDITION",
						Condition: &ConditionNode{
							Left:     LeftOperand{ParameterCode: satCode},
							Operator: "mod_add",
							Params: map[string]string{
								"v01": step,
								"v02": lower,
								"v03": upper,
							},
						},
					},
				},
			},
		},
		SatelliteCode: satCode,
	}, nil
}

// BuildPacketStopRule 为单个参数包构造"包停止判定"规则（operator=skip_update，不更新）
//   - parameterCode = 包 code（B_PARA_CLASS.CLASS_NAME，常监视判读规则左侧的包编码）
//   - 无 v01/v02/v03 入参
//   - ruleCode 前缀 PS_ 便于与 MON_*/FI_* 区分；用 CLASS_NAME 而非 GUID 保证可读性
func BuildPacketStopRule(pkg ParaClassRow) (*PublishRuleReq, error) {
	code := strings.TrimSpace(pkg.ClassName)
	if code == "" {
		return nil, fmt.Errorf("参数包 CLASS_NAME 为空, PARA_CLASS_GUID=%d", pkg.ParaClassGUID)
	}

	ruleName := fmt.Sprintf("%s_包停止判定", code)
	if n := len([]rune(ruleName)); n > 256 {
		ruleName = string([]rune(ruleName)[:256])
	}

	return &PublishRuleReq{
		RuleID:            "",
		RuleName:          ruleName,
		Priority:          0,
		MissingDataPolicy: "ON_ACCESS",
		// skip_update 算子语义：恒为 false → 命中"不更新"，即对应"包停止"
		RuleTree: &RuleNode{
			ID:   "root",
			Type: "GROUP",
			Group: &GroupNode{
				Connector: "ALL",
				Children: []RuleNode{
					{
						ID:   "c1",
						Type: "CONDITION",
						Condition: &ConditionNode{
							Left:     LeftOperand{ParameterCode: code},
							Operator: "skip_update",
						},
					},
				},
			},
		},
		SatelliteCode: "", // 包停止规则与卫星无关，不打 satelliteCode 标签
	}, nil
}

// BuildPacketInterruptRule 为单个参数包构造"包中断判定"规则（operator=mod_add，参数硬编码）
//   - parameterCode = 包 code（B_PARA_CLASS.CLASS_NAME，与包停止规则一致）
//   - v01="1", v02="0", v03="255" 固定写死（业务约定：步长 1，模 256 域）
//   - ruleCode 前缀 PI_ 便于与 MON_*/FI_*/PS_* 区分
func BuildPacketInterruptRule(pkg ParaClassRow) (*PublishRuleReq, error) {
	code := strings.TrimSpace(pkg.ClassName)
	if code == "" {
		return nil, fmt.Errorf("参数包 CLASS_NAME 为空, PARA_CLASS_GUID=%d", pkg.ParaClassGUID)
	}

	ruleName := fmt.Sprintf("%s_包中断判定", code)
	if n := len([]rune(ruleName)); n > 256 {
		ruleName = string([]rune(ruleName)[:256])
	}

	return &PublishRuleReq{
		RuleID:            "",
		RuleName:          ruleName,
		Priority:          0,
		MissingDataPolicy: "ON_ACCESS",
		RuleTree: &RuleNode{
			ID:   "root",
			Type: "GROUP",
			Group: &GroupNode{
				Connector: "ALL",
				Children: []RuleNode{
					{
						ID:   "c1",
						Type: "CONDITION",
						Condition: &ConditionNode{
							Left:     LeftOperand{ParameterCode: code},
							Operator: "mod_add",
							Params: map[string]string{
								"v01": packetInterruptStepDefault,
								"v02": packetInterruptLowerDefault,
								"v03": packetInterruptUpperDefault,
							},
						},
					},
				},
			},
		},
		SatelliteCode: "", // 包中断规则与卫星无关，不打 satelliteCode 标签
	}, nil
}

// ConvertMonitorJudge 将一条常监视判读规则转换为 PublishRuleReq
// satCode: 卫星业务编码（用于 satelliteCode 字段）
// algMap: 算法 GUID → 算法信息
func ConvertMonitorJudge(row MonitorJudgeRow, satCode string, algMap map[int64]*AlgorithmInfo) (*PublishRuleReq, error) {
	operator, supported := algorithmOperatorMap[row.AlgGUID]
	if !supported {
		return nil, fmt.Errorf("算法 GUID=%d 不在支持列表内，跳过", row.AlgGUID)
	}

	ruleTree, err := buildRuleTree(row, operator)
	if err != nil {
		return nil, err
	}

	// ruleCode 不再传（omitempty），由服务端生成
	// ruleName 使用 JUG_CODE（B_USU_JUDGE / B_NOCMD_JUDGE）
	ruleName := row.JugCode
	// RuleName 长度上限 256 字符（服务端校验）。按 rune 截断避免中文乱码。
	if n := len([]rune(ruleName)); n > 256 {
		ruleName = string([]rune(ruleName)[:256])
	}

	return &PublishRuleReq{
		RuleID:            "",
		RuleName:          ruleName,
		Priority:          0,
		MissingDataPolicy: "ON_ACCESS",
		RuleTree:          ruleTree,
		SatelliteCode:     satCode,
	}, nil
}

// buildRuleTree 根据算法类型构建条件树
func buildRuleTree(row MonitorJudgeRow, operator string) (*RuleNode, error) {
	switch operator {
	case "in_range":
		return buildInRangeTree(row)
	case "in_values":
		return buildInValuesTree(row)
	case "mod_add":
		return buildModAddTree(row)
	case "increasing":
		return buildIncreasingTree(row)
	case "multi_range":
		return buildMultiRangeTree(row)
	default:
		return nil, fmt.Errorf("不支持的 operator: %s", operator)
	}
}

// buildInRangeTree 区间范围 → 单条件 in_range
// V01=parameterCode, V02=下限, V03=上限
func buildInRangeTree(row MonitorJudgeRow) (*RuleNode, error) {
	paramCode := strings.TrimSpace(row.Values[0])
	if paramCode == "" {
		return nil, fmt.Errorf("区间范围: VALUE01(参数编码)为空, JUG_CODE=%s", row.JugCode)
	}
	lower := strings.TrimSpace(row.Values[1])
	upper := strings.TrimSpace(row.Values[2])
	if lower == "" || upper == "" {
		return nil, fmt.Errorf("区间范围: VALUE02(下限)或VALUE03(上限)为空, JUG_CODE=%s", row.JugCode)
	}
	return makeSingleConditionTree(paramCode, "in_range", map[string]string{
		"v01": lower,
		"v02": upper,
	}), nil
}

// buildInValuesTree 状态 → 单条件 in_values
// V01=parameterCode, V02=状态值（格式 "2-输出开"，提取数字部分）
func buildInValuesTree(row MonitorJudgeRow) (*RuleNode, error) {
	paramCode := strings.TrimSpace(row.Values[0])
	if paramCode == "" {
		return nil, fmt.Errorf("状态: VALUE01(参数编码)为空, JUG_CODE=%s", row.JugCode)
	}
	rawValue := strings.TrimSpace(row.Values[1])
	if rawValue == "" {
		return nil, fmt.Errorf("状态: VALUE02(状态值)为空, JUG_CODE=%s", row.JugCode)
	}
	value := extractLeadingNumber(rawValue)
	if value == "" {
		return nil, fmt.Errorf("状态: 无法从 %q 提取数值, JUG_CODE=%s", rawValue, row.JugCode)
	}
	return makeSingleConditionTree(paramCode, "in_values", map[string]string{
		"v01": value,
	}), nil
}

// buildModAddTree 模加类型/累加值中断检测 → 单条件 mod_add
// 模加类型: V01=paramCode, V02=步长, V03=下限, V04=上限
// 累加值中断: V01=paramCode, V02="4,8"(步长,上限) → 步长=4, 下限=0, 上限=8
func buildModAddTree(row MonitorJudgeRow) (*RuleNode, error) {
	paramCode := strings.TrimSpace(row.Values[0])
	if paramCode == "" {
		return nil, fmt.Errorf("模加: VALUE01(参数编码)为空, JUG_CODE=%s", row.JugCode)
	}
	v02 := strings.TrimSpace(row.Values[1])
	if v02 == "" {
		return nil, fmt.Errorf("模加: VALUE02为空, JUG_CODE=%s", row.JugCode)
	}

	var step, lower, upper string
	if strings.Contains(v02, ",") {
		// 累加值中断检测格式: "4,8" → step=4, upper=8
		parts := strings.SplitN(v02, ",", 2)
		step = strings.TrimSpace(parts[0])
		upper = strings.TrimSpace(parts[1])
		lower = "0"
	} else {
		// 模加类型格式: V02=步长, V03=下限, V04=上限
		step = v02
		lower = strings.TrimSpace(row.Values[2])
		upper = strings.TrimSpace(row.Values[3])
		if lower == "" {
			lower = "0"
		}
		if upper == "" {
			upper = "0"
		}
	}

	return makeSingleConditionTree(paramCode, "mod_add", map[string]string{
		"v01": step,
		"v02": lower,
		"v03": upper,
	}), nil
}

// buildIncreasingTree 分层原码值连续增加或减小 → 单条件 increasing
// V01=parameterCode
func buildIncreasingTree(row MonitorJudgeRow) (*RuleNode, error) {
	paramCode := strings.TrimSpace(row.Values[0])
	if paramCode == "" {
		return nil, fmt.Errorf("趋势: VALUE01(参数编码)为空, JUG_CODE=%s", row.JugCode)
	}
	return makeSingleConditionTree(paramCode, "increasing", nil), nil
}

// buildMultiRangeTree 多参数状态检测 → GROUP(ALL) 包含多个条件
// VALUE 成对出现: (V01,V02), (V03,V04), ... 每对 = (paramCode, rangeSpec)
// rangeSpec 两种格式：
//   - 数值区间 "-50,50"          → operator=in_range, v01=-50, v02=50
//   - 离散状态 "0-断" / "1-使能" → operator=in_values, v01=0
func buildMultiRangeTree(row MonitorJudgeRow) (*RuleNode, error) {
	var children []RuleNode
	childIdx := 0

	for i := 0; i+1 < 20; i += 2 {
		paramCode := strings.TrimSpace(row.Values[i])
		specStr := strings.TrimSpace(row.Values[i+1])
		if paramCode == "" || specStr == "" {
			break
		}

		lower, upper, kind, ok := parseRangeSpec(specStr)
		if !ok {
			log.Warn("[JudgeRuleSync] 多参数状态检测: 跳过无法解析的规格 %q, JUG_CODE=%s", specStr, row.JugCode)
			continue
		}

		childIdx++
		op := "in_range"
		params := map[string]string{"v01": lower, "v02": upper}
		if kind == "enum" {
			op = "in_values"
			params = map[string]string{"v01": lower}
		}
		children = append(children, RuleNode{
			ID:   fmt.Sprintf("c%d", childIdx),
			Type: "CONDITION",
			Condition: &ConditionNode{
				Left:     LeftOperand{ParameterCode: paramCode},
				Operator: op,
				Params:   params,
			},
		})
	}

	if len(children) == 0 {
		return nil, fmt.Errorf("多参数状态检测: 无有效条件, JUG_CODE=%s", row.JugCode)
	}

	return &RuleNode{
		ID:   "root",
		Type: "GROUP",
		Group: &GroupNode{
			Connector: "ALL",
			Children:  children,
		},
	}, nil
}

// makeSingleConditionTree 构建单条件规则树（GROUP ALL 包裹一个 CONDITION）
func makeSingleConditionTree(paramCode, operator string, params map[string]string) *RuleNode {
	return &RuleNode{
		ID:   "root",
		Type: "GROUP",
		Group: &GroupNode{
			Connector: "ALL",
			Children: []RuleNode{
				{
					ID:   "c1",
					Type: "CONDITION",
					Condition: &ConditionNode{
						Left:     LeftOperand{ParameterCode: paramCode},
						Operator: operator,
						Params:   params,
					},
				},
			},
		},
	}
}

// extractLeadingNumber 从字符串开头提取数字（含负号和小数）
// "2-输出开" → "2", "1-FLASH区域2" → "1", "-50" → "-50"
func extractLeadingNumber(s string) string {
	return leadingNumberRe.FindString(s)
}

// parseRangeSpec 解析 multi_range 子条件规格：
//   - 数值区间 "-50,50"          → lower="-50", upper="50", kind="range"
//   - 离散状态 "0-断" / "1-使能" → lower=upper=N,  kind="enum"
// 返回 ok=false 表示无法识别（既不是合法区间也不是带状态名的离散值）
func parseRangeSpec(s string) (lower, upper, kind string, ok bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", "", "", false
	}
	// 1) 数值区间：必须含 "," 且两侧都是合法数字
	if idx := strings.Index(s, ","); idx > 0 {
		l := strings.TrimSpace(s[:idx])
		u := strings.TrimSpace(s[idx+1:])
		if l != "" && u != "" {
			if _, errL := strconv.ParseFloat(l, 64); errL == nil {
				if _, errU := strconv.ParseFloat(u, 64); errU == nil {
					return l, u, "range", true
				}
			}
		}
	}
	// 2) 离散状态 "N-状态名"：前面是数字 + '-' + 至少 1 个状态字符
	if v := leadingNumberRe.FindString(s); v != "" {
		rest := s[len(v):]
		if strings.HasPrefix(rest, "-") && len(rest) > 1 {
			if _, err := strconv.ParseFloat(v, 64); err == nil {
				return v, v, "enum", true
			}
		}
	}
	return "", "", "", false
}
