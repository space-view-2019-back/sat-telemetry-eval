package websocket

import "encoding/json"

// 消息类型常量（对应 Java AitWebSocketTypeEnum）
const (
	MsgTypeHeartbeat        = 0  // 心跳
	MsgTypeInstruction      = 1  // 指令(监视信息)
	MsgTypeTelemetryPackage = 2  // 遥测包
	MsgTypeFrame            = 3  // 遥测帧
	MsgTypePackageData      = 4  // 包数据
	MsgTypeCustomParam      = 5  // 自定义参数
	MsgTypeFrameJumpAlert   = 6  // 帧中断报警
	MsgTypeVersionLog       = 7  // 版本日志
	MsgTypeDelayedPackage   = 21 // 延时遥测包
	MsgTypeDelayedPkgData   = 41 // 延时包数据
)

// ClientMessage 客户端发送的消息
type ClientMessage struct {
	Type   int             `json:"type"`
	Params json.RawMessage `json:"params"`
}

// ServerMessage 服务端推送的消息
type ServerMessage struct {
	Type int `json:"type"`
	Data any `json:"data"`
}

// InstructionData 监视信息数据（对应 Java InstructionLogs）
type InstructionData struct {
	SatelliteID string `json:"satelliteId"`
	Content     string `json:"content"`
	Time        string `json:"time"`
}

// FrameInterruptData 帧中断报警数据
type FrameInterruptData struct {
	SatelliteID string `json:"satelliteId"`
	FrameNum    int64  `json:"frameNum"`
	Time        string `json:"time"`
}

// PackageData 遥测包数据（对应 Java PushPackageDataVo）
type PackageData struct {
	SatelliteID string `json:"satelliteId"`
	PkgCode     string `json:"pkgCode"`
	Data        any    `json:"data"`
}
