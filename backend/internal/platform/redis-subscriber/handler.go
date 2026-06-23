package redissubscriber

import (
	"encoding/json"
	"strings"
	"time"

	ws "sat-telemetry-eval/backend/internal/platform/websocket"
)

// extractSatelliteID 从 channel 名称中提取卫星序列号
// Channel 格式: MTP:TM:TM_PARAM:{serialNum}:ALL:{48|49}
func extractSatelliteID(channel string) string {
	parts := strings.Split(channel, ":")
	// 大多数通道的 serialNum 在第 4 段 (index 3)
	if len(parts) > 3 {
		return parts[3]
	}
	return ""
}

func (s *Subscriber) handleTmParam(channel, payload string) {
	satID := extractSatelliteID(channel)

	// 推送为 CustomParam (type 5)
	s.hub.BroadcastToSubscribedClients(satID, ws.MsgTypeCustomParam, json.RawMessage(payload))

	// 同时推送为 PackageData (type 4) 或 DelayedPkgData (type 41)
	// 根据 channel 后缀判断是否为延时数据
	if strings.HasSuffix(channel, "49") {
		s.hub.BroadcastToSubscribedClients(satID, ws.MsgTypeDelayedPkgData, json.RawMessage(payload))
	} else {
		s.hub.BroadcastToSubscribedClients(satID, ws.MsgTypePackageData, json.RawMessage(payload))
	}
}

func (s *Subscriber) handleTmFrame(channel, payload string) {
	satID := extractSatelliteID(channel)
	s.hub.BroadcastToSubscribedClients(satID, ws.MsgTypeFrame, json.RawMessage(payload))
}

func (s *Subscriber) handleFrameJumpAlert(channel, payload string) {
	satID := extractSatelliteID(channel)
	s.hub.BroadcastToSubscribedClients(satID, ws.MsgTypeFrameJumpAlert, json.RawMessage(payload))
}

func (s *Subscriber) handleTmPackage(channel, payload string) {
	satID := extractSatelliteID(channel)
	// 根据 channel 模式判断是否为延时包
	if strings.Contains(channel, "49") {
		s.hub.BroadcastToSubscribedClients(satID, ws.MsgTypeDelayedPackage, json.RawMessage(payload))
	} else {
		s.hub.BroadcastToSubscribedClients(satID, ws.MsgTypeTelemetryPackage, json.RawMessage(payload))
	}
}

func (s *Subscriber) handleCommand(channel, payload string) {
	satID := extractSatelliteID(channel)
	data := ws.InstructionData{
		SatelliteID: satID,
		Content:     payload,
		Time:        time.Now().Format(time.RFC3339),
	}
	s.hub.BroadcastToSubscribedClients(satID, ws.MsgTypeInstruction, data)
}

func (s *Subscriber) handleCommandCack(channel, payload string) {
	satID := extractSatelliteID(channel)
	data := ws.InstructionData{
		SatelliteID: satID,
		Content:     payload,
		Time:        time.Now().Format(time.RFC3339),
	}
	s.hub.BroadcastToSubscribedClients(satID, ws.MsgTypeInstruction, data)
}

func (s *Subscriber) handleJudgeResult(channel, payload string) {
	satID := extractSatelliteID(channel)
	data := ws.InstructionData{
		SatelliteID: satID,
		Content:     payload,
		Time:        time.Now().Format(time.RFC3339),
	}
	s.hub.BroadcastToSubscribedClients(satID, ws.MsgTypeInstruction, data)
}
