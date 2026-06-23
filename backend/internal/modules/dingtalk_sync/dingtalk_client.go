package dingtalk_sync

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"sat-telemetry-eval/backend/internal/platform/config"
	"sat-telemetry-eval/backend/internal/platform/log"
)

// DingTalkClient 钉钉API客户端
type DingTalkClient struct {
	corpID    string
	appKey    string
	appSecret string
	client    *http.Client
}

// NewDingTalkClient 创建钉钉API客户端
func NewDingTalkClient() *DingTalkClient {
	cfg := config.GetConfig().DingTalk
	return &DingTalkClient{
		corpID:    cfg.CorpID,
		appKey:    cfg.AppKey,
		appSecret: cfg.AppSecret,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// getAccessToken 获取企业内部access_token
func (c *DingTalkClient) getAccessToken() (string, error) {
	apiURL := fmt.Sprintf("https://oapi.dingtalk.com/gettoken?appkey=%s&appsecret=%s", c.appKey, c.appSecret)

	log.Info("[DingTalkClient] 获取 access_token")

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %v", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("请求钉钉API失败: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %v", err)
	}

	var result struct {
		ErrCode     int    `json:"errcode"`
		ErrMsg      string `json:"errmsg"`
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("解析响应失败: %v", err)
	}

	if result.ErrCode != 0 {
		return "", fmt.Errorf("钉钉API错误: errcode=%d, errmsg=%s", result.ErrCode, result.ErrMsg)
	}

	if result.AccessToken == "" {
		return "", fmt.Errorf("获取access_token失败")
	}

	log.Info("[DingTalkClient] 获取 access_token 成功")
	return result.AccessToken, nil
}

// GetDepartmentList 获取部门列表
func (c *DingTalkClient) GetDepartmentList() ([]*DingTalkDepartment, error) {
	accessToken, err := c.getAccessToken()
	if err != nil {
		return nil, err
	}

	apiURL := fmt.Sprintf("https://oapi.dingtalk.com/department/list?access_token=%s", accessToken)

	log.Info("[DingTalkClient] 获取部门列表")

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求钉钉API失败: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	log.Info("[DingTalkClient] 部门列表响应: status=%d", resp.StatusCode)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("获取部门列表失败, HTTP状态码: %d, 响应: %s", resp.StatusCode, string(body))
	}

	var result DingTalkDeptListResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析部门列表失败: %v", err)
	}

	if result.ErrCode != 0 {
		return nil, fmt.Errorf("钉钉API错误: errcode=%d, errmsg=%s", result.ErrCode, result.ErrMsg)
	}

	log.Info("[DingTalkClient] 获取部门列表成功, 数量: %d", len(result.Result))
	return result.Result, nil
}

// GetDepartmentUserList 获取部门下的用户列表
func (c *DingTalkClient) GetDepartmentUserList(deptID int64) ([]*DingTalkUserListItem, error) {
	accessToken, err := c.getAccessToken()
	if err != nil {
		return nil, err
	}

	apiURL := fmt.Sprintf("https://oapi.dingtalk.com/topapi/v2/user/list?access_token=%s", accessToken)
	requestBody := map[string]any{
		"dept_id": deptID,
		"cursor":  0,
		"size":    100,
	}

	requestBodyJSON, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("构造请求体失败: %v", err)
	}

	log.Info("[DingTalkClient] 获取部门用户列表: deptID=%d", deptID)

	req, err := http.NewRequest("POST", apiURL, strings.NewReader(string(requestBodyJSON)))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求钉钉API失败: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("获取部门用户列表失败, HTTP状态码: %d", resp.StatusCode)
	}

	var result DingTalkDeptUserListResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析用户列表失败: %v", err)
	}

	if result.ErrCode != 0 {
		return nil, fmt.Errorf("钉钉API错误: errcode=%d, errmsg=%s", result.ErrCode, result.ErrMsg)
	}

	log.Info("[DingTalkClient] 获取部门用户列表成功: deptID=%d, count=%d", deptID, len(result.Result.UserList))
	return result.Result.UserList, nil
}

// GetUserDetail 获取用户详情
func (c *DingTalkClient) GetUserDetail(userID string) (*DingTalkUserDetail, error) {
	accessToken, err := c.getAccessToken()
	if err != nil {
		return nil, err
	}

	apiURL := fmt.Sprintf("https://oapi.dingtalk.com/topapi/v2/user/get?access_token=%s&userid=%s", accessToken, userID)

	log.Info("[DingTalkClient] 获取用户详情: userID=%s", userID)

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求钉钉API失败: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("获取用户详情失败, HTTP状态码: %d", resp.StatusCode)
	}

	var result struct {
		ErrCode int                `json:"errcode"`
		ErrMsg  string             `json:"errmsg"`
		Result  *DingTalkUserDetail `json:"result"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析用户详情失败: %v", err)
	}

	if result.ErrCode != 0 {
		return nil, fmt.Errorf("钉钉API错误: errcode=%d, errmsg=%s", result.ErrCode, result.ErrMsg)
	}

	if result.Result == nil {
		return nil, fmt.Errorf("未获取到用户详情")
	}

	return result.Result, nil
}
