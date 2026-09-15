package judgerulesync

import "database/sql"

// ===== SQL Server 源数据模型 =====

// SatelliteStyleInfo 卫星+所属型号信息（主库查询结果）
type SatelliteStyleInfo struct {
	SatGUID   int64  // G_SATELITE.SATELITE_GUID（B_USU_JUDGE/B_NOCMD_JUDGE.PARENT_GUID 的过滤键）
	SatName   string // G_SATELITE.SATELITE_NAME
	SatCode   string // G_SATELITE.SATELITE_CODE
	StyleCode string // G_STYLE.STYLE_CODE（子库路由键）
}

// AlgorithmInfo B_ALGORITHM 算法定义（主库）
type AlgorithmInfo struct {
	AlgorithmGUID int64
	AlgorithmName string
	AlgorithmFun  string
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
	RuleCode         string    `json:"ruleCode"`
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
	RuleID           string   `json:"ruleId,omitempty"`
	RevisionID       string   `json:"revisionId,omitempty"`
	RetiredRevisionID string  `json:"retiredRevisionId,omitempty"`
}
