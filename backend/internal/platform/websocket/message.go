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
// 合并自 MTP_SEND_COMMAND、MTP_COMMAND_CACK、MTP_JUDGE_RESULT 三路 Redis 消息
type InstructionData struct {
	WaterID           string                  `json:"waterId"`
	StarCode          string                  `json:"starCode"`
	StarName          string                  `json:"starName,omitempty"`
	CommandName       string                  `json:"commandName,omitempty"`
	UserName          string                  `json:"userName,omitempty"`
	CommandCode       string                  `json:"commandCode,omitempty"`
	CommandDataBlock  string                  `json:"commandDataBlock,omitempty"`
	SendCommandTime   string                  `json:"sendCommandTime,omitempty"`
	SendType          string                  `json:"sendType,omitempty"`
	CackDesc          string                  `json:"cackDesc,omitempty"`
	CackCommandTime   string                  `json:"cackCommandTime,omitempty"`
	CommandResult     *int                    `json:"commandResult,omitempty"`
	JudgeLogs         map[string]*JudgeLogData `json:"judgeLogs,omitempty"`
}

// JudgeLogData 判读日志（对应 Java InstructionJudgeLogs）
type JudgeLogData struct {
	WaterID         string `json:"waterId"`
	JudgeType       int    `json:"judgeType"`
	JudgeResultDesc string `json:"judgeResultDesc"`
	JudgeResult     int    `json:"judgeResult"`
	StarCode        string `json:"starCode"`
}

// FrameInterruptData 帧中断报警数据（对应 Redis 协议 MTP:TM:TM_FRAME:{serialNum}:FRAME_JUMP_ALERT）
type FrameInterruptData struct {
	StarCode     string `json:"starCode"`
	StarName     string `json:"starName"`
	AlertContent string `json:"alertContent"`
	FrameNum     int    `json:"frameNum"`
	AlertTime    string `json:"alertTime"`
	FrameHex     string `json:"frameHex,omitempty"`
	LastFrame    int    `json:"lastFrame,omitempty"`
	CurrFrame    int    `json:"currFrame,omitempty"`
	JumpTime     string `json:"jumpTime,omitempty"`
}

// PackageData 遥测包数据（对应 Java PushPackageDataVo）
type PackageData struct {
	SatelliteID string `json:"satelliteId"`
	PkgCode     string `json:"pkgCode"`
	Data        any    `json:"data"`
}
