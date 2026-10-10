package remotepush

// 本文件定义远程批量写入接口的请求体结构，以及 Redis 订阅消息的原始结构。
//
// 目标接口（基础地址默认 http://127.0.0.1:8001）：
//   - 遥测帧批量写入：POST /api/v1/platform/telemetry/frame/batch
//   - 遥测包批量写入：POST /api/v1/platform/telemetry/package/batch
//   - 遥测参数批量写入：POST /api/v1/platform/telemetry/param/batch

// FrameBatchItem 遥测帧批量写入项
type FrameBatchItem struct {
	SatelliteCode string `json:"satelliteCode"`
	Source        int    `json:"source"`
	InsertTime    string `json:"insertTime"`
	SatelliteTime string `json:"satelliteTime"`
	Seq           int64  `json:"seq"`
	Data          string `json:"data"`
}

// PackageBatchItem 遥测包批量写入项
type PackageBatchItem struct {
	SatelliteCode string `json:"satelliteCode"`
	PackageCode   string `json:"packageCode"`
	Source        int    `json:"source"`
	Type          int    `json:"type"`
	InsertTime    string `json:"insertTime"`
	SatelliteTime string `json:"satelliteTime"`
	Data          string `json:"data"`
}

// ParamBatchItem 遥测参数批量写入项
type ParamBatchItem struct {
	SatelliteCode string  `json:"satelliteCode"`
	ParaCode      string  `json:"paraCode"`
	Source        int     `json:"source"`
	Type          int     `json:"type"`
	InsertTime    string  `json:"insertTime"`
	SatelliteTime string  `json:"satelliteTime"`
	Data          float64 `json:"data"`
}

// framePayload Redis TM_FRAME 通道消息体（对应上游 TelemetryFrameData）
type framePayload struct {
	StarCode    interface{} `json:"starCode"`
	TmFrameData string      `json:"tmFrameData"`
	GatherTime  string      `json:"gatherTime"`
	StarTime    int64       `json:"starTime"`
	FrameGuid   int64       `json:"frameGuid"`
	DataSource  string      `json:"dataSource"`
	CrcResult   int         `json:"crcResult"`
	TestLevel   string      `json:"testLevel"`
}

// packagePayload Redis TM_PACKAGE 通道消息体
type packagePayload struct {
	StarCode   interface{} `json:"starCode"`
	TmPkgData  string      `json:"tmPkgData"`
	GatherTime string      `json:"gatherTime"`
}

// paramPayload Redis TM_PARAM 通道消息体
type paramPayload struct {
	StarCode  interface{}        `json:"starCode"`
	BatchData []paramPayloadItem `json:"batchData"`
}

// paramPayloadItem TM_PARAM 批量数据中的单个参数（对应上游 AitParamVO）
type paramPayloadItem struct {
	StarCode   interface{} `json:"starCode"`
	ParamCode  string      `json:"paramCode"`
	RawValue   string      `json:"rawValue"`
	ValueDesc  string      `json:"valueDesc"`
	GatherTime string      `json:"gatherTime"`
}
