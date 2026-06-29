package user

import (
	"fmt"

	"sat-telemetry-eval/backend/internal/modules/auth"
)

// dingTalkServiceAdapter 钉钉服务适配器，实现 DingTalkService 接口
type dingTalkServiceAdapter struct{}

// NewDingTalkService 创建钉钉服务适配器
func NewDingTalkService() DingTalkService {
	return &dingTalkServiceAdapter{}
}

// GetUserByMobile 根据手机号查询钉钉用户信息
func (d *dingTalkServiceAdapter) GetUserByMobile(mobile string) (*DingTalkUserInfo, error) {
	dingUser, err := auth.GetDingTalkUserByMobile(mobile)
	if err != nil {
		return nil, fmt.Errorf("查询钉钉用户失败: %w", err)
	}
	if dingUser == nil {
		return nil, nil
	}

	// 优先使用 UnionID，如果为空则使用 UserID
	dingID := dingUser.UnionID
	if dingID == "" {
		dingID = dingUser.UserID
	}

	return &DingTalkUserInfo{
		DingID: dingID,
		Avatar: dingUser.Avatar,
		Name:   dingUser.Name,
	}, nil
}
