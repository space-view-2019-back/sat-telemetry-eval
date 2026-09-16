package paramsync

import "database/sql"

// ===== SQL Server 源数据模型 =====

// SatelliteStyleInfo 卫星+所属型号信息（主库查询结果）
// SatelliteStyleInfo 卫星+所属型号信息（主库查询结果）
type SatelliteStyleInfo struct {
	SatGUID   int64  // G_SATELITE.SATELITE_GUID（B_PARAM.PARENT_GUID 第1层过滤键）
	SatName   string // G_SATELITE.SATELITE_NAME
	SatCode   string // G_SATELITE.SATELITE_SERIALNUM（转字符串，用于 satelliteCode）
	StyleCode string // G_STYLE.STYLE_CODE（子库路由键）
}

// ParaClassRow B_PARA_CLASS 查询结果（参数包）
type ParaClassRow struct {
	ParaClassGUID int64          // B_PARA_CLASS.PARA_CLASS_GUID
	ClassName     string         // B_PARA_CLASS.CLASS_NAME（参数包编码，如 "AD"）
	ModifyDesc    sql.NullString // B_PARA_CLASS.MODIFY_DESC（参数包名称，如 "模拟量遥测包"）
}

// ParamRow B_PARAM 查询结果（轻量版）
// ParamRow B_PARAM 查询结果（轻量版）
type ParamRow struct {
	ParaCode      string         // B_PARAM.PARA_CODE
	ParaName      string         // B_PARAM.PARA_NAME
	ProcID        sql.NullInt64  // B_PARAM.PROC_ID
	ProcDesc      sql.NullString // B_PARAM.PROC_DESC
	ParaClassGUID sql.NullInt64  // B_PARAM.PARA_CLASS_GUID → B_PARA_CLASS.PARA_CLASS_GUID
	ParentGUID    int64          // B_PARAM.PARENT_GUID → G_SATELITE.SATELITE_GUID（所属卫星）
}

// ===== 推送 JSON 结构 =====

// SatelliteSyncData 推送请求体 — 单个卫星
type SatelliteSyncData struct {
	SatelliteName string        `json:"satelliteName"`
	SatelliteCode string        `json:"satelliteCode"`
	Source        int           `json:"source"`
	PackageList   []PackageSync `json:"packageList"`
}

// PackageSync 遥测包
type PackageSync struct {
	PackageCode string      `json:"packageCode"`
	PackageName string      `json:"packageName"`
	ParamList   []ParamSync `json:"paramList"`
}

// ParamSync 参数
type ParamSync struct {
	ParamCode string `json:"paramCode"`
	ParamName string `json:"paramName"`
	ProcId    int    `json:"procId"`
	ProcDesc  string `json:"procDesc"`
}
