package remotepush

// pusher.go - 遥测数据远程推送统一入口
//
// 职责：接收 Redis 订阅到的遥测帧/包/参数原始消息，解析并组装成远程平台
// 的批量写入请求体，通过带缓冲队列异步攒批后调用远程接口，不阻塞 Redis 消费。
//
// 统一入口为 Pusher.Submit(channel, payload)，内部按通道类型自动分发。

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"sat-telemetry-eval/backend/internal/platform/log"
)

// 远程接口默认配置
const (
	// DefaultBaseURL 远程服务基础地址
	DefaultBaseURL = "http://127.0.0.1:8001"
	// DefaultFramePath 遥测帧批量写入
	DefaultFramePath = "/api/v1/platform/telemetry/frame/batch"
	// DefaultPackagePath 遥测包批量写入
	DefaultPackagePath = "/api/v1/platform/telemetry/package/batch"
	// DefaultParamPath 遥测参数批量写入
	DefaultParamPath = "/api/v1/platform/telemetry/param/batch"

	defaultBatchSize     = 100
	defaultFlushInterval = time.Second
	defaultTimeout       = 10 * time.Second
	defaultChanBuffer    = 10000
)

// 组装字段默认值。
// source/type 目标接口未给出明确语义，默认填 0；如需按实时/延时通道（尾号 48/49）区分，
// 在此处或 submitXxx 中调整即可。
const (
	defaultSource = 0
	defaultType   = 0
)

// timeLayout 目标接口时间格式，如 2026-10-09T10:26:55.141+08:00
const timeLayout = "2006-01-02T15:04:05.000-07:00"

// cstZone 固定东八区（避免依赖系统 tzdata）
var cstZone = time.FixedZone("CST", 8*60*60)

// Config 遥测远程推送配置
type Config struct {
	BaseURL       string            // 基础地址
	FramePath     string            // 帧接口路径
	PackagePath   string            // 包接口路径
	ParamPath     string            // 参数接口路径
	BatchSize     int               // 攒批条数阈值
	FlushInterval int               // 攒批间隔（秒）
	Timeout       int               // 单次请求超时（秒）
	Headers       map[string]string // 自定义请求头
}

// Pusher 遥测数据远程推送统一入口
type Pusher struct {
	cfg    Config
	client *httpClient

	// satCodes 序列号 → 卫星编码（G_SATELITE.SATELITE_CODE）映射
	mu       sync.RWMutex
	satCodes map[string]string

	// frameIdxResolver 帧计数（seq）解算器：序列号 + 帧数据 hex → 帧计数
	// 由 redis-subscriber 注入（复用 FrameCache 的 satCodeMap + B_CODEC.TM_NUMPOS 缓存）
	frameIdxResolver func(serialNum int64, tmFrameDataHex string) (int, bool)
	frameSeqMisses   atomic.Int64

	frameCh   chan FrameBatchItem
	packageCh chan PackageBatchItem
	paramCh   chan ParamBatchItem

	flushInterval time.Duration

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	started   atomic.Bool
	startOnce sync.Mutex
}

// NewPusher 创建推送器（未启动前 Submit 不产生任何推送）
func NewPusher(cfg Config) *Pusher {
	if cfg.BaseURL == "" {
		cfg.BaseURL = DefaultBaseURL
	}
	if cfg.FramePath == "" {
		cfg.FramePath = DefaultFramePath
	}
	if cfg.PackagePath == "" {
		cfg.PackagePath = DefaultPackagePath
	}
	if cfg.ParamPath == "" {
		cfg.ParamPath = DefaultParamPath
	}
	if cfg.BatchSize <= 0 {
		cfg.BatchSize = defaultBatchSize
	}
	flushInterval := defaultFlushInterval
	if cfg.FlushInterval > 0 {
		flushInterval = time.Duration(cfg.FlushInterval) * time.Second
	}
	timeout := defaultTimeout
	if cfg.Timeout > 0 {
		timeout = time.Duration(cfg.Timeout) * time.Second
	}

	ctx, cancel := context.WithCancel(context.Background())
	return &Pusher{
		cfg:           cfg,
		client:        newHTTPClient(cfg.BaseURL, cfg.Headers, timeout),
		satCodes:      make(map[string]string),
		frameCh:       make(chan FrameBatchItem, defaultChanBuffer),
		packageCh:     make(chan PackageBatchItem, defaultChanBuffer),
		paramCh:       make(chan ParamBatchItem, defaultChanBuffer),
		flushInterval: flushInterval,
		ctx:           ctx,
		cancel:        cancel,
	}
}

