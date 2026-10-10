package instructionsync

// ===== SQL Server 源数据模型 =====

// SatelliteSourceInfo 卫星 + 挂载信息（主库查询结果）
// 指令数据挂在批次（G_BATH）或卫星（G_SATELITE）上，
// 两者都作为 B_COMMAND.PARENT_GUID 的候选挂载键（与 paramsync 的两种挂载一致）。
type SatelliteSourceInfo struct {
	SatGUID   int64  // G_SATELITE.SATELITE_GUID
	SatName   string // G_SATELITE.SATELITE_NAME
	SatCode   string // G_SATELITE.SATELITE_CODE（用于 satelliteCode，与平台 b_satellite.satellite_code 口径一致）
	StyleCode string // G_STYLE.STYLE_CODE（子库路由键）
	BathGUID  int64  // 卫星所属批次 G_BATH.BATH_GUID；0 表示卫星直挂型号
}

// CommandRow B_COMMAND ⋈ B_CMD_CLASS 查询结果（指令 + 所属指令分类）
type CommandRow struct {
	ParentGUID int64  // B_COMMAND.PARENT_GUID（卫星 GUID 或批次 GUID，用于归组到具体卫星）
	GroupCode  string // B_CMD_CLASS.CMD_CLASS_NAME（指令组业务编码）
	GroupName  string // B_CMD_CLASS.CMD_CLASS_OTHERNAME（指令组名称）
	CmdCode    string // B_COMMAND.CMD_CODE
	CmdName    string // B_COMMAND.CMD_NAME
}

// ===== 推送 JSON 结构 =====
// 对齐平台 POST /api/v1/platform/satellite/instructions/sync
// （《卫星指令数据同步 API 开发文档》第 6 节）

// SyncInstructionsReq 卫星指令全量同步请求体（一次请求只含一颗卫星）
type SyncInstructionsReq struct {
	SatelliteName string         `json:"satelliteName"`
	SatelliteCode string         `json:"satelliteCode"`
	Source        int            `json:"source"`
	InsGroups     []InsGroupSync `json:"insGroups"`
}

// InsGroupSync 指令组
type InsGroupSync struct {
	InsGroupName string            `json:"insGroupName"`
	InsGroupCode string            `json:"insGroupCode"`
	Tags         int               `json:"tags"`
	Instructions []InstructionSync `json:"instructions"`
}

// InstructionSync 指令
type InstructionSync struct {
	InsName string `json:"insName"`
	InsCode string `json:"insCode"`
}
