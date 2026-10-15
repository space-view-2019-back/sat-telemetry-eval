package redissubscriber

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"

	"sat-telemetry-eval/backend/internal/platform/database"
	ws "sat-telemetry-eval/backend/internal/platform/websocket"
)

// TelemetryFrameData Redis 遥测帧原始数据结构（对应 Java TelemetryFrameData）
type TelemetryFrameData struct {
	StarCode        interface{} `json:"starCode"`
	TmFrameData     string      `json:"tmFrameData"`
	CrcResult       int         `json:"crcResult"`
	TestLevel       string      `json:"testLevel"`
	DevResourceCode string      `json:"devResourceCode"`
	DevChannelCode  string      `json:"devChannelCode"`
	DataSource      string      `json:"dataSource"`
	StarTime        int         `json:"starTime"`
	GatherTime      string      `json:"gatherTime"`
	DataType        int         `json:"dataType"`
	DataTag         int         `json:"dataTag"`
	DataSaveFlag    int         `json:"dataSaveFlag"`
	FrameGuid       int64       `json:"frameGuid"`
	Protocol        string      `json:"protocol"`
}

// AitFrameDataVO 推送给前端的帧数据（对应 Java AitFrameDataVO）
type AitFrameDataVO struct {
	SatelliteID   string   `json:"satelliteId"`
	TestLevel     string   `json:"testLevel"`
	FrameIdx      int      `json:"frameIdx"`
	FrameIdxError bool     `json:"frameIdxError"`
	GatherTime    string   `json:"gatherTime"`
	TmFrameData   []string `json:"tmFrameData"`
	CrcResult     int      `json:"crcResult"`
}

// FrameCache 帧数据解析缓存（对应 Java ServiceUtil 中的 satCodeMap / satelliteFrameCodeMap / satelliteFrameMap）
type FrameCache struct {
	mu sync.RWMutex
	// satCodeMap: serialNum -> satelliteGUID（双向映射，对应 Java satCodeMap）
	satCodeMap map[int64]int64
	// frameCodeMap: satelliteGUID -> frameIndexPosition（对应 Java satelliteFrameCodeMap，缓存 B_CODEC 中 TM_NUMPOS 的值）
	frameCodeMap map[int64]int
	// frameMap: satelliteGUID -> previous AitFrameDataVO（对应 Java satelliteFrameMap，用于帧序号连续性校验）
	frameMap map[int64]*AitFrameDataVO
	// manager: 数据源管理器
	manager *database.DataSourceManager
}

// NewFrameCache 创建 FrameCache 实例
func NewFrameCache(manager *database.DataSourceManager) *FrameCache {
	return &FrameCache{
		satCodeMap:   make(map[int64]int64),
		frameCodeMap: make(map[int64]int),
		frameMap:     make(map[int64]*AitFrameDataVO),
		manager:      manager,
	}
}

// InitSatCodeMap 初始化卫星编号映射（对应 Java RunAtStart 中的 satCodeMap 双向映射）
// satellites 为 satellite.Satellite 列表，包含 SATELITE_GUID 和 SATELITE_SERIALNUM
func (c *FrameCache) InitSatCodeMap(satellites []SatelliteInfo) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, sat := range satellites {
		if sat.SerialNum > 0 {
			c.satCodeMap[sat.SerialNum] = sat.GUID
			c.satCodeMap[sat.GUID] = sat.SerialNum
		}
	}
	log.Printf("[FrameCache] 已初始化卫星编号映射，共 %d 条记录", len(satellites))
}

// SatelliteInfo 卫星基本信息（用于初始化 satCodeMap）
type SatelliteInfo struct {
	GUID      int64
	SerialNum int64
	StyleCode string // 样式编码（用于参数解码）
	Code      string // 卫星编码 SATELITE_CODE（用于远程推送的 satelliteCode 字段）
}

