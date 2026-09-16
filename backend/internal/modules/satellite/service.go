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
				satNode := SatelliteGroupNode{
					Label:   sat.Name,
					Value:   fmt.Sprintf("%d", sat.SerialNum), // 使用序列号作为 value（WebSocket 订阅需要）
					SatGUID: fmt.Sprintf("%d", sat.ID),        // 判读/日报配置存 GUID
				}
				bathNode.Children = append(bathNode.Children, satNode)
			}

			styleNode.Children = append(styleNode.Children, bathNode)
		}

		result = append(result, styleNode)
	}

	return result, nil
}

// QueryAllSatellitesWithSerialNum 查询所有有序列号的卫星
func (s *Service) QueryAllSatellitesWithSerialNum() ([]Satellite, error) {
	return s.repo.QueryAllSatellitesWithSerialNum()
}
