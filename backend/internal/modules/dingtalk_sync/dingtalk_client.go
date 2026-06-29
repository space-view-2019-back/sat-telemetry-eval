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

// GetDepartmentList 获取部门列表（递归获取所有子部门）
func (c *DingTalkClient) GetDepartmentList() ([]*DingTalkDepartment, error) {
	accessToken, err := c.getAccessToken()
	if err != nil {
		return nil, err
	}

	log.Info("[DingTalkClient] 开始获取部门列表")

	// 从根部门(ID=1)开始递归获取所有部门
	var allDepts []*DingTalkDepartment
	err = c.fetchSubDepartments(accessToken, 1, &allDepts)
	if err != nil {
		return nil, err
	}

	log.Info("[DingTalkClient] 获取部门列表成功, 数量: %d", len(allDepts))
	return allDepts, nil
}

// fetchSubDepartments 递归获取子部门
func (c *DingTalkClient) fetchSubDepartments(accessToken string, deptID int64, result *[]*DingTalkDepartment) error {
	// 1. 获取子部门ID列表
	subDeptIDs, err := c.getSubDepartmentIDs(accessToken, deptID)
	if err != nil {
		log.Error("[DingTalkClient] 获取子部门ID失败: deptID=%d, err=%v", deptID, err)
		return err
	}

	// 2. 获取每个子部门的详情
	for _, subDeptID := range subDeptIDs {
		deptDetail, err := c.getDepartmentDetail(accessToken, subDeptID)
		if err != nil {
			log.Error("[DingTalkClient] 获取部门详情失败: deptID=%d, err=%v", subDeptID, err)
			continue
		}

		*result = append(*result, deptDetail)

		// 3. 递归获取子部门的子部门
		if err := c.fetchSubDepartments(accessToken, subDeptID, result); err != nil {
			log.Error("[DingTalkClient] 递归获取子部门失败: deptID=%d, err=%v", subDeptID, err)
		}
	}

	return nil
}

// getSubDepartmentIDs 获取子部门ID列表
func (c *DingTalkClient) getSubDepartmentIDs(accessToken string, deptID int64) ([]int64, error) {
	apiURL := fmt.Sprintf("https://oapi.dingtalk.com/topapi/v2/department/listsubid?access_token=%s", accessToken)
	requestBody := map[string]any{
		"dept_id": deptID,
	}

	requestBodyJSON, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("构造请求体失败: %v", err)
	}

	log.Info("[DingTalkClient] 获取子部门ID列表: deptID=%d", deptID)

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
		return nil, fmt.Errorf("获取子部门ID失败, HTTP状态码: %d", resp.StatusCode)
	}

	var result struct {
		ErrCode int `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
		Result  struct {
			DeptIDList []int64 `json:"dept_id_list"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %v", err)
	}

	if result.ErrCode != 0 {
		return nil, fmt.Errorf("钉钉API错误: errcode=%d, errmsg=%s", result.ErrCode, result.ErrMsg)
	}

	log.Info("[DingTalkClient] 获取子部门ID成功: deptID=%d, count=%d", deptID, len(result.Result.DeptIDList))
	return result.Result.DeptIDList, nil
}

// getDepartmentDetail 获取部门详情
func (c *DingTalkClient) getDepartmentDetail(accessToken string, deptID int64) (*DingTalkDepartment, error) {
	apiURL := fmt.Sprintf("https://oapi.dingtalk.com/topapi/v2/department/get?access_token=%s", accessToken)
	requestBody := map[string]any{
		"dept_id": deptID,
	}

	requestBodyJSON, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("构造请求体失败: %v", err)
	}

	log.Info("[DingTalkClient] 获取部门详情: deptID=%d", deptID)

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
		return nil, fmt.Errorf("获取部门详情失败, HTTP状态码: %d", resp.StatusCode)
	}

	var result struct {
		ErrCode int `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
		Result  *DingTalkDepartment `json:"result"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %v", err)
	}

	if result.ErrCode != 0 {
		return nil, fmt.Errorf("钉钉API错误: errcode=%d, errmsg=%s", result.ErrCode, result.ErrMsg)
	}

	if result.Result == nil {
		return nil, fmt.Errorf("未获取到部门详情")
	}

	log.Info("[DingTalkClient] 获取部门详情成功: deptID=%d, name=%s", result.Result.DeptID, result.Result.Name)
	return result.Result, nil
}

// GetDepartmentUserList 获取部门下的用户列表（支持分页）
func (c *DingTalkClient) GetDepartmentUserList(deptID int64) ([]*DingTalkUserListItem, error) {
	accessToken, err := c.getAccessToken()
	if err != nil {
		return nil, err
	}

	log.Info("[DingTalkClient] 获取部门用户列表: deptID=%d", deptID)

	var allUsers []*DingTalkUserListItem
	cursor := int64(0)

	for {
		apiURL := fmt.Sprintf("https://oapi.dingtalk.com/topapi/v2/user/list?access_token=%s", accessToken)
		requestBody := map[string]any{
			"dept_id": deptID,
			"cursor":  cursor,
			"size":    100,
		}

		requestBodyJSON, err := json.Marshal(requestBody)
		if err != nil {
			return nil, fmt.Errorf("构造请求体失败: %v", err)
		}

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

		allUsers = append(allUsers, result.Result.UserList...)

		// 检查是否还有更多数据
		if !result.Result.HasMore {
			break
		}
		cursor = result.Result.Cursor
	}

	log.Info("[DingTalkClient] 获取部门用户列表成功: deptID=%d, count=%d", deptID, len(allUsers))
	return allUsers, nil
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