// loadCodec 加载帧序号位置编码（对应 Java BCodecServiceImpl.initFrameByteOffset）
// 注意：Java 中 BCodecServiceImpl 没有 @DS 注解，查询走默认/主数据源（HT2_GLOBAL）
// B_CODEC 表在主库 HT2_GLOBAL 中，不在风格子库中
func (c *FrameCache) loadCodec(satelliteGUID int64) (int, error) {
	// 先查缓存
	c.mu.RLock()
	if pos, ok := c.frameCodeMap[satelliteGUID]; ok {
		c.mu.RUnlock()
		return pos, nil
	}
	c.mu.RUnlock()

	// 从主数据源（HT2_GLOBAL）查询 B_CODEC 表
	db, err := c.manager.GetPrimary()
	if err != nil {
		return 0, fmt.Errorf("获取主数据源失败: %w", err)
	}

	var codecValue string
	query := `SELECT CODEC_VALUE FROM B_CODEC WHERE PARENT_GUID = @p1 AND CODEC_KEY = 'TM_NUMPOS'`
	err = db.QueryRow(query, satelliteGUID).Scan(&codecValue)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, fmt.Errorf("B_CODEC 中未找到 PARENT_GUID=%d, CODEC_KEY='TM_NUMPOS' 的记录", satelliteGUID)
		}
		return 0, fmt.Errorf("查询 B_CODEC 失败(satelliteGUID=%d): %w", satelliteGUID, err)
	}

	pos, err := strconv.Atoi(codecValue)
	if err != nil {
		return 0, fmt.Errorf("解析 CODEC_VALUE 失败: %w", err)
	}

	// 缓存结果
	c.mu.Lock()
	c.frameCodeMap[satelliteGUID] = pos
	c.mu.Unlock()

	log.Printf("[FrameCache] 已加载卫星 %d 的帧序号位置: %d (来自主库 HT2_GLOBAL)", satelliteGUID, pos)
	return pos, nil
}

// ParseAndBroadcastFrame 解析遥测帧数据并广播（对应 Java RedisMessageReceiver.handleTmFrame）
// 返回 true 表示成功解析并广播
func (c *FrameCache) ParseAndBroadcastFrame(hub *ws.Hub, channel, payload string) {
	satID := extractSatelliteID(channel)

	// Step 1: 解包双重 JSON 编码（对应 Java objectMapper.readValue(payload, String.class)）
	jsonData, err := unwrapJSONString(payload)
	if err != nil {
		log.Printf("[FrameCache] 解包帧数据外层JSON失败: %v", err)
		hub.BroadcastToSubscribedClients(satID, ws.MsgTypeFrame, json.RawMessage(payload))
		return
	}

	// Step 2: 解析为 TelemetryFrameData（对应 Java JacksonUtil.parseObject(jsonData, TelemetryFrameData.class)）
	var frameData TelemetryFrameData
	if err := json.Unmarshal([]byte(jsonData), &frameData); err != nil {
		log.Printf("[FrameCache] 解析 TelemetryFrameData 失败: %v", err)
		hub.BroadcastToSubscribedClients(satID, ws.MsgTypeFrame, json.RawMessage(jsonData))
		return
	}

	// Step 3: 获取 starCode（序列号）
	starCode := toStarCodeInt64(frameData.StarCode)
	if starCode == 0 {
		log.Printf("[FrameCache] starCode 为空，无法解析帧数据")
		return
	}

	// Step 4: 查找 satelliteGUID（对应 Java satCodeMap.get(starCode)）
	c.mu.RLock()
	satelliteGUID, ok := c.satCodeMap[starCode]
	c.mu.RUnlock()
	if !ok {
		log.Printf("[FrameCache] starCode=%d 在 satCodeMap 中未找到", starCode)
		return
	}

	// Step 5: 加载/查找帧序号位置编码（对应 Java satelliteFrameCodeMap.get(satelliteId)）
	frameIdxPos, err := c.loadCodec(satelliteGUID)
	if err != nil {
		log.Printf("[FrameCache] 加载 codec 失败(satelliteGUID=%d, starCode=%d): %v", satelliteGUID, starCode, err)
		return
	}

	// Step 6: 构建 AitFrameDataVO（对应 Java telemetryFrameData.makeVo()）
	vo := &AitFrameDataVO{
		SatelliteID: strconv.FormatInt(starCode, 10),
		TestLevel:   frameData.TestLevel,
		GatherTime:  frameData.GatherTime,
		TmFrameData: splitHex(frameData.TmFrameData, 2),
		CrcResult:   frameData.CrcResult,
	}

	// Step 7: 提取帧序号（对应 Java HexUtil.hexToInt(framePointHex)）
	if frameIdxPos >= len(vo.TmFrameData) {
		log.Printf("[FrameCache] 帧序号位置 %d 超出帧数据长度 %d", frameIdxPos, len(vo.TmFrameData))
		return
	}
	frameIdx, err := hexToInt(vo.TmFrameData[frameIdxPos])
	if err != nil {
		log.Printf("[FrameCache] 解析帧序号失败(pos=%d, hex=%s): %v", frameIdxPos, vo.TmFrameData[frameIdxPos], err)
		return
	}
	vo.FrameIdx = frameIdx

	// Step 8: 校验帧序号连续性（对应 Java AitFrameDataVO.valid()）
	c.mu.Lock()
	prevFrame := c.frameMap[satelliteGUID]
	if prevFrame != nil {
		subIdx := vo.FrameIdx - prevFrame.FrameIdx
		if subIdx != 1 {
			// 特殊处理 255→0 回绕
			vo.FrameIdxError = !(subIdx == -255 && vo.FrameIdx == 0 && prevFrame.FrameIdx == 255)
		}
	}
	c.frameMap[satelliteGUID] = vo
	c.mu.Unlock()

	// Step 9: 广播到 WebSocket 客户端（对应 Java WebSocketSession.sendMessage()）
	// 使用序列号作为路由 key（与 Go 项目 WebSocket 订阅体系一致）
	hub.BroadcastToSubscribedClients(satID, ws.MsgTypeFrame, vo)
}

