package messagecenter

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DingTalkSender 钉钉群机器人消息发送器
type DingTalkSender struct {
	client *http.Client
}

// NewDingTalkSender 创建发送器
func NewDingTalkSender() *DingTalkSender {
	return &DingTalkSender{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// dingTalkResponse 钉钉API响应
type dingTalkResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

// SendTextMessage 发送文本消息到钉钉群机器人
// webhookURL: 钉钉机器人webhook地址
// signKey: 加签密钥（可为空）
// title: 消息标题
// content: 消息内容
func (s *DingTalkSender) SendTextMessage(webhookURL, signKey, title, content string) error {
	// 构建消息内容：标题 + 内容
	fullContent := content
	if title != "" {
		fullContent = fmt.Sprintf("【%s】\n%s", title, content)
	}

	// 构建请求体
	msgBody := map[string]interface{}{
		"msgtype": "text",
		"text": map[string]string{
			"content": fullContent,
		},
	}

	bodyBytes, err := json.Marshal(msgBody)
	if err != nil {
		return fmt.Errorf("序列化消息体失败: %w", err)
	}

	// 构建URL（添加签名参数）
	apiURL := webhookURL
	if signKey != "" {
		timestamp := time.Now().UnixNano() / 1e6 // 毫秒时间戳
		sign := s.calcSign(timestamp, signKey)
		// webhook URL 可能已包含 access_token 参数
		if strings.Contains(apiURL, "?") {
			apiURL += fmt.Sprintf("&timestamp=%d&sign=%s", timestamp, sign)
		} else {
			apiURL += fmt.Sprintf("?timestamp=%d&sign=%s", timestamp, sign)
		}
	}

	req, err := http.NewRequest("POST", apiURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("发送消息请求失败: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("读取响应失败: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("钉钉API返回非200状态码: %d, body: %s", resp.StatusCode, string(respBody))
	}

	var result dingTalkResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return fmt.Errorf("解析响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return fmt.Errorf("钉钉API返回错误: errcode=%d, errmsg=%s", result.ErrCode, result.ErrMsg)
	}

	return nil
}

// SendTextMessageWithURL 直接通过URL发送（包含access_token参数）
func (s *DingTalkSender) SendTextMessageWithURL(fullWebhookURL, signKey, title, content string) error {
	return s.SendTextMessage(fullWebhookURL, signKey, title, content)
}

// calcSign 计算钉钉加签
// 签名算法：HmacSHA256(baseString, secret)，然后base64编码
// baseString = timestamp + "\n" + secret
func (s *DingTalkSender) calcSign(timestamp int64, secret string) string {
	stringToSign := fmt.Sprintf("%d\n%s", timestamp, secret)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(stringToSign))
	signData := mac.Sum(nil)
	return url.QueryEscape(base64.StdEncoding.EncodeToString(signData))
}
