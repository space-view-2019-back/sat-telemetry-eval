package judgerulesync

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"sat-telemetry-eval/backend/internal/platform/log"
)

// Client 判读规则发布客户端
type Client struct {
	baseURL    string
	headers    map[string]string
	httpClient *http.Client
}

// NewClient 创建发布客户端
func NewClient(baseURL string, headers map[string]string) *Client {
	return &Client{
		baseURL:    baseURL,
		headers:    headers,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// Publish 发布单条判读规则到远程服务
func (c *Client) Publish(ctx context.Context, req *PublishRuleReq) (*PublishRuleResult, error) {
	url := c.baseURL + "/api/v1/judge/rules/publish"

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("序列化发布请求失败: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	for k, v := range c.headers {
		if v == "" {
			continue
		}
		httpReq.Header.Set(k, v)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("发布请求失败(url=%s): %w", url, err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	// 409 冲突：规则已存在，视为幂等成功
	if resp.StatusCode == 409 {
		log.Info("[JudgeRuleSync] 规则已存在(409), ruleCode=%s", req.RuleCode)
		return &PublishRuleResult{Valid: true}, nil
	}

	// 部分服务端版本将唯一约束冲突以 500 返回：
	//   body={"code":50000,"message":"pq: 重复键违反唯一约束\"uk_judge_rule_tenant_code\""}
	// 这些规则其实已经发布成功，视为幂等成功
	if resp.StatusCode >= 300 && strings.Contains(string(respBody), "重复键违反唯一约束") {
		log.Info("[JudgeRuleSync] 规则已存在(500/unique-violation), ruleCode=%s", req.RuleCode)
		return &PublishRuleResult{Valid: true}, nil
	}

	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("发布失败: status=%d, body=%s, ruleCode=%s", resp.StatusCode, string(respBody), req.RuleCode)
	}

	// 响应被 shared.Success(...) 包裹：{"code":0,"message":"ok","data":{...}}
	type apiResponse struct {
		Code    int                `json:"code"`
		Message string             `json:"message"`
		Data    *PublishRuleResult `json:"data"`
	}
	var ar apiResponse
	if err := json.Unmarshal(respBody, &ar); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w, body=%s", err, string(respBody))
	}
	if ar.Data == nil {
		return nil, fmt.Errorf("响应 data 为空: code=%d, message=%s, body=%s", ar.Code, ar.Message, string(respBody))
	}
	return ar.Data, nil
}