// SetSatelliteCodes 设置 序列号 → 卫星编码 映射，用于填充目标接口的 satelliteCode 字段
// 未命中映射时回退为原始 starCode（序列号）
func (p *Pusher) SetSatelliteCodes(codes map[string]string) {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	for k, v := range codes {
		if v == "" {
			continue
		}
		p.satCodes[k] = v
	}
}

// SetFrameIdxResolver 设置帧计数（seq）解算器，由 redis-subscriber 注入。
// 解算逻辑对应 Java RedisMessageReceiver#handleTmFrame 的
// aitFrameVO.setFrameIdx(HexUtil.hexToInt(framePointHex))。
func (p *Pusher) SetFrameIdxResolver(fn func(serialNum int64, tmFrameDataHex string) (int, bool)) {
	if p == nil {
		return
	}
	p.frameIdxResolver = fn
}

// Start 启动异步攒批发送 worker
func (p *Pusher) Start() {
	if p == nil {
		return
	}
	p.startOnce.Lock()
	defer p.startOnce.Unlock()
	if p.started.Load() {
		return
	}
	p.started.Store(true)

	p.wg.Add(3)
	go runBatchWorker(p.ctx, &p.wg, p.frameCh, p.cfg.BatchSize, p.flushInterval, p.flushFrames)
	go runBatchWorker(p.ctx, &p.wg, p.packageCh, p.cfg.BatchSize, p.flushInterval, p.flushPackages)
	go runBatchWorker(p.ctx, &p.wg, p.paramCh, p.cfg.BatchSize, p.flushInterval, p.flushParams)

	log.Info("[TelemetryPush] 遥测远程推送已启动: baseURL=%s, batchSize=%d, flushInterval=%s",
		p.cfg.BaseURL, p.cfg.BatchSize, p.flushInterval)
}

// Stop 停止推送并发送队列中的剩余数据
func (p *Pusher) Stop() {
	if p == nil {
		return
	}
	p.startOnce.Lock()
	defer p.startOnce.Unlock()
	if !p.started.Load() {
		return
	}
	p.cancel()
	p.wg.Wait()
	p.started.Store(false)
	log.Info("[TelemetryPush] 遥测远程推送已停止")
}

// Submit 统一调用入口：解析 Redis 订阅消息并异步推送到远程平台
// channel 为 Redis 通道名，payload 为原始消息体（双重 JSON 编码）
func (p *Pusher) Submit(channel, payload string) {
	if p == nil || !p.started.Load() {
		return
	}

	switch {
	case strings.Contains(channel, "FRAME_JUMP_ALERT"):
		// 帧中断报警不属于帧数据，跳过
		return
	case strings.Contains(channel, "TM_FRAME"):
		p.submitFrame(channel, payload)
	case strings.Contains(channel, "TM_PACKAGE"):
		p.submitPackage(channel, payload)
	case strings.Contains(channel, "TM_PARAM"):
		p.submitParam(channel, payload)
	}
}

// submitFrame 解析遥测帧消息并组装推送项
func (p *Pusher) submitFrame(channel, payload string) {
	jsonData, ok := unwrapPayload(payload)
	if !ok {
		return
	}
	var fp framePayload
	if err := json.Unmarshal([]byte(jsonData), &fp); err != nil {
		log.Warn("[TelemetryPush] 遥测帧解析失败: channel=%s, err=%v", channel, err)
		return
	}

	starCode := firstNonEmpty(starCodeToString(fp.StarCode), extractChannelSerial(channel))
	// seq 传帧计数（32 位字段宽度内即 0-255，来自 B_CODEC.TM_NUMPOS 定位的那一字节）
	seq, ok := p.resolveFrameIdx(starCode, fp.TmFrameData)
	if !ok {
		// 解不出帧计数：跳过，避免把雪花 ID(frameGuid) 当帧序号推送给中心
		p.warnFrameSeqMiss(channel, starCode)
		return
	}
	item := FrameBatchItem{
		SatelliteCode: p.resolveSatelliteCode(starCode),
		Source:        defaultSource,
		InsertTime:    nowString(),
		SatelliteTime: normalizeTime(fp.GatherTime),
		Seq:           seq,
		// data 取上游帧数据原文（hex 十六进制字符串），原样透传不做编码转换
		Data: strings.TrimSpace(fp.TmFrameData),
	}
	enqueue(p.frameCh, item, "遥测帧")
}

