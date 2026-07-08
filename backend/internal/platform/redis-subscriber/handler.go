package redissubscriber

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"

	ws "sat-telemetry-eval/backend/internal/platform/websocket"
)

// commandCache 指令数据缓存，按 waterId 合并 SEND_COMMAND + CACK + JUDGE_RESULT
// 对应 Java: ServiceUtil.satelliteCommandMap + putCommand() 逻辑
type commandCache struct {
	mu       sync.RWMutex
	commands map[string]*ws.InstructionData // waterId -> merged InstructionData
}

func newCommandCache() *commandCache {
	return &commandCache{
		commands: make(map[string]*ws.InstructionData),
	}
}

// get 获取指令数据副本
func (c *commandCache) get(waterId string) *ws.InstructionData {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if data, ok := c.commands[waterId]; ok {
		copy := *data
		return &copy
	}
	return nil
}

// getOrCreate 获取或创建指令数据
func (c *commandCache) getOrCreate(waterId, starCode string) *ws.InstructionData {
	c.mu.Lock()
	defer c.mu.Unlock()
	if data, ok := c.commands[waterId]; ok {
		return data
	}
	data := &ws.InstructionData{
		WaterID:  waterId,
		StarCode: starCode,
	}
	c.commands[waterId] = data
	return data
}

