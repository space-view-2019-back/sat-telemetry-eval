package redissubscriber

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"sync"

	"sat-telemetry-eval/backend/internal/modules/telemetry"
	"sat-telemetry-eval/backend/internal/platform/database"
	"sat-telemetry-eval/backend/internal/platform/telemetrycache"
)

// ParamDecoder 遥测参数解码器
// 从 TM_PACKAGE 的 tmPkgData hex 数据中解析出各参数值
type ParamDecoder struct {
	mu sync.RWMutex

	// serialNum → styleCode 映射
	styleCodeMap map[int64]string

	// styleCode → pkgCode → []ParamDef 参数定义缓存
	paramDefCache map[string]map[string][]ParamDef

	// 数据源管理器
	manager *database.DataSourceManager
}

// ParamDef 参数定义（用于解码）
type ParamDef struct {
	Code          string   // 参数编码（如 "JA0001"）
	Name          string   // 参数名称
	Offsets       []int    // 有效字节偏移量
	ParaLen       int      // 参数长度（字节数）
	ParaMask      string   // 位掩码（hex）
	RawValueType  int64    // 源码值类型
	ParaValueType int64    // 工程值类型
	ProcID        int64    // 处理算法 ID
	ProcDesc      string   // 算法公式代码
	ValueDesc     string   // 枚举映射代码
	ParaUnit      string   // 单位
}

// ParsedParam 解码后的参数值
type ParsedParam struct {
	ParamCode  string `json:"paramCode"`
	ParamID    string `json:"paramId"`    // 参数ID（paramCode）
	RawValue   string `json:"rawValue"`   // 源码值（hex 或 decimal）
	ParamValue string `json:"paramValue"` // 工程值（decimal 或标定后）
}

// NewParamDecoder 创建参数解码器
func NewParamDecoder(manager *database.DataSourceManager) *ParamDecoder {
	return &ParamDecoder{
		styleCodeMap:  make(map[int64]string),
		paramDefCache: make(map[string]map[string][]ParamDef),
		manager:       manager,
	}
}

// InitStyleCodeMap 初始化 serialNum → styleCode 映射
func (d *ParamDecoder) InitStyleCodeMap(satellites []SatelliteInfo) {
	d.mu.Lock()
	defer d.mu.Unlock()

	for _, sat := range satellites {
		if sat.SerialNum > 0 && sat.StyleCode != "" {
			d.styleCodeMap[sat.SerialNum] = sat.StyleCode
			log.Printf("[ParamDecoder] serialNum=%d → styleCode=%s", sat.SerialNum, sat.StyleCode)
		}
	}
	log.Printf("[ParamDecoder] 已初始化 %d 个卫星的 styleCode 映射", len(d.styleCodeMap))
}

// InitStyleCodeMapFromDB 从数据库查询并初始化 serialNum → styleCode 映射
// 卫星挂载有两条路径，缺一不可（否则无批次、直挂型号的卫星拿不到 styleCode，WS 数据无法路由）：
//  1. 正常批次：G_SATELITE.PARENT_GUID = G_BATH.BATH_GUID → G_BATH.STYLE_GUID → G_STYLE
//  2. 直挂型号：G_SATELITE.PARENT_GUID = G_STYLE.STYLE_GUID
func (d *ParamDecoder) InitStyleCodeMapFromDB() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	db, err := d.manager.GetPrimary()
	if err != nil {
		return fmt.Errorf("获取主数据源失败: %w", err)
	}

	query := `
		SELECT s.SATELITE_SERIALNUM, st.STYLE_CODE
		FROM G_SATELITE s
		JOIN G_BATH b ON s.PARENT_GUID = b.BATH_GUID
		JOIN G_STYLE st ON b.STYLE_GUID = st.STYLE_GUID
		WHERE s.SATELITE_SERIALNUM > 0

		UNION ALL

		SELECT s.SATELITE_SERIALNUM, st.STYLE_CODE
		FROM G_SATELITE s
		JOIN G_STYLE st ON s.PARENT_GUID = st.STYLE_GUID
		WHERE s.SATELITE_SERIALNUM > 0
	`

	rows, err := db.Query(query)
	if err != nil {
		return fmt.Errorf("查询卫星 styleCode 失败: %w", err)
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var serialNum int64
		var styleCode string
		if err := rows.Scan(&serialNum, &styleCode); err != nil {
			log.Printf("[ParamDecoder] 扫描行失败: %v", err)
			continue
		}
		d.styleCodeMap[serialNum] = styleCode
		count++
	}

	log.Printf("[ParamDecoder] 从数据库加载了 %d 个卫星的 styleCode 映射", count)
	return nil
}

