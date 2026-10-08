package satellite

import "fmt"

// Service 卫星业务逻辑层
type Service struct {
	repo *Repository
}

// NewService 创建卫星服务
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// GetAuthedSatellites 获取授权卫星树形结构
// 对应 Java: SateliteController.queryAuthedSatellite()
// 构建三级树: Style -> Bath -> Satellite
//
// 注意: G_SATELITE.PARENT_GUID 是多态引用 —— 正常指向 G_BATH.BATH_GUID；
// 若型号下没有批次，则会直接指向 G_STYLE.STYLE_GUID（直挂卫星）。
// 两种挂载方式都需返回，否则直挂的卫星会在卫星选择器中丢失。
func (s *Service) GetAuthedSatellites() ([]SatelliteGroupNode, error) {
	// 1. 查询所有样式
	styles, err := s.repo.QueryStyles()
	if err != nil {
		return nil, fmt.Errorf("查询样式失败: %w", err)
	}

	var result []SatelliteGroupNode

	// 2. 遍历样式，查询批次
	for _, style := range styles {
		styleNode := SatelliteGroupNode{
			Label: style.Name,
			Value: fmt.Sprintf("%d", style.ID),
		}

		baths, err := s.repo.QueryBathsByStyleID(style.ID)
		if err != nil {
			return nil, fmt.Errorf("查询批次失败(styleID=%d): %w", style.ID, err)
		}

		// 3. 遍历批次，查询卫星
		for _, bath := range baths {
			bathNode := SatelliteGroupNode{
				Label: bath.Name,
				Value: fmt.Sprintf("%d", bath.ID),
			}

			satellites, err := s.repo.QuerySatellitesByParentID(bath.ID)
			if err != nil {
				return nil, fmt.Errorf("查询卫星失败(bathID=%d): %w", bath.ID, err)
			}

			for _, sat := range satellites {
				bathNode.Children = append(bathNode.Children, toSatelliteNode(sat))
			}

			styleNode.Children = append(styleNode.Children, bathNode)
		}

		// 4. 补充"直挂型号"的卫星（PARENT_GUID = STYLE_GUID，型号下无批次时出现）
		directSats, err := s.repo.QuerySatellitesByParentID(style.ID)
		if err != nil {
			return nil, fmt.Errorf("查询直挂卫星失败(styleID=%d): %w", style.ID, err)
		}
		if len(directSats) > 0 {
			directNode := SatelliteGroupNode{
				Label: "未分批次",
				Value: fmt.Sprintf("style-%d", style.ID), // 非 GUID，避免与真实 BATH_GUID 冲突
			}
			for _, sat := range directSats {
				directNode.Children = append(directNode.Children, toSatelliteNode(sat))
			}
			styleNode.Children = append(styleNode.Children, directNode)
		}

		result = append(result, styleNode)
	}

	return result, nil
}

// toSatelliteNode 构造卫星叶节点
// Value 用 SATELITE_SERIALNUM（WebSocket 订阅需要），SatGUID 用 SATELITE_GUID（判读/日报配置存 GUID）
func toSatelliteNode(sat Satellite) SatelliteGroupNode {
	return SatelliteGroupNode{
		Label:   sat.Name,
		Value:   fmt.Sprintf("%d", sat.SerialNum),
		SatGUID: fmt.Sprintf("%d", sat.ID),
	}
}

// QueryAllSatellitesWithSerialNum 查询所有有序列号的卫星
func (s *Service) QueryAllSatellitesWithSerialNum() ([]Satellite, error) {
	return s.repo.QueryAllSatellitesWithSerialNum()
}
