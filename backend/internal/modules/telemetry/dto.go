package telemetry

// ParamGroupRequest 参数包分组请求
type ParamGroupRequest struct {
	SatelliteIds []string `json:"satelliteIds" binding:"required,min=1"`
	Pkg          bool     `json:"pkg"`
}

// SystemClassGroup 系统类分组（对应 Java SystemClassGroup）
type SystemClassGroup struct {
	SysCode       string         `json:"sysCode"`
	PackageGroups []PackageGroup `json:"packageGroups"`
}

// PackageGroup 包分组（对应 Java PackageGroup）
type PackageGroup struct {
	PkgCode   string              `json:"pkgCode"`
	PkgId     map[string]string   `json:"pkgId"`    // satelliteID -> pkgID
	ParamList []PackageParamGroup `json:"paramList"`
}

// PackageParamGroup 包内参数分组（对应 Java PackageParamGroup）
type PackageParamGroup struct {
	Pc      string            `json:"pc"`      // param code
	Pn      string            `json:"pn"`      // param name
	ParamId map[string]string  `json:"paramId"` // satelliteID -> formattedParamId
}