// mergeSendCommand 合并发送指令数据（对应 Java copyBasic）
func (c *commandCache) mergeSendCommand(payload map[string]interface{}) *ws.InstructionData {
	waterId, _ := payload["waterId"].(string)
	starCode := toStarCodeString(payload["starCode"])
	if waterId == "" {
		return nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	data, exists := c.commands[waterId]
	if !exists {
		data = &ws.InstructionData{
			WaterID:  waterId,
			StarCode: starCode,
		}
		c.commands[waterId] = data
	}

	// copyBasic: 覆盖基本字段
	data.StarCode = starCode
	if v, ok := payload["starName"].(string); ok {
		data.StarName = v
	}
	if v, ok := payload["commandName"].(string); ok {
		data.CommandName = v
	}
	if v, ok := payload["userName"].(string); ok {
		data.UserName = v
	}
	if v, ok := payload["commandCode"].(string); ok {
		data.CommandCode = v
	}
	if v, ok := payload["commandDataBlock"].(string); ok {
		data.CommandDataBlock = v
	}
	if v, ok := payload["sendCommandTime"].(string); ok {
		data.SendCommandTime = v
	}
	if v, ok := payload["sendType"].(string); ok {
		data.SendType = v
	}

	copy := *data
	return &copy
}

// mergeCommandCack 合并指令确认数据（对应 Java copyAck）
func (c *commandCache) mergeCommandCack(payload map[string]interface{}) *ws.InstructionData {
	waterId, _ := payload["waterId"].(string)
	starCode := toStarCodeString(payload["starCode"])
	if waterId == "" {
		return nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	data, exists := c.commands[waterId]
	if !exists {
		data = &ws.InstructionData{
			WaterID:  waterId,
			StarCode: starCode,
		}
		c.commands[waterId] = data
	}

	// copyAck: 覆盖确认字段
	if v, ok := payload["cackDesc"].(string); ok {
		data.CackDesc = v
	}
	if v, ok := payload["cackCommandTime"].(string); ok {
		data.CackCommandTime = v
	}
	if v, ok := payload["commandResult"].(float64); ok {
		result := int(v)
		data.CommandResult = &result
	}
	if v, ok := payload["commandCode"].(string); ok {
		data.CommandCode = v
	}
	if v, ok := payload["commandDataBlock"].(string); ok {
		data.CommandDataBlock = v
	}

	copy := *data
	return &copy
}

// mergeJudgeResult 合并判读结果（对应 Java addLogs）
func (c *commandCache) mergeJudgeResult(payload map[string]interface{}) *ws.InstructionData {
	waterId, _ := payload["waterId"].(string)
	starCode := toStarCodeString(payload["starCode"])
	if waterId == "" {
		return nil
	}

	judgeType, _ := payload["judgeType"].(float64)
	judgeResultDesc, _ := payload["judgeResultDesc"].(string)
	judgeResult, _ := payload["judgeResult"].(float64)

	c.mu.Lock()
	defer c.mu.Unlock()

	data, exists := c.commands[waterId]
	if !exists {
		// 对应 Java: judgeResult 到达时如果无父 InstructionLogs，创建一个 error=true 的空壳
		data = &ws.InstructionData{
			WaterID:  waterId,
			StarCode: starCode,
		}
		c.commands[waterId] = data
	}

	if data.JudgeLogs == nil {
		data.JudgeLogs = make(map[string]*ws.JudgeLogData)
	}

	judgeTypeStr := fmt.Sprintf("%d", int(judgeType))
	data.JudgeLogs[judgeTypeStr] = &ws.JudgeLogData{
		WaterID:         waterId,
		JudgeType:       int(judgeType),
		JudgeResultDesc: judgeResultDesc,
		JudgeResult:     int(judgeResult),
		StarCode:        starCode,
	}

	copy := *data
	return &copy
}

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

// unwrapJSONString 解析双重编码的 JSON 字符串
// 对应 Java: objectMapper.readValue(payload, String.class)
// Redis 消息格式为 JSON 字符串字面量: "{\"starCode\":\"123\",...}"
// 返回解包后的内层 JSON 字符串
func unwrapJSONString(payload string) (string, error) {
	var s string
	if err := json.Unmarshal([]byte(payload), &s); err != nil {
		// 如果不是 JSON 字符串，说明 payload 已经是原始 JSON 对象，直接返回
		return payload, nil
	}
	return s, nil
}

// toStarCodeString 将 starCode（可能是 float64、int、int64 或 string）转为字符串
func toStarCodeString(v interface{}) string {
	if v == nil {
		return ""
	}
	switch val := v.(type) {
	case string:
		return val
	case float64:
		return fmt.Sprintf("%d", int(val))
	case int:
		return fmt.Sprintf("%d", val)
	case int64:
		return fmt.Sprintf("%d", val)
	default:
		// 尝试使用 fmt 转换
		return fmt.Sprintf("%v", v)
	}
}

// Handler Redis 消息处理器
type Handler struct {
	hub        *ws.Hub
	cache      *commandCache
	frameCache *FrameCache
}

// NewHandler 创建 Handler 实例
func NewHandler(hub *ws.Hub) *Handler {
	return &Handler{
		hub:   hub,
		cache: newCommandCache(),
	}
}

// SetFrameCache 设置帧数据缓存（在 Subscriber 初始化后调用）
func (h *Handler) SetFrameCache(fc *FrameCache) {
	h.frameCache = fc
}

// tmParamPayload Redis TM_PARAM 消息结构
type tmParamPayload struct {
	StarCode  interface{} `json:"starCode"`
	BatchData []tmParamItem `json:"batchData"`
}

// tmParamItem TM_PARAM 批量数据中的单个参数（对应 Java AitParamVO）
type tmParamItem struct {
	StarCode   interface{} `json:"starCode"`
	ParamCode  string      `json:"paramCode"`
	RawValue   string      `json:"rawValue"`
	ValueDesc  string      `json:"valueDesc"`
	GatherTime string      `json:"gatherTime"`
}

// pkgBroadcastData 发送给前端的包数据格式（对应 Java PushPackageDataVo）
type pkgBroadcastData struct {
	PackageID     string           `json:"packageId"`
	SatelliteTime string           `json:"satelliteTime"`
	ParamDataList []pkgParamValue  `json:"paramDataList"`
}

// pkgParamValue 发送给前端的参数值格式（对应 Java PushParamDataVo）
type pkgParamValue struct {
	ParamID    string `json:"paramId"`
	RawValue   string `json:"rawValue"`
	ParamValue string `json:"paramValue"`
	Error      bool   `json:"error"`
}

// getPkgCodeFromParamCode 从参数编码提取包编码（取前2个字符）
// 对应 Java: Param.getPKGCode() 和 B_PARA_CLASS.CLASS_NAME
func getPkgCodeFromParamCode(paramCode string) string {
	if len(paramCode) >= 2 {
		return paramCode[:2]
	}
	return paramCode
}

func (h *Handler) handleTmParam(channel, payload string) {
	satID := extractSatelliteID(channel)

	isDelayed := strings.HasSuffix(channel, "49")
	msgType := ws.MsgTypeTelemetryPackage
	if isDelayed {
		msgType = ws.MsgTypeDelayedPackage
	}

	// Redis 消息是双重编码的 JSON 字符串（对应 Java objectMapper.readValue(payload, String.class)）
	// 先解析外层 JSON 字符串，得到内层 JSON 对象字符串
	jsonData, err := unwrapJSONString(payload)
	if err != nil {
		log.Printf("[Redis] handleTmParam: 解析外层JSON字符串失败: %v", err)
		h.hub.BroadcastToSubscribedClients(satID, msgType, json.RawMessage(payload))
		return
	}

	// 解析内层 JSON 对象
	var tmParam tmParamPayload
	if err := json.Unmarshal([]byte(jsonData), &tmParam); err != nil {
		log.Printf("[Redis] handleTmParam: 解析JSON对象失败: %v", err)
		h.hub.BroadcastToSubscribedClients(satID, msgType, json.RawMessage(jsonData))
		return
	}

	starCode := toStarCodeString(tmParam.StarCode)
	if starCode == "" {
		starCode = satID
	}

	// 取第一条数据的采集时间作为 satelliteTime（对应 Java: first.getGatherTime()）
	satelliteTime := ""
	if len(tmParam.BatchData) > 0 {
		satelliteTime = tmParam.BatchData[0].GatherTime
		if len(satelliteTime) > 19 {
			satelliteTime = satelliteTime[:19]
		}
	}

	// 按 paramCode 前缀分组（对应 Java: Param.getPKGCode()）
	// packageId 格式: {starCode}_{pkgKey}（对应 Java AitParamVO.packageId()）
	groups := make(map[string][]pkgParamValue)
	packageIDs := make(map[string]string) // pkgCode -> packageId
	for _, item := range tmParam.BatchData {
		// 使用 item 的 starCode（对应 Java AitParamVO.getStarCode()）
		itemStarCode := toStarCodeString(item.StarCode)
		if itemStarCode == "" {
			itemStarCode = starCode
		}
		pkgCode := getPkgCodeFromParamCode(item.ParamCode)
		packageID := fmt.Sprintf("%s_%s", itemStarCode, pkgCode)
		packageIDs[pkgCode] = packageID

		// paramId 格式: {starCode}_{pkgKey}_{paramCode}（对应 Java AitParamVO.paramId()）
		paramID := fmt.Sprintf("%s_%s", packageID, item.ParamCode)
		groups[pkgCode] = append(groups[pkgCode], pkgParamValue{
			ParamID:    paramID,
			RawValue:   item.RawValue,
			ParamValue: item.ValueDesc,
		})
	}

	// 按包分组广播，每个包一个独立消息
	for pkgCode, params := range groups {
		pkgData := pkgBroadcastData{
			PackageID:     packageIDs[pkgCode],
			SatelliteTime: satelliteTime,
			ParamDataList: params,
		}
		// type=2 (TelemetryPackage) 或 type=21 (DelayedPackage): 按卫星ID广播
		h.hub.BroadcastToSubscribedClients(satID, msgType, pkgData)

		// 仅对 realtime (48) 类型的数据包，将每个参数单独广播为 CustomParam (type=5)
		// 对应 Java RedisMessageReceiver.handleTmParam() 中的 CUSTOM_PARAM 广播逻辑
		if !isDelayed {
			for _, param := range params {
				customParamData := map[string]interface{}{
					"paramId":      param.ParamID,
					"rawValue":     param.RawValue,
					"paramValue":   param.ParamValue,
					"satelliteTime": satelliteTime,
					"error":        param.Error,
				}
				log.Printf("[Redis] CustomParam广播: paramID=%s, rawValue=%s, paramValue=%s", param.ParamID, param.RawValue, param.ParamValue)
				h.hub.BroadcastCustomParam(param.ParamID, customParamData)
			}
		}
	}
}

func (h *Handler) handleTmFrame(channel, payload string) {
	if h.frameCache == nil {
		log.Printf("[Redis] handleTmFrame: FrameCache 未初始化，使用透传模式")
		satID := extractSatelliteID(channel)
		h.hub.BroadcastToSubscribedClients(satID, ws.MsgTypeFrame, json.RawMessage(payload))
		return
	}
	h.frameCache.ParseAndBroadcastFrame(h.hub, channel, payload)
}

func (h *Handler) handleFrameJumpAlert(channel, payload string) {
	satID := extractSatelliteID(channel)
	h.hub.BroadcastToSubscribedClients(satID, ws.MsgTypeFrameJumpAlert, json.RawMessage(payload))
}

// extractPkgCodeFromChannel 从 TM_PACKAGE channel 中提取包编码
// Channel 格式: MTP:TM:TM_PACKAGE:{serialNum}:{pkgKey}:{48|49}
// 返回 packageId = {serialNum}_{pkgKey}，例如 "1245707_AS"
func extractPkgCodeFromChannel(channel string) string {
	parts := strings.Split(channel, ":")
	// 至少需要 6 段: MTP:TM:TM_PACKAGE:satID:pkgKey:type
	if len(parts) >= 6 {
		satID := parts[3]
		pkgKey := parts[4]
		return satID + "_" + pkgKey
	}
	return ""
}

func (h *Handler) handleTmPackage(channel, payload string) {
	satID := extractSatelliteID(channel)
	pkgCode := extractPkgCodeFromChannel(channel)

	msgType := ws.MsgTypePackageData
	if strings.Contains(channel, "49") {
		msgType = ws.MsgTypeDelayedPkgData
	}

	if pkgCode != "" {
		// 按包编码精确广播（支持包级别订阅）
		h.hub.BroadcastToSubscribedClientsByPkgCode(pkgCode, msgType, json.RawMessage(payload))
	} else {
		// 无法提取包编码：回退到按卫星ID广播
		h.hub.BroadcastToSubscribedClients(satID, msgType, json.RawMessage(payload))
	}
}

func (h *Handler) handleCommand(channel, payload string) {
	var raw map[string]interface{}
	if err := json.Unmarshal([]byte(payload), &raw); err != nil {
		log.Printf("[Redis] 解析指令JSON失败: %v", err)
		return
	}

	merged := h.cache.mergeSendCommand(raw)
	if merged == nil {
		log.Printf("[Redis] handleCommand: mergeSendCommand返回nil, waterId=%v", raw["waterId"])
		return
	}

	// 优先使用 StarCode，如果为空则从 channel 提取
	satID := merged.StarCode
	if satID == "" {
		satID = extractSatelliteID(channel)
		log.Printf("[Redis] handleCommand: StarCode为空，从channel提取satID=%s", satID)
	}
	log.Printf("[Redis] handleCommand: satID=%s, waterId=%s, starCode原始值=%v", satID, merged.WaterID, raw["starCode"])
	h.hub.BroadcastToSubscribedClients(satID, ws.MsgTypeInstruction, merged)
}

func (h *Handler) handleCommandCack(channel, payload string) {
	var raw map[string]interface{}
	if err := json.Unmarshal([]byte(payload), &raw); err != nil {
		log.Printf("[Redis] 解析指令确认JSON失败: %v", err)
		return
	}

	merged := h.cache.mergeCommandCack(raw)
	if merged == nil {
		log.Printf("[Redis] handleCommandCack: mergeCommandCack返回nil, waterId=%v", raw["waterId"])
		return
	}

	// 优先使用 StarCode，如果为空则从 channel 提取
	satID := merged.StarCode
	if satID == "" {
		satID = extractSatelliteID(channel)
		log.Printf("[Redis] handleCommandCack: StarCode为空，从channel提取satID=%s", satID)
	}
	log.Printf("[Redis] handleCommandCack: satID=%s, waterId=%s", satID, merged.WaterID)
	h.hub.BroadcastToSubscribedClients(satID, ws.MsgTypeInstruction, merged)
}

func (h *Handler) handleJudgeResult(channel, payload string) {
	var raw map[string]interface{}
	if err := json.Unmarshal([]byte(payload), &raw); err != nil {
		log.Printf("[Redis] 解析判读结果JSON失败: %v", err)
		return
	}

	merged := h.cache.mergeJudgeResult(raw)
	if merged == nil {
		log.Printf("[Redis] handleJudgeResult: mergeJudgeResult返回nil, waterId=%v", raw["waterId"])
		return
	}

	// 优先使用 StarCode，如果为空则从 channel 提取
	satID := merged.StarCode
	if satID == "" {
		satID = extractSatelliteID(channel)
		log.Printf("[Redis] handleJudgeResult: StarCode为空，从channel提取satID=%s", satID)
	}
	log.Printf("[Redis] handleJudgeResult: satID=%s, waterId=%s, judgeType=%v", satID, merged.WaterID, raw["judgeType"])
	h.hub.BroadcastToSubscribedClients(satID, ws.MsgTypeInstruction, merged)
}
