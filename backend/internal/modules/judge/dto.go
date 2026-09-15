package judge

// ===== 请求 DTO =====

// CommandJudgeListRequest 指令关联判读参数列表请求
type CommandJudgeListRequest struct {
	StyleCode    string `form:"styleCode" binding:"required"`
	ParentGUID   int64  `form:"parentGUID"`
	CmdClassGUID int64  `form:"cmdClassGUID"`
	Page         int    `form:"page"`
	PageSize     int    `form:"pageSize"`
	Keyword      string `form:"keyword"`
}

// MonitorJudgeListRequest 常监视判读规则列表请求
type MonitorJudgeListRequest struct {
	StyleCode     string `form:"styleCode" binding:"required"`
	ParentGUID    int64  `form:"parentGUID"`
	ParaClassGUID int64  `form:"paraClassGUID"`
	Page          int    `form:"page"`
	PageSize      int    `form:"pageSize"`
	Keyword       string `form:"keyword"`
	Type          string `form:"type"` // usu, nocmd, 或空（全部）
}

// ===== 响应 DTO =====

// CommandJudgeListItem 指令关联判读参数列表项（按 CMD_GUID 分组聚合）
type CommandJudgeListItem struct {
	CmdGUID    int64  `json:"cmdGUID,string"`
	CmdCode    string `json:"cmdCode"`
	CmdName    string `json:"cmdName"`
	JudgeCodes string `json:"judgeCodes"` // 同指令下所有判据号逗号拼接
	JudgeCount int64  `json:"judgeCount,string"`
}

// JudgeDetailItem 判据详情项（单条 B_JUDGE 记录）
type JudgeDetailItem struct {
	JudgeGUID  int64             `json:"judgeGUID,string"`
	JudgeCode  string            `json:"judgeCode"`
	ExpText    string            `json:"expText"`
	TimeOut    string            `json:"timeOut"`
	PrenexFlag int64             `json:"prenexFlag,string"`
	IsEftSeq   int64             `json:"isEftSeq,string"`
	ItemDescs  string            `json:"itemDescs"`
	Items      []JudgeItemDetail `json:"items"`
}

// CommandJudgeDetail 指令关联判读详情（含判据列表）
type CommandJudgeDetail struct {
	CmdGUID int64             `json:"cmdGUID,string"`
	CmdCode string            `json:"cmdCode"`
	CmdName string            `json:"cmdName"`
	Judges  []JudgeDetailItem `json:"judges"`
}

// JudgeItemDetail 判读项详情
type JudgeItemDetail struct {
	GUID          int64             `json:"guid,string"`
	AlgorithmGUID int64             `json:"algorithmGUID,string"`
	AlgorithmName string            `json:"algorithmName"`
	ItemDesc      string            `json:"itemDesc"`
	Values        map[string]string `json:"values"`
	OrderBy       int64             `json:"orderBy,string"`
	InheritType   int64             `json:"inheritType,string"` // 继承类型：2000-共有，2001-私有
}

// MonitorJudgeListItem 常监视判读规则列表项
type MonitorJudgeListItem struct {
	GUID           int64  `json:"guid,string"`
	JugCode        string `json:"jugCode"`
	JugDesc        string `json:"jugDesc"`
	AlgorithmName  string `json:"algorithmName"`
	Type           string `json:"type"` // usu 或 nocmd
	JudgeClassName string `json:"judgeClassName"`
	TimeOut        string `json:"timeOut"`
	AlgGUID        int64  `json:"-"`
	JudgeClassGUID int64  `json:"-"`
}

// AlgorithmDTO 算法信息
type AlgorithmDTO struct {
	AlgorithmGUID    int64  `json:"algorithmGUID,string"`
	AlgorithmName    string `json:"algorithmName"`
	AlgorithmFun     string `json:"algorithmFun"`
	AlgorithmUseType int64  `json:"algorithmUseType,string"`
	AlgorithmDesc    string `json:"algorithmDesc"`
}

// PaginatedResponse 通用分页响应
type PaginatedResponse struct {
	Items    any   `json:"items"`
	Total    int64 `json:"total,string"`
	Page     int   `json:"page"`
	PageSize int   `json:"pageSize"`
}

// DataVersion 数据版本（对应 B_JUDGE.PARENT_GUID 分组）
type DataVersion struct {
	ParentGUID int64  `json:"parentGUID,string"`
	Label      string `json:"label"`
}

// ParaClassGroup 参数包分组（系统分类 → 参数包列表，树形结构）
type ParaClassGroup struct {
	SysClassGUID int64          `json:"sysClassGUID,string"`
	SysClassName string         `json:"sysClassName"`
	SysClassCode string         `json:"sysClassCode"`
	Children     []ParaClassDTO `json:"children"`
}

