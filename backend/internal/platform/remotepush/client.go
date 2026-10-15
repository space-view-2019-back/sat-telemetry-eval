package remotepush

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"sat-telemetry-eval/backend/internal/platform/log"
)

// httpClient 远程批量写入 HTTP 客户端
type httpClient struct {
	baseURL string
	headers map[string]string
	client  *http.Client
}

// newHTTPClient 创建 HTTP 客户端
func newHTTPClient(baseURL string, headers map[string]string, timeout time.Duration) *httpClient {
	return &httpClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		headers: headers,
		client:  &http.Client{Timeout: timeout},
	}
}

// postJSON 将 items 序列化为 JSON 数组后 POST 到远程接口
func (c *httpClient) postJSON(path string, items interface{}, kind string, count int) error {
	url := c.baseURL + path

	// 目标接口请求体为对象：{"dataList": [...]}
	body, err := json.Marshal(batchRequest{DataList: items})
	if err != nil {
		return fmt.Errorf("序列化%s失败: %w", kind, err)
	}

	// 打印推送请求内容
	log.Info("[TelemetryPush] %s推送请求: url=%s, items=%d, body=%s", kind, url, count, string(body))

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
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

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("请求失败(url=%s): %w", url, err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
	// 打印推送响应内容
	log.Info("[TelemetryPush] %s推送响应: url=%s, status=%d, items=%d, body=%s",
		kind, url, resp.StatusCode, count, strings.TrimSpace(string(respBody)))
	if resp.StatusCode >= 300 {
		return fmt.Errorf("远程返回异常(url=%s): status=%d, body=%s", url, resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	return nil
}
