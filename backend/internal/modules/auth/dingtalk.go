package auth

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"sat-telemetry-eval/backend/internal/platform/config"
	"sat-telemetry-eval/backend/internal/platform/log"
)

// DingTalkUserInfo 钉钉用户信息（从 /v1.0/contact/users/me 获取）
type DingTalkUserInfo struct {
	OpenID    string `json:"openId"`    // 用户在当前应用内的唯一标识
	UnionID   string `json:"unionId"`   // 用户在当前企业内的唯一标识
	Nick      string `json:"nick"`      // 用户昵称
	AvatarUrl string `json:"avatarUrl"` // 头像URL
	Mobile    string `json:"mobile"`    // 手机号（需申请手机号权限）
	Email     string `json:"email"`     // 邮箱
	StateCode string `json:"stateCode"` // 国家地区码
}

// getDingTalkConfig 获取钉钉配置
func getDingTalkConfig() *config.DingTalkConfig {
	return &config.GetConfig().DingTalk
}

// GetDingTalkLoginURL 获取钉钉 OAuth2.0 登录 URL
// 参考文档：https://open.dingtalk.com/document/development/tutorial-obtaining-user-personal-information
func GetDingTalkLoginURL(redirectURL string, state string) string {
	cfg := getDingTalkConfig()
	if state == "" {
		state = "STATE"
	}
	// 新版 OAuth2.0 授权 URL：使用 login.dingtalk.com
	// client_id = AppKey, response_type = code, scope = openid
	return fmt.Sprintf(
		"https://login.dingtalk.com/oauth2/auth?client_id=%s&response_type=code&scope=openid&state=%s&redirect_uri=%s&prompt=consent",
		cfg.AppKey,
		url.QueryEscape(state),
		url.QueryEscape(redirectURL),
	)
}

// getOAuth2AccessToken 使用授权码换取 OAuth2.0 访问令牌
// POST https://api.dingtalk.com/v1.0/oauth2/userAccessToken
func getOAuth2AccessToken(code string) (string, string, error) {
	cfg := getDingTalkConfig()

	apiURL := "https://api.dingtalk.com/v1.0/oauth2/userAccessToken"
	requestBody := map[string]any{
		"clientId":     cfg.AppKey,
		"clientSecret": cfg.AppSecret,
		"code":         code,
		"grantType":    "authorization_code",
	}

	requestBodyJSON, err := json.Marshal(requestBody)
	if err != nil {
		return "", "", fmt.Errorf("构造请求体失败: %v", err)
	}

	log.Info("[DingTalk] 获取 userAccessToken, code=%s", code)

	req, err := http.NewRequest("POST", apiURL, strings.NewReader(string(requestBodyJSON)))
	if err != nil {
		return "", "", fmt.Errorf("创建请求失败: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Error("请求钉钉API失败: %v", err)
		return "", "", fmt.Errorf("请求钉钉API失败: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error("读取响应失败: %v", err)
		return "", "", fmt.Errorf("读取响应失败: %v", err)
	}

	log.Info("[DingTalk] userAccessToken 响应: status=%d", resp.StatusCode)

	var result struct {
		AccessToken  string `json:"accessToken"`
		RefreshToken string `json:"refreshToken"`
		ExpireIn     int    `json:"expireIn"`
		CorpId       string `json:"corpId"`
		TokenType    string `json:"tokenType"`
		OpenID       string `json:"openId"` // 从token响应中直接获取openId
		// 错误字段（钉钉新API也可能返回这些）
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		log.Error("解析响应失败: %v", err)
		return "", "", fmt.Errorf("解析响应失败: %v", err)
	}

	// 兼容检查旧格式错误码
	if result.ErrCode != 0 {
		log.Error("钉钉API错误: errcode=%d, errmsg=%s", result.ErrCode, result.ErrMsg)
		return "", "", fmt.Errorf("钉钉API错误: %s", result.ErrMsg)
	}

	if result.AccessToken == "" {
		return "", "", fmt.Errorf("获取access_token失败, 响应: %s", string(body))
	}

	return result.AccessToken, result.OpenID, nil
}

// getOAuth2UserInfo 使用 OAuth2.0 access_token 获取用户个人信息
// GET https://api.dingtalk.com/v1.0/contact/users/me
func getOAuth2UserInfo(accessToken string) (*DingTalkUserInfo, error) {
	apiURL := "https://api.dingtalk.com/v1.0/contact/users/me"

	log.Info("[DingTalk] 获取用户信息")

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}
	// 新版API要求在请求头中传递 access_token
	req.Header.Set("x-acs-dingtalk-access-token", accessToken)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Error("请求钉钉API失败: %v", err)
		return nil, fmt.Errorf("请求钉钉API失败: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error("读取响应失败: %v", err)
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	log.Info("[DingTalk] 用户信息响应: status=%d", resp.StatusCode)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("获取用户信息失败, HTTP状态码: %d, 响应: %s", resp.StatusCode, string(body))
	}

	var userInfo DingTalkUserInfo
	if err := json.Unmarshal(body, &userInfo); err != nil {
		log.Error("解析用户信息失败: %v", err)
		return nil, fmt.Errorf("解析用户信息失败: %v, 响应: %s", err, string(body))
	}

	if userInfo.OpenID == "" && userInfo.UnionID == "" {
		return nil, fmt.Errorf("获取用户信息失败, 响应: %s", string(body))
	}

	return &userInfo, nil
}

// GetDingTalkUserInfo 使用钉钉新版 OAuth2.0 流程获取用户信息
// 流程：authCode → access_token（含openId）→ 获取用户个人信息
// 参考文档：https://open.dingtalk.com/document/development/dingtalk-retrieve-user-information
func GetDingTalkUserInfo(code string) (*DingTalkUserInfo, error) {
	// 1. 使用授权码换取 access_token（同时从token响应中获取openId）
	accessToken, openID, err := getOAuth2AccessToken(code)
	if err != nil {
		return nil, fmt.Errorf("获取access_token失败: %v", err)
	}

	log.Info("[DingTalk] 获取 userAccessToken 成功, openId=%s", openID)

	// 2. 使用 access_token 调用 /v1.0/contact/users/me 获取用户个人信息
	//    该接口需要在请求头中传入 x-acs-dingtalk-access-token
	userInfo, err := getOAuth2UserInfo(accessToken)
	if err != nil {
		return nil, fmt.Errorf("获取用户信息失败: %v", err)
	}

	// 兜底：如果接口未返回 openId，使用 token 响应中的 openId
	if userInfo.OpenID == "" {
		userInfo.OpenID = openID
	}

	log.Info("[DingTalk] 获取用户信息成功: unionId=%s, openId=%s, nick=%s", userInfo.UnionID, userInfo.OpenID, userInfo.Nick)

	return userInfo, nil
}