// LoadParamDefs 加载指定 styleCode 的参数定义
func (d *ParamDecoder) LoadParamDefs(styleCode string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	// 已加载则跳过
	if _, ok := d.paramDefCache[styleCode]; ok {
		return nil
	}

	log.Printf("[ParamDecoder] 开始加载 styleCode=%s 的参数定义...", styleCode)

	// 使用 telemetry.Repository 查询参数定义
	repo := telemetry.NewRepository(d.manager)
	params, err := repo.QueryParams(styleCode)
	if err != nil {
		return fmt.Errorf("查询参数定义失败: %w", err)
	}

	// 按 pkgCode（ParaCode 前2字符）分组
	pkgParams := make(map[string][]ParamDef)
	for _, p := range params {
		pkgCode := p.GetPKGCode()
		def := ParamDef{
			Code:          p.Code,
			Name:          p.Name,
			Offsets:       p.GetOffsets(),
			ParaLen:       int(p.ParaLen.Int64),
			ParaMask:      p.ParaMask.String,
			RawValueType:  p.RawValueType.Int64,
			ParaValueType: p.ParaValueType.Int64,
			ProcID:        p.ProcID.Int64,
			ProcDesc:      p.ProcDesc.String,
			ValueDesc:     p.ValueDesc.String,
			ParaUnit:      p.ParaUnit.String,
		}
		pkgParams[pkgCode] = append(pkgParams[pkgCode], def)
	}

	d.paramDefCache[styleCode] = pkgParams
	log.Printf("[ParamDecoder] styleCode=%s 已加载 %d 个包的参数定义", styleCode, len(pkgParams))
	return nil
}

// Decode 解码 tmPkgData hex 数据
// serialNum: 卫星序列号（从 Redis channel 提取）
// pkgCode: 包编码（如 "JA"）
// tmPkgDataHex: 原始 hex 字符串
// starCode: 卫星编号
func (d *ParamDecoder) Decode(serialNum int64, pkgCode, tmPkgDataHex, starCode string) ([]ParsedParam, error) {
	// 1. 获取 styleCode
	d.mu.RLock()
	styleCode, ok := d.styleCodeMap[serialNum]
	d.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("未找到 serialNum=%d 对应的 styleCode", serialNum)
	}

	// 2. 确保参数定义已加载
	if err := d.LoadParamDefs(styleCode); err != nil {
		return nil, err
	}

	// 3. 获取参数定义
	d.mu.RLock()
	pkgDefs, ok := d.paramDefCache[styleCode][pkgCode]
	d.mu.RUnlock()
	if !ok || len(pkgDefs) == 0 {
		return nil, fmt.Errorf("styleCode=%s, pkgCode=%s 没有参数定义", styleCode, pkgCode)
	}

	// 4. 解码 hex 数据为字节数组
	data, err := hex.DecodeString(tmPkgDataHex)
	if err != nil {
		return nil, fmt.Errorf("hex 解码失败: %w", err)
	}

	// 5. 逐个参数解码
	var results []ParsedParam

	for _, def := range pkgDefs {
		rawValue, paramValue := d.decodeParam(def, data)
		paramID := def.Code

		results = append(results, ParsedParam{
			ParamCode:  def.Code,
			ParamID:    paramID,
			RawValue:   rawValue,
			ParamValue: paramValue,
		})
	}

	return results, nil
}

