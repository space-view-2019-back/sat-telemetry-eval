package tdengine

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"sat-telemetry-eval/backend/internal/platform/config"
)

// Client TDengine REST SQL 客户端（taosAdapter:6041）。
// 认证与请求格式见官方 REST API：
// https://docs.tdengine.com/reference/connector/rest-api/
type Client struct {
	cfg        config.TDengineConfig
	httpClient *http.Client
	authHeader string
}

// restResponse TDengine 3.x REST 成功/失败体
type restResponse struct {
	Code       int             `json:"code"`
	Desc       string          `json:"desc"`
	ColumnMeta [][]interface{} `json:"column_meta"`
	Data       [][]interface{} `json:"data"`
	Rows       int             `json:"rows"`
}

// NewClient 创建 REST 客户端。本机过程库不走系统代理。
func NewClient(cfg config.TDengineConfig) *Client {
	token := base64.StdEncoding.EncodeToString([]byte(cfg.Username + ":" + cfg.Password))
	return &Client{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout: 90 * time.Second,
			Transport: &http.Transport{
				Proxy: nil,
			},
		},
		authHeader: "Basic " + token,
	}
}

// Enabled 配置是否启用过程库
func (c *Client) Enabled() bool {
	return c != nil && c.cfg.Enabled && c.cfg.Host != ""
}

// Database 过程库名（空则默认 ht2_data，与本机导入库一致）
func (c *Client) Database() string {
	if c == nil {
		return ""
	}
	if strings.TrimSpace(c.cfg.Database) != "" {
		return strings.TrimSpace(c.cfg.Database)
	}
	return "ht2_data"
}

// Exec 执行 SQL，返回行数据。code!=0 视为错误。
func (c *Client) Exec(ctx context.Context, sqlText string) (*restResponse, error) {
	if c == nil || !c.Enabled() {
		return nil, fmt.Errorf("TDengine 未启用")
	}
	url := c.cfg.GetRESTURLWithDB()
	if c.cfg.Database == "" {
		url = fmt.Sprintf("http://%s:%d/rest/sql/%s", c.cfg.Host, c.cfg.Port, c.Database())
	}
	url += "?tz=Asia/Shanghai"

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBufferString(sqlText))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", c.authHeader)
	req.Header.Set("Content-Type", "text/plain")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("TDengine REST 请求失败: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return nil, fmt.Errorf("读取 TDengine 响应失败: %w", err)
	}

	var out restResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("解析 TDengine 响应失败: %w, body=%s", err, truncate(string(body), 256))
	}
	if out.Code != 0 {
		desc := out.Desc
		if desc == "" {
			desc = fmt.Sprintf("code=%d", out.Code)
		}
		return nil, fmt.Errorf("TDengine SQL 失败: %s", desc)
	}
	return &out, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

func columnNames(meta [][]interface{}) []string {
	names := make([]string, 0, len(meta))
	for _, col := range meta {
		if len(col) == 0 {
			names = append(names, "")
			continue
		}
		names = append(names, fmt.Sprint(col[0]))
	}
	return names
}

func escapeSQLString(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}
