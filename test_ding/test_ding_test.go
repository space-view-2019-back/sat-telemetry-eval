package test_ding

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

// DingTalkConfig 钉钉配置
type DingTalkConfig struct {
	AppKey    string
	AppSecret string
	BaseURL   string
}

// AccessTokenResponse access_token响应
type AccessTokenResponse struct {
	ErrCode   int    `json:"errcode"`
	ErrMsg    string `json:"errmsg"`
	Token     string `json:"access_token"`
	ExpiresIn int    `json:"expires_in"`
}

// UserIDResponse 通过手机号获取userid的响应
type UserIDResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
	UserID  string `json:"userid"`
}

// UserInfo 用户信息
type UserInfo struct {
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
	UserID     string `json:"userid"`
	Name       string `json:"name"`
	Avatar     string `json:"avatar"`
	Mobile     string `json:"mobile"`
	Email      string `json:"email"`
	JobNumber  string `json:"job_number"`
	Title      string `json:"title"`
	Department string `json:"department"`
	HiredDate  string `json:"hired_date"`
}

// DingTalkClient 钉钉客户端
type DingTalkClient struct {
	Config      DingTalkConfig
	AccessToken string
}

// NewDingTalkClient 创建钉钉客户端
func NewDingTalkClient(appKey, appSecret string) *DingTalkClient {
	return &DingTalkClient{
		Config: DingTalkConfig{
			AppKey:    appKey,
			AppSecret: appSecret,
			BaseURL:   "https://oapi.dingtalk.com",
		},
	}
}

// GetAccessToken 获取access_token
func (c *DingTalkClient) GetAccessToken() error {
	url := fmt.Sprintf("%s/gettoken?appkey=%s&appsecret=%s",
		c.Config.BaseURL, c.Config.AppKey, c.Config.AppSecret)

	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("请求access_token失败: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("读取响应失败: %v", err)
	}

	var tokenResp AccessTokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return fmt.Errorf("解析响应失败: %v", err)
	}

	if tokenResp.ErrCode != 0 {
		return fmt.Errorf("获取token失败: %s", tokenResp.ErrMsg)
	}

	c.AccessToken = tokenResp.Token
	return nil
}

// GetUserIDByMobile 通过手机号获取用户ID
func (c *DingTalkClient) GetUserIDByMobile(mobile string) (string, error) {
	url := fmt.Sprintf("%s/topapi/user/getbymobile?access_token=%s",
		"https://api.dingtalk.com", c.AccessToken)

	payload := fmt.Sprintf(`{"mobile":"%s"}`, mobile)
	req, err := http.NewRequest("POST", url, strings.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %v", err)
	}

	var userIDResp UserIDResponse
	if err := json.Unmarshal(body, &userIDResp); err != nil {
		return "", fmt.Errorf("解析响应失败: %v", err)
	}

	if userIDResp.ErrCode != 0 {
		return "", fmt.Errorf("获取用户ID失败: %s", userIDResp.ErrMsg)
	}

	return userIDResp.UserID, nil
}

// GetUserInfo 获取用户详细信息
func (c *DingTalkClient) GetUserInfo(userID string) (*UserInfo, error) {
	url := fmt.Sprintf("%s/topapi/v2/user/get?access_token=%s",
		c.Config.BaseURL, c.AccessToken)

	payload := fmt.Sprintf(`{"userid":"%s"}`, userID)
	req, err := http.NewRequest("POST", url, strings.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	var userInfo UserInfo
	if err := json.Unmarshal(body, &userInfo); err != nil {
		return nil, fmt.Errorf("解析响应失败: %v", err)
	}

	if userInfo.ErrCode != 0 {
		return nil, fmt.Errorf("获取用户信息失败: %s", userInfo.ErrMsg)
	}

	return &userInfo, nil
}

// QueryUserByMobile 通过手机号查询用户信息（完整流程）
func (c *DingTalkClient) QueryUserByMobile(mobile string) (*UserInfo, error) {
	// 1. 获取access_token
	if err := c.GetAccessToken(); err != nil {
		return nil, fmt.Errorf("获取token失败: %v", err)
	}

	// 2. 通过手机号获取用户ID
	userID, err := c.GetUserIDByMobile(mobile)
	if err != nil {
		return nil, fmt.Errorf("获取用户ID失败: %v", err)
	}

	// 3. 获取用户详细信息
	userInfo, err := c.GetUserInfo(userID)
	if err != nil {
		return nil, fmt.Errorf("获取用户信息失败: %v", err)
	}

	return userInfo, nil
}

// TestQueryUserByMobile 测试通过手机号查询用户信息
func TestQueryUserByMobile(t *testing.T) {
	// 配置钉钉应用的AppKey和AppSecret
	appKey := "dingdvybe7yf9crstz7c"
	appSecret := "p1EMToxBpDQ8u5DgDQKa1uvOPDQ9vnQZZsA9D9PS6ztxvdLXEl0vSrmF11vFVvHx"

	client := NewDingTalkClient(appKey, appSecret)

	// 要查询的手机号
	mobile := "13632608221"

	// 查询用户信息
	userInfo, err := client.QueryUserByMobile(mobile)
	if err != nil {
		t.Fatalf("查询用户失败: %v", err)
	}

	// 打印用户信息
	fmt.Printf("=== 用户信息查询结果 ===\n")
	fmt.Printf("用户ID: %s\n", userInfo.UserID)
	fmt.Printf("姓名: %s\n", userInfo.Name)
	fmt.Printf("手机号: %s\n", userInfo.Mobile)
	fmt.Printf("邮箱: %s\n", userInfo.Email)
	fmt.Printf("工号: %s\n", userInfo.JobNumber)
	fmt.Printf("职位: %s\n", userInfo.Title)
	fmt.Printf("头像: %s\n", userInfo.Avatar)
}
