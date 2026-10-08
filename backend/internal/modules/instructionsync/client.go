package instructionsync

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"sat-telemetry-eval/backend/internal/platform/log"
)

// SyncPath 平台侧卫星指令全量同步接口路径
const SyncPath = "/api/v1/platform/satellite/instructions/sync"

// Client 卫星指令同步推送客户端
type Client struct {
	baseURL    string
	headers    map[string]string
	httpClient *http.Client
}

// NewClient 创建推送客户端
func NewClient(baseURL string, headers map[string]string) *Client {
	return &Client{
		baseURL:    baseURL,
		headers:    headers,
		httpClient: &http.Client{Timeout: 60 * time.Second},
	}
}

// Push 推送单颗卫星的指令全量数据到平台
func (c *Client) Push(ctx context.Context, req *SyncInstructionsReq) error {
	url := c.baseURL + SyncPath

	body, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("序列化推送数据失败: %w", err)
	}
	log.Debug("[InstructionSync] 推送请求体: satellite=%s, groups=%d, bodySize=%d bytes",
		req.SatelliteCode, len(req.InsGroups), len(body))

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	for k, v := range c.headers {
		if v == "" {
			continue // 跳过未配置的占位值
		}
		httpReq.Header.Set(k, v)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("推送请求失败(url=%s): %w", url, err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 300 {
		return fmt.Errorf("推送失败(url=%s): status=%d, body=%s", url, resp.StatusCode, string(respBody))
	}

	// 平台响应形如 {"code":0,"message":"指令同步完成","data":{...}}
	var ar struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(respBody, &ar); err != nil {
		log.Warn("[InstructionSync] 响应解析失败(按成功处理): %v, body=%s", err, string(respBody))
		return nil
	}
	if ar.Code != 0 {
		return fmt.Errorf("推送失败(url=%s): code=%d, message=%s", url, ar.Code, ar.Message)
	}

	log.Info("[InstructionSync] 推送成功: satellite=%s, groups=%d, body=%s",
		req.SatelliteCode, len(req.InsGroups), string(respBody))
	return nil
}
