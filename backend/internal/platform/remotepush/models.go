package remotepush

import "encoding/json"

// 本文件定义远程批量写入接口的请求体结构，以及 Redis 订阅消息的原始结构。
//
// 目标接口（基础地址默认 http://127.0.0.1:8001）：
//   - 遥测帧批量写入：POST /api/v1/platform/telemetry/frame/batch
//   - 遥测包批量写入：POST /api/v1/platform/telemetry/package/batch
//   - 遥测参数批量写入：POST /api/v1/platform/telemetry/param/batch

// batchRequest 批量写入请求体外层包装。
// 目标接口的请求体是对象而非裸数组：{"dataList": [ ... ]}
type batchRequest struct {
	DataList interface{} `json:"dataList"`
}

// FrameBatchItem 遥测帧批量写入项。
// Data 为目标接口约定的帧数据原文（hex 十六进制字符串），原样透传上游 tmFrameData，不做编码转换。
type FrameBatchItem struct {
	SatelliteCode string `json:"satelliteCode"`
	Source        int    `json:"source"`
	InsertTime    string `json:"insertTime"`
	SatelliteTime string `json:"satelliteTime"`
	Seq           int64  `json:"seq"`
	Data          string `json:"data"`
}

// PackageBatchItem 遥测包批量写入项。
// Data 为目标接口约定的包数据原文（hex 十六进制字符串），原样透传上游 tmPkgData，不做编码转换。
type PackageBatchItem struct {
	SatelliteCode string `json:"satelliteCode"`
	PackageCode   string `json:"packageCode"`
	Source        int    `json:"source"`
	Type          int    `json:"type"`
	InsertTime    string `json:"insertTime"`
	SatelliteTime string `json:"satelliteTime"`
	Data          string `json:"data"`
}

// ParamBatchItem 遥测参数批量写入项。
// Data 为目标接口约定的工程值，JSON Number（不加引号），取上游 engValue；engValue 缺失时回退 valueDesc。
type ParamBatchItem struct {
	SatelliteCode string      `json:"satelliteCode"`
	ParaCode      string      `json:"paraCode"`
	Source        int         `json:"source"`
	Type          int         `json:"type"`
	InsertTime    string      `json:"insertTime"`
	SatelliteTime string      `json:"satelliteTime"`
	Data          json.Number `json:"data"`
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
// EngValue 为工程值（数字或数字字符串）。用 interface{} 承接，避免上游下发非数值时整个消息解析失败。
// rawValue/valueDesc 等字段推送侧不再使用，故不声明。
type paramPayloadItem struct {
	StarCode   interface{} `json:"starCode"`
	ParamCode  string      `json:"paramCode"`
	EngValue   interface{} `json:"engValue"`
	GatherTime string      `json:"gatherTime"`
}