// decodeParam 解码单个参数
func (d *ParamDecoder) decodeParam(def ParamDef, data []byte) (rawValue, paramValue string) {
	// 提取字节
	var rawBytes []byte
	for _, offset := range def.Offsets {
		if offset < len(data) {
			rawBytes = append(rawBytes, data[offset])
		}
	}

	if len(rawBytes) == 0 {
		return "-", "-"
	}

	// 应用位掩码
	if def.ParaMask != "" && def.ParaMask != "0" {
		maskBytes, err := hex.DecodeString(def.ParaMask)
		if err == nil && len(maskBytes) > 0 {
			// 对 rawBytes 应用掩码
			for i := 0; i < len(rawBytes) && i < len(maskBytes); i++ {
				rawBytes[i] &= maskBytes[i]
			}
		}
	}

	// 转换为整数值（大端序）
	var rawInt uint64
	for _, b := range rawBytes {
		rawInt = (rawInt << 8) | uint64(b)
	}

	// rawValue: hex 格式
	rawValue = fmt.Sprintf("%X", rawInt)
	if rawValue == "0" && len(rawBytes) > 0 {
		rawValue = "0"
	}

	// paramValue: 根据类型转换
	paramValue = d.convertToParamValue(rawInt, def)

	return rawValue, paramValue
}

// convertToParamValue 将原始值转换为工程值
func (d *ParamDecoder) convertToParamValue(rawInt uint64, def ParamDef) string {
	// 暂时简单转换：直接转为十进制字符串
	// 后续可根据 PARA_VALUE_TYPE 和 PROC_ID 实现更复杂的标定公式
	switch def.ParaValueType {
	case 1801: // uint 整数
		return fmt.Sprintf("%d", rawInt)
	case 1803: // float（需要标定公式）
		// 暂时直接返回原始值，后续实现 Q0465 等公式
		if def.ProcDesc != "" {
			return fmt.Sprintf("%d (待标定:%s)", rawInt, def.ProcDesc)
		}
		return fmt.Sprintf("%d", rawInt)
	case 1804: // 其他类型
		return fmt.Sprintf("%d", rawInt)
	default:
		return fmt.Sprintf("%d", rawInt)
	}
}

// BroadcastParsedParams 将解析后的参数广播给前端（模拟 TM_PARAM 格式）
func (h *Handler) BroadcastParsedParams(starCode, pkgCode string, params []ParsedParam, msgType int, gatherTime string) {
	if len(params) == 0 {
		return
	}

	// 构建 pkgParamValue 列表（发送给前端的格式）
	var pkgParams []pkgParamValue
	for _, p := range params {
		pkgParams = append(pkgParams, pkgParamValue{
			ParamID:    p.ParamID,
			RawValue:   p.RawValue,
			ParamValue: p.ParamValue,
		})
		if p.ParamValue != "" {
			code := p.ParamCode
			if code == "" {
				code = p.ParamID
			}
			telemetrycache.Default.Set(code, p.ParamValue)
		}
	}

	// 构建推送数据（与 handleTmParam 输出格式一致）
	packageID := fmt.Sprintf("%s_%s", starCode, pkgCode)
	pushData := pkgBroadcastData{
		SatelliteID:   starCode,
		PackageID:     packageID,
		SatelliteTime: gatherTime,
		ParamDataList: pkgParams,
	}

	data, err := json.Marshal(pushData)
	if err != nil {
		log.Printf("[ParamDecoder] JSON 序列化失败: %v", err)
		return
	}

	// 广播给订阅了该 pkgCode 的客户端
	h.hub.BroadcastToSubscribedClientsByPkgCode(packageID, msgType, json.RawMessage(data))
	log.Printf("[ParamDecoder] 已广播解析参数: starCode=%s, pkgCode=%s, 参数数=%d", starCode, pkgCode, len(params))
}
