package judgerulesync

import "database/sql"

// ===== SQL Server 源数据模型 =====

// SatelliteStyleInfo 卫星+所属型号信息（主库查询结果）
type SatelliteStyleInfo struct {
	SatGUID   int64  // G_SATELITE.SATELITE_GUID（B_USU_JUDGE/B_NOCMD_JUDGE.PARENT_GUID 的过滤键）
	SatName   string // G_SATELITE.SATELITE_NAME
	SatCode   string // G_SATELITE.SATELITE_SERIALNUM（转字符串，用于 satelliteCode）
	StyleCode string // G_STYLE.STYLE_CODE（子库路由键）
}

// AlgorithmInfo B_ALGORITHM 算法定义（主库）
type AlgorithmInfo struct {
	AlgorithmGUID int64
	AlgorithmName string
	AlgorithmFun  string
}

// CodecInfo B_CODEC 行（主库 HT2_GLOBAL），帧中断计算所需字段
// B_CODEC 表结构：CODEC_GUID, CODEC_NAME, PARENT_GUID, CODEC_KEY,
// CODEC_VALUE_TYPE, CODEC_VALUE, CODEC_DESC, UPDATE_TIME, UPDATEUSER_GUID, codec_type
// 与帧中断相关的 CODEC_KEY：
//   - TM_NUMPOS  : 帧计数位置（0-Base）
//   - TM_PERIOD  : 帧计数周期（mod 域长度）
//   - TM_HEAD    : 帧头标识字节（hex 串，备用）
//   - TM_LEN     : 整帧长度（备用）
type CodecInfo struct {
	SatGUID  int64  // PARENT_GUID（卫星 GUID）
	TMNumPos int    // CODEC_KEY = 'TM_NUMPOS' → 帧计数位置（0-Base）
	TMPeriod int    // CODEC_KEY = 'TM_PERIOD' → 帧计数周期（决定 mod 域长度）
}

// ParaClassRow B_PARA_CLASS 行（子库），常监视判读规则左侧包
type ParaClassRow struct {
	ParaClassGUID int64  // PARA_CLASS_GUID
	ClassName     string // CLASS_NAME（包的 code，发布接口 parameterCode 用此值）
	ModifyDesc    string // MODIFY_DESC（包名，仅用于日志诊断）
}

// MonitorJudgeRow 常监视判读规则行（B_USU_JUDGE / B_NOCMD_JUDGE 统一结构）
type MonitorJudgeRow struct {
	GUID       int64           // GU_ID
	ParentGUID int64           // PARENT_GUID → G_SATELITE.SATELITE_GUID
	JugCode    string          // JUG_CODE
	AlgGUID    int64           // ALG_GUID → B_ALGORITHM.ALGORITHM_GUID
	JugDesc    string          // JUG_DESC
	TimeOut    sql.NullInt64   // TIME_OUT（仅 B_NOCMD_JUDGE 有）
	Values     [20]string      // VALUE01~VALUE20
	SourceType string          // "usu" 或 "nocmd"
}

// ===== 判读规则发布 API 请求/响应结构 =====

// PublishRuleReq 判读规则发布接口请求体
type PublishRuleReq struct {
	RuleID           string    `json:"ruleId"`
	RuleCode         string    `json:"ruleCode,omitempty"`
	RuleName         string    `json:"ruleName"`
	Priority         int       `json:"priority"`
	MissingDataPolicy string   `json:"missingDataPolicy"`
	RuleTree         *RuleNode `json:"ruleTree"`
	SatelliteCode    string    `json:"satelliteCode"`
}

// RuleNode 条件树节点（GROUP 或 CONDITION）
type RuleNode struct {
	ID        string         `json:"id"`
	Type      string         `json:"type"`
	Negated   bool           `json:"negated,omitempty"`
	Group     *GroupNode     `json:"group,omitempty"`
	Condition *ConditionNode `json:"condition,omitempty"`
}

// GroupNode 分组节点
type GroupNode struct {
	Connector string     `json:"connector"`
	Children  []RuleNode `json:"children"`
}

// ConditionNode 条件节点
type ConditionNode struct {
	Left     LeftOperand        `json:"left"`
	Operator string             `json:"operator"`
	Params   map[string]string  `json:"params,omitempty"`
}

// LeftOperand 左操作数
type LeftOperand struct {
	ParameterCode string `json:"parameterCode"`
}

// PublishRuleResult 判读规则发布接口响应
type PublishRuleResult struct {
	Valid            bool     `json:"valid"`
	Errors           []string `json:"errors,omitempty"`
	RuleID           int64    `json:"ruleId,omitempty"`
	RevisionID       int64    `json:"revisionId,omitempty"`
	RetiredRevisionID int64   `json:"retiredRevisionId,omitempty"`
}