// resolveFrameIdx 解算帧计数（seq）：序列号 → 帧数据中该字节 → hex 转整数。
// 对应 Java RedisMessageReceiver#handleTmFrame 的 HexUtil.hexToInt(framePointHex)。
func (p *Pusher) resolveFrameIdx(starCode, tmFrameData string) (int64, bool) {
	if p.frameIdxResolver == nil {
		return 0, false
	}
	serialNum, err := strconv.ParseInt(strings.TrimSpace(starCode), 10, 64)
	if err != nil {
		return 0, false
	}
	idx, ok := p.frameIdxResolver(serialNum, tmFrameData)
	if !ok {
		return 0, false
	}
	return int64(idx), true
}

// warnFrameSeqMiss 帧计数解算失败的告警（首条 + 每 500 条一次，避免逐帧刷日志）
func (p *Pusher) warnFrameSeqMiss(channel, starCode string) {
	n := p.frameSeqMisses.Add(1)
	if n == 1 || n%500 == 0 {
		log.Warn("[TelemetryPush] 遥测帧缺少帧计数(seq)，已跳过: channel=%s, starCode=%s, 累计=%d",
			channel, starCode, n)
	}
}

// submitPackage 解析遥测包消息并组装推送项
func (p *Pusher) submitPackage(channel, payload string) {
	jsonData, ok := unwrapPayload(payload)
	if !ok {
		return
	}
	var pp packagePayload
	if err := json.Unmarshal([]byte(jsonData), &pp); err != nil {
		log.Warn("[TelemetryPush] 遥测包解析失败: channel=%s, err=%v", channel, err)
		return
	}

	starCode := firstNonEmpty(starCodeToString(pp.StarCode), extractChannelSerial(channel))
	item := PackageBatchItem{
		SatelliteCode: p.resolveSatelliteCode(starCode),
		PackageCode:   extractPackageCode(channel),
		Source:        defaultSource,
		Type:          defaultType,
		InsertTime:    nowString(),
		SatelliteTime: normalizeTime(pp.GatherTime),
		// data 取上游包数据原文（hex 十六进制字符串），原样透传不做编码转换
		Data: strings.TrimSpace(pp.TmPkgData),
	}
	enqueue(p.packageCh, item, "遥测包")
}

// submitParam 解析遥测参数消息，batchData 中每个参数生成一个推送项
func (p *Pusher) submitParam(channel, payload string) {
	jsonData, ok := unwrapPayload(payload)
	if !ok {
		return
	}
	var pp paramPayload
	if err := json.Unmarshal([]byte(jsonData), &pp); err != nil {
		log.Warn("[TelemetryPush] 遥测参数解析失败: channel=%s, err=%v", channel, err)
		return
	}

	channelSerial := extractChannelSerial(channel)
	insertTime := nowString()
	skipped := 0
	for _, it := range pp.BatchData {
		// data 直接透传上游 engValue（JSON Number）
		engValue, ok := toJSONNumber(it.EngValue)
		if !ok {
			// engValue 缺失或非数值：跳过（空 json.Number 会让整个批次序列化失败）
			skipped++
			continue
		}
		starCode := firstNonEmpty(
			starCodeToString(it.StarCode),
			starCodeToString(pp.StarCode),
			channelSerial,
		)
		item := ParamBatchItem{
			SatelliteCode: p.resolveSatelliteCode(starCode),
			ParaCode:      it.ParamCode,
			Source:        defaultSource,
			Type:          defaultType,
			InsertTime:    insertTime,
			SatelliteTime: normalizeTime(it.GatherTime),
			Data:          engValue,
		}
		enqueue(p.paramCh, item, "遥测参数")
	}
	if skipped > 0 {
		log.Warn("[TelemetryPush] 遥测参数缺少可用工程值(engValue)，已跳过: channel=%s, skipped=%d, total=%d",
			channel, skipped, len(pp.BatchData))
	}
}

// enqueue 非阻塞入队，队列满时丢弃并告警（避免阻塞 Redis 消费循环）
func enqueue[T any](ch chan T, item T, kind string) {
	select {
	case ch <- item:
	default:
		log.Warn("[TelemetryPush] %s 推送队列已满，丢弃数据", kind)
	}
}

// runBatchWorker 泛型攒批 worker：达到条数阈值或攒批间隔触发发送
func runBatchWorker[T any](
	ctx context.Context,
	wg *sync.WaitGroup,
	ch <-chan T,
	batchSize int,
	interval time.Duration,
	flush func([]T),
) {
	defer wg.Done()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	buf := make([]T, 0, batchSize)
	send := func() {
		if len(buf) == 0 {
			return
		}
		items := make([]T, len(buf))
		copy(items, buf)
		buf = buf[:0]
		flush(items)
	}

	for {
		select {
		case item, ok := <-ch:
			if !ok {
				send()
				return
			}
			buf = append(buf, item)
			if len(buf) >= batchSize {
				send()
			}
		case <-ticker.C:
			send()
		case <-ctx.Done():
			send()
			return
		}
	}
}