// FrameIdx 提取帧计数（对应 Java RedisMessageReceiver#handleTmFrame 中的
// aitFrameVO.setFrameIdx(HexUtil.hexToInt(framePointHex))）：
// 由 B_CODEC.TM_NUMPOS 定位帧数据中帧计数所在的字节（2 个 hex 字符一组）。
// 纯计算，不读写 frameMap，因此不会影响 ParseAndBroadcastFrame 的帧连续性校验。
// 返回 false 表示卫星映射缺失、B_CODEC 查不到或帧数据长度不足。
func (c *FrameCache) FrameIdx(serialNum int64, tmFrameDataHex string) (int, bool) {
	if serialNum <= 0 {
		return 0, false
	}

	c.mu.RLock()
	satelliteGUID, ok := c.satCodeMap[serialNum]
	c.mu.RUnlock()
	if !ok {
		return 0, false
	}

	pos, err := c.loadCodec(satelliteGUID)
	if err != nil {
		return 0, false
	}

	words := splitHex(strings.TrimSpace(tmFrameDataHex), 2)
	if pos < 0 || pos >= len(words) {
		return 0, false
	}

	idx, err := hexToInt(words[pos])
	if err != nil {
		return 0, false
	}
	return idx, true
}

// toStarCodeInt64 将 starCode（可能是 float64、string 等）转为 int64
func toStarCodeInt64(v interface{}) int64 {
	if v == nil {
		return 0
	}
	switch val := v.(type) {
	case float64:
		return int64(val)
	case string:
		n, err := strconv.ParseInt(val, 10, 64)
		if err != nil {
			return 0
		}
		return n
	case int64:
		return val
	case int:
		return int64(val)
	default:
		return 0
	}
}

// splitHex 将 hex 字符串按指定长度切分（对应 Java StrUtil.split(tmFrameData, 2)）
func splitHex(s string, chunkSize int) []string {
	if len(s) == 0 {
		return nil
	}
	result := make([]string, 0, (len(s)+chunkSize-1)/chunkSize)
	for i := 0; i < len(s); i += chunkSize {
		end := i + chunkSize
		if end > len(s) {
			end = len(s)
		}
		result = append(result, s[i:end])
	}
	return result
}

// hexToInt 将 hex 字符串转为整数（对应 Java HexUtil.hexToInt()）
func hexToInt(hexStr string) (int, error) {
	val, err := strconv.ParseInt(hexStr, 16, 64)
	return int(val), err
}