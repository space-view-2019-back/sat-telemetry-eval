package paramsync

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

// Client 参数同步推送客户端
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
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// Push 推送参数数据到远程服务
func (c *Client) Push(ctx context.Context, data []SatelliteSyncData) error {
	url := c.baseURL + "/api/v1/platform/data/sync"
	log.Info("[ParamSync] 开始推送: url=%s, satellites=%d", url, len(data))

	body, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("序列化推送数据失败: %w", err)
	}
	log.Debug("[ParamSync] 推送请求体: satellites=%d, bodySize=%d bytes", len(data), len(body))
	log.Debug("[ParamSync] 推送请求体内容:\n%s", string(body))

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range c.headers {
		if v == "" {
			continue // 跳过未配置的占位值
		}
		req.Header.Set(k, v)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("推送请求失败(url=%s): %w", url, err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	log.Info("[ParamSync] 接收返回: status=%d, body=%s", resp.StatusCode, string(respBody))
	if resp.StatusCode >= 300 {
		return fmt.Errorf("推送失败(url=%s): status=%d, body=%s", url, resp.StatusCode, string(respBody))
	}

	log.Info("[ParamSync] 推送成功: status=%d, satellites=%d", resp.StatusCode, len(data))
	return nil
}