// ParaClassDTO 参数包选项
type ParaClassDTO struct {
	ParaClassGUID int64  `json:"paraClassGUID,string"`
	ClassName     string `json:"className"`
	ModifyDesc    string `json:"modifyDesc"`
}

// CmdClassGroup 指令分类分组（系统分类 → 指令分类列表，树形结构）
type CmdClassGroup struct {
	SysClassGUID int64         `json:"sysClassGUID,string"`
	SysClassName string        `json:"sysClassName"`
	SysClassCode string        `json:"sysClassCode"`
	Children     []CmdClassDTO `json:"children"`
}

// CmdClassDTO 指令分类选项
type CmdClassDTO struct {
	CmdClassGUID int64  `json:"cmdClassGUID,string"`
	ClassName    string `json:"className"` // CMD_CLASS_NAME (分类代号)
	OtherName    string `json:"otherName"` // CMD_CLASS_OTHERNAME (指令分类名称)
}

// VersionTreeNode 版本树节点（G_STYLE → G_BATH → G_SATELLITE 级联选择器）
type VersionTreeNode struct {
	Label    string `json:"label"`
	Value    string `json:"value"`
	NodeType string `json:"nodeType"` // "bath" or "satellite"
	IsLeaf   bool   `json:"isLeaf"`
}

// ===== 参数判读规则（daily-report 规则页，参数视角聚合） =====

// ParamRuleListRequest 参数判读规则列表请求
type ParamRuleListRequest struct {
	StyleCode     string `form:"styleCode" binding:"required"`
	ParentGUID    int64  `form:"parentGUID"`    // 数据版本（卫星/型号级 GUID），强烈建议传，否则型号级+卫星级双份数据会翻倍
	ParaClassGUID int64  `form:"paraClassGUID"` // 参数包 GUID（B_PARA_CLASS），仅返回该包内参数的规则；0=不过滤
	Page          int    `form:"page"`
	PageSize      int    `form:"pageSize"` // 0=默认20，正数上限100（禁止一次读取全集）
	Keyword       string `form:"keyword"`  // 匹配参数代号/参数名/指令代号/指令名/判据号
}

// ParamRuleItem 参数判读规则项（B_JUDGE_ITEM 参数视角聚合）
type ParamRuleItem struct {
	ItemGUID      int64             `json:"itemGUID,string"`
	ParaCode      string            `json:"paraCode"`             // VALUE01
	ParaName      string            `json:"paraName"`             // B_PARAM.PARA_NAME（LEFT JOIN，可能为空）
	ParaUnit      string            `json:"paraUnit"`             // B_PARAM.PARA_UNIT（LEFT JOIN，可能为空）
	ParaClassGUID int64             `json:"paraClassGUID,string"` // B_PARAM.PARA_CLASS_GUID（参数包归属，0=无归属）
	AlgorithmGUID int64             `json:"algorithmGUID,string"`
	AlgorithmName string            `json:"algorithmName"` // Service 层填充（主库 B_ALGORITHM）
	JudgeGUID     int64             `json:"judgeGUID,string"`
	JudgeCode     string            `json:"judgeCode"`
	CmdCode       string            `json:"cmdCode"`
	CmdName       string            `json:"cmdName"`
	TimeOut       string            `json:"timeout"` // 毫秒
	IsEftSeq      int64             `json:"isEftSeq,string"`
	PrenexFlag    int64             `json:"prenexFlag,string"`
	Values        map[string]string `json:"values"` // VALUE01~VALUE20 中的非空项
	ItemDesc      string            `json:"itemDesc"`
	OrderBy       int64             `json:"orderBy,string"`
}

// ===== 遥测参数目录（B_PARAM，供日报「星上软件版本」等按代号勾选） =====

// ParamListRequest 参数目录列表请求
type ParamListRequest struct {
	StyleCode     string `form:"styleCode" binding:"required"`
	ParentGUID    int64  `form:"parentGUID" binding:"required"` // 卫星/数据版本 GUID
	ParaClassGUID int64  `form:"paraClassGUID"`                 // 参数包；0=不过滤
	Page          int    `form:"page"`
	PageSize      int    `form:"pageSize"` // 0=默认20，上限100
	Keyword       string `form:"keyword"`  // 匹配参数代号/参数名（在 versionOnly 集合内二次过滤）
	// VersionOnly=true 时仅返回名称含「版本」的参数（日报星上软件版本勾选，禁止扫到全库）
	VersionOnly bool `form:"versionOnly"`
	// SoftwareCategory：CPU软件 | FPGA；仅 versionOnly 时生效，按名称启发式过滤
	SoftwareCategory string `form:"softwareCategory"`
}

// ParamItem 遥测参数目录项（按 PARA_CODE 去重）
type ParamItem struct {
	ParaCode      string `json:"paraCode"`
	ParaName      string `json:"paraName"`
	ParaUnit      string `json:"paraUnit"`
	ParaClassGUID int64  `json:"paraClassGUID,string"`
}