func (p *Pusher) flushFrames(items []FrameBatchItem) {
	if err := p.client.postJSON(p.cfg.FramePath, items, "遥测帧", len(items)); err != nil {
		log.Error("[TelemetryPush] 遥测帧推送失败: items=%d, err=%v", len(items), err)
	}
}

func (p *Pusher) flushPackages(items []PackageBatchItem) {
	if err := p.client.postJSON(p.cfg.PackagePath, items, "遥测包", len(items)); err != nil {
		log.Error("[TelemetryPush] 遥测包推送失败: items=%d, err=%v", len(items), err)
	}
}

func (p *Pusher) flushParams(items []ParamBatchItem) {
	if err := p.client.postJSON(p.cfg.ParamPath, items, "遥测参数", len(items)); err != nil {
		log.Error("[TelemetryPush] 遥测参数推送失败: items=%d, err=%v", len(items), err)
	}
}

// resolveSatelliteCode 序列号 → 卫星编码，未命中时回退原值
func (p *Pusher) resolveSatelliteCode(starCode string) string {
	if starCode == "" {
		return ""
	}
	p.mu.RLock()
	code, ok := p.satCodes[starCode]
	p.mu.RUnlock()
	if ok && code != "" {
		return code
	}
	return starCode
}

// unwrapPayload 解包 Redis 双重 JSON 编码：外层为 JSON 字符串字面量，内层才是 JSON 对象
func unwrapPayload(payload string) (string, bool) {
	if payload == "" {
		return "", false
	}
	var s string
	if err := json.Unmarshal([]byte(payload), &s); err == nil {
		return s, true
	}
	// 非字符串字面量时认为已是原始 JSON 对象
	return payload, true
}

// starCodeToString 将 starCode（float64/string/int 等）统一转为字符串
func starCodeToString(v interface{}) string {
	switch val := v.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(val)
	case float64:
		return strconv.FormatInt(int64(val), 10)
	case int:
		return strconv.Itoa(val)
	case int64:
		return strconv.FormatInt(val, 10)
	case json.Number:
		return val.String()
	default:
		return strings.TrimSpace(fmt.Sprintf("%v", v))
	}
}

// toJSONNumber 将上游值（JSON Number 或数字字符串）转换为 JSON Number。
// 返回 false 表示不是可用数值（空值、描述文本、NaN/Inf），调用方应跳过该条。
func toJSONNumber(v interface{}) (json.Number, bool) {
	var s string
	switch val := v.(type) {
	case nil:
		return "", false
	case float64:
		if math.IsNaN(val) || math.IsInf(val, 0) {
			return "", false
		}
		s = strconv.FormatFloat(val, 'f', -1, 64)
	case json.Number:
		s = val.String()
	case string:
		s = strings.TrimSpace(val)
	default:
		return "", false
	}
	if s == "" {
		return "", false
	}
	// 合法 JSON 数字字面量原样保留，避免大整数经 float64 丢精度
	var n json.Number
	if err := json.Unmarshal([]byte(s), &n); err == nil {
		return n, true
	}
	// 兼容 "+1"、"1." 等宽松写法
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return "", false
	}
	return json.Number(strconv.FormatFloat(f, 'f', -1, 64)), true
}

// extractChannelSerial 从通道名提取卫星序列号
// 通道格式: MTP:TM:TM_XXX:{serialNum}...
func extractChannelSerial(channel string) string {
	parts := strings.Split(channel, ":")
	if len(parts) > 3 {
		return parts[3]
	}
	return ""
}

// extractPackageCode 从 TM_PACKAGE 通道提取包编码
// 通道格式: MTP:TM:TM_PACKAGE:{serialNum}:{pkgKey}:{48|49} → 返回 pkgKey
func extractPackageCode(channel string) string {
	parts := strings.Split(channel, ":")
	if len(parts) >= 6 {
		return parts[4]
	}
	return ""
}

// normalizeTime 将上游时间字符串规范化为目标接口格式，解析失败时回退当前时间
func normalizeTime(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nowString()
	}
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05.000",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05.000",
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, s, cstZone); err == nil {
			return t.Format(timeLayout)
		}
	}
	return s
}

// nowString 当前时间（东八区，目标接口格式）
func nowString() string {
	return time.Now().In(cstZone).Format(timeLayout)
}

// firstNonEmpty 返回第一个非空的字符串
func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
