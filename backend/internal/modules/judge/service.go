package judge

import (
	"fmt"
	"sync"
)

// Service 判读业务逻辑层
type Service struct {
	repo           *Repository
	algorithmCache map[int64]*Algorithm
	cacheMu        sync.RWMutex
}

// NewService 创建判读服务
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// GetStyles 获取可用型号列表
func (s *Service) GetStyles() ([]StyleInfo, error) {
	return s.repo.QueryStyles()
}

// getAlgorithms 获取算法列表（带缓存）
func (s *Service) getAlgorithms() (map[int64]*Algorithm, error) {
	s.cacheMu.RLock()
	if s.algorithmCache != nil {
		defer s.cacheMu.RUnlock()
		return s.algorithmCache, nil
	}
	s.cacheMu.RUnlock()

	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()

	// 双重检查
	if s.algorithmCache != nil {
		return s.algorithmCache, nil
	}

	list, err := s.repo.QueryAlgorithms()
	if err != nil {
		return nil, err
	}

	cache := make(map[int64]*Algorithm, len(list))
	for i := range list {
		cache[list[i].AlgorithmGUID] = &list[i]
	}
	s.algorithmCache = cache
	return cache, nil
}

// GetDataVersions 获取数据版本列表
func (s *Service) GetDataVersions(styleCode string) ([]DataVersion, error) {
	return s.repo.QueryDataVersions(styleCode)
}

// GetParaClasses 获取参数包分组列表（常监视判读用）
func (s *Service) GetParaClasses(styleCode string) ([]ParaClassGroup, error) {
	return s.repo.QueryParaClasses(styleCode)
}

// GetCmdClasses 获取指令分类分组列表（指令判读用）
func (s *Service) GetCmdClasses(styleCode string) ([]CmdClassGroup, error) {
	return s.repo.QueryCmdClasses(styleCode)
}

// GetVersionChildren 获取版本树子节点（G_STYLE → G_BATH → G_SATELLITE）
func (s *Service) GetVersionChildren(parentGUID int64, parentType string) ([]VersionTreeNode, error) {
	return s.repo.QueryVersionChildren(parentGUID, parentType)
}

// GetCommandJudgeList 获取指令关联判读参数列表
func (s *Service) GetCommandJudgeList(req CommandJudgeListRequest) (*PaginatedResponse, error) {
	items, err := s.repo.QueryCommandJudges(req.StyleCode, req.ParentGUID, req.CmdClassGUID, req.Page, req.PageSize, req.Keyword)
	if err != nil {
		return nil, fmt.Errorf("查询指令关联判读参数失败: %w", err)
	}

	total, err := s.repo.CountCommandJudges(req.StyleCode, req.ParentGUID, req.CmdClassGUID, req.Keyword)
	if err != nil {
		return nil, fmt.Errorf("统计指令关联判读参数失败: %w", err)
	}

	return &PaginatedResponse{
		Items:    items,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}

// GetCommandJudgeDetail 获取指令关联判读详情（含判据列表及每个判据的判读项）
func (s *Service) GetCommandJudgeDetail(styleCode string, cmdGUID int64) (*CommandJudgeDetail, error) {
	judges, cmdCode, cmdName, err := s.repo.QueryJudgesByCmdGUID(styleCode, cmdGUID)
	if err != nil {
		return nil, err
	}

	algMap, err := s.getAlgorithms()
	if err != nil {
		return nil, fmt.Errorf("加载算法缓存失败: %w", err)
	}

	for i := range judges {
		judgeItems, err := s.repo.QueryJudgeItemsByJudgeGUID(styleCode, judges[i].JudgeGUID)
		if err != nil {
			return nil, fmt.Errorf("查询判读项失败: %w", err)
		}

		itemDetails := make([]JudgeItemDetail, 0, len(judgeItems))
		for _, ji := range judgeItems {
			itemDetail := JudgeItemDetail{
				GUID:          ji.GUID,
				AlgorithmGUID: ji.AlgorithmGUID,
				ItemDesc:      ji.ItemDesc.String,
				Values:        make(map[string]string),
				OrderBy:       ji.OrderBy.Int64,
				InheritType:   ji.InheritType.Int64,
			}

			if alg, ok := algMap[ji.AlgorithmGUID]; ok {
				itemDetail.AlgorithmName = alg.AlgorithmName
			}

			for k, v := range ji.Values {
				if v.Valid && v.String != "" {
					itemDetail.Values[fmt.Sprintf("VALUE%02d", k+1)] = v.String
				}
			}

			itemDetails = append(itemDetails, itemDetail)
		}
		judges[i].Items = itemDetails
	}

	return &CommandJudgeDetail{
		CmdGUID: cmdGUID,
		CmdCode: cmdCode,
		CmdName: cmdName,
		Judges:  judges,
	}, nil
}

// GetMonitorJudgeList 获取常监视判读规则列表
func (s *Service) GetMonitorJudgeList(req MonitorJudgeListRequest) (*PaginatedResponse, error) {
	items, err := s.repo.QueryMonitorJudges(req.StyleCode, req.ParentGUID, req.ParaClassGUID, req.Page, req.PageSize, req.Keyword, req.Type)
	if err != nil {
		return nil, fmt.Errorf("查询常监视判读规则失败: %w", err)
	}

	total, err := s.repo.CountMonitorJudges(req.StyleCode, req.ParentGUID, req.ParaClassGUID, req.Keyword, req.Type)
	if err != nil {
		return nil, fmt.Errorf("统计常监视判读规则失败: %w", err)
	}

	// 关联算法名称和判读分类名称
	algMap, err := s.getAlgorithms()
	if err != nil {
		return nil, fmt.Errorf("加载算法缓存失败: %w", err)
	}

	classes, err := s.repo.QueryJudgeClasses(req.StyleCode)
	if err != nil {
		return nil, fmt.Errorf("查询判读分类失败: %w", err)
	}
	classMap := make(map[int64]string, len(classes))
	for _, c := range classes {
		classMap[c.GUID] = c.ClassName
	}

	// 填充算法名称和分类名称
	for i := range items {
		if alg, ok := algMap[items[i].AlgGUID]; ok {
			items[i].AlgorithmName = alg.AlgorithmName
		}
		if name, ok := classMap[items[i].JudgeClassGUID]; ok {
			items[i].JudgeClassName = name
		}
	}

	return &PaginatedResponse{
		Items:    items,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}

// GetAlgorithms 获取算法列表
func (s *Service) GetAlgorithms() ([]AlgorithmDTO, error) {
	algMap, err := s.getAlgorithms()
	if err != nil {
		return nil, err
	}

	result := make([]AlgorithmDTO, 0, len(algMap))
	for _, alg := range algMap {
		result = append(result, AlgorithmDTO{
			AlgorithmGUID:    alg.AlgorithmGUID,
			AlgorithmName:    alg.AlgorithmName,
			AlgorithmFun:     alg.AlgorithmFun.String,
			AlgorithmUseType: alg.AlgorithmUseType,
			AlgorithmDesc:    alg.AlgorithmDesc.String,
		})
	}
	return result, nil
}

// GetParamRuleList 获取参数视角判读规则列表（daily-report 规则页）
// 聚合 B_JUDGE_ITEM ⋈ B_JUDGE ⋈ B_COMMAND ⋈ B_PARAM，填充算法名与 values 映射
func (s *Service) GetParamRuleList(req ParamRuleListRequest) (*PaginatedResponse, error) {
	rows, err := s.repo.QueryParamRules(req.StyleCode, req.ParentGUID, req.Page, req.PageSize, req.Keyword, req.ParaClassGUID)
	if err != nil {
		return nil, fmt.Errorf("查询参数判读规则失败: %w", err)
	}

	total, err := s.repo.CountParamRules(req.StyleCode, req.ParentGUID, req.Keyword, req.ParaClassGUID)
	if err != nil {
		return nil, fmt.Errorf("统计参数判读规则失败: %w", err)
	}

	algMap, err := s.getAlgorithms()
	if err != nil {
		return nil, fmt.Errorf("加载算法缓存失败: %w", err)
	}

	items := make([]ParamRuleItem, 0, len(rows))
	for _, row := range rows {
		item := ParamRuleItem{
			ItemGUID:      row.ItemGUID,
			ParaCode:      row.Values[0].String,
			ParaName:      row.ParaName,
			ParaUnit:      row.ParaUnit,
			ParaClassGUID: row.ParaClassGUID,
			AlgorithmGUID: row.AlgorithmGUID,
			JudgeGUID:     row.JudgeGUID,
			JudgeCode:     row.JudgeCode,
			CmdCode:       row.CmdCode,
			CmdName:       row.CmdName,
			TimeOut:       row.TimeOut,
			IsEftSeq:      row.IsEftSeq,
			PrenexFlag:    row.PrenexFlag,
			ItemDesc:      row.ItemDesc,
			OrderBy:       row.OrderBy,
			Values:        make(map[string]string),
		}

		if alg, ok := algMap[row.AlgorithmGUID]; ok {
			item.AlgorithmName = alg.AlgorithmName
		}

		for k, v := range row.Values {
			if v.Valid && v.String != "" {
				item.Values[fmt.Sprintf("VALUE%02d", k+1)] = v.String
			}
		}

		items = append(items, item)
	}

	return &PaginatedResponse{
		Items:    items,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}

// GetParamList 获取卫星下遥测参数目录（按 PARA_CODE 去重，供版本统计勾选）
func (s *Service) GetParamList(req ParamListRequest) (*PaginatedResponse, error) {
	page, pageSize := req.Page, req.PageSize
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	rows, err := s.repo.QueryParams(req.StyleCode, req.ParentGUID, req.ParaClassGUID, page, pageSize, req.Keyword, req.VersionOnly, req.SoftwareCategory)
	if err != nil {
		return nil, fmt.Errorf("查询遥测参数目录失败: %w", err)
	}
	total, err := s.repo.CountParams(req.StyleCode, req.ParentGUID, req.ParaClassGUID, req.Keyword, req.VersionOnly, req.SoftwareCategory)
	if err != nil {
		return nil, fmt.Errorf("统计遥测参数目录失败: %w", err)
	}
	items := make([]ParamItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, ParamItem{
			ParaCode:      row.ParaCode,
			ParaName:      row.ParaName,
			ParaUnit:      row.ParaUnit,
			ParaClassGUID: row.ParaClassGUID,
		})
	}
	return &PaginatedResponse{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// GetParamRuleIDs 按条件查询匹配的判读项 GUID 全集（不分页）。
// 供 dailyreport"一键批量添加"使用；条件与 GetParamRuleList 一致（keyword/paraClassGUID 可组合）。
func (s *Service) GetParamRuleIDs(styleCode string, parentGUID int64, keyword string, paraClassGUID int64) ([]int64, error) {
	ids, err := s.repo.QueryParamRuleIDs(styleCode, parentGUID, keyword, paraClassGUID)
	if err != nil {
		return nil, fmt.Errorf("查询参数判读规则GUID失败: %w", err)
	}
	return ids, nil
}

// GetParamRulesByItemGUIDs 按判读项 GUID 列表查询参数判读规则（只读、不分页）。
// 供 dailyreport 配置详情回显已添加规则；行→DTO 映射与 GetParamRuleList 一致。
func (s *Service) GetParamRulesByItemGUIDs(styleCode string, parentGUID int64, guids []int64) ([]ParamRuleItem, error) {
	rows, err := s.repo.QueryParamRulesByItemGUIDs(styleCode, parentGUID, guids)
	if err != nil {
		return nil, fmt.Errorf("按GUID查询参数判读规则失败: %w", err)
	}

	algMap, err := s.getAlgorithms()
	if err != nil {
		return nil, fmt.Errorf("加载算法缓存失败: %w", err)
	}

	items := make([]ParamRuleItem, 0, len(rows))
	for _, row := range rows {
		item := ParamRuleItem{
			ItemGUID:      row.ItemGUID,
			ParaCode:      row.Values[0].String,
			ParaName:      row.ParaName,
			ParaUnit:      row.ParaUnit,
			ParaClassGUID: row.ParaClassGUID,
			AlgorithmGUID: row.AlgorithmGUID,
			JudgeGUID:     row.JudgeGUID,
			JudgeCode:     row.JudgeCode,
			CmdCode:       row.CmdCode,
			CmdName:       row.CmdName,
			TimeOut:       row.TimeOut,
			IsEftSeq:      row.IsEftSeq,
			PrenexFlag:    row.PrenexFlag,
			ItemDesc:      row.ItemDesc,
			OrderBy:       row.OrderBy,
			Values:        make(map[string]string),
		}

		if alg, ok := algMap[row.AlgorithmGUID]; ok {
			item.AlgorithmName = alg.AlgorithmName
		}

		for k, v := range row.Values {
			if v.Valid && v.String != "" {
				item.Values[fmt.Sprintf("VALUE%02d", k+1)] = v.String
			}
		}

		items = append(items, item)
	}
	return items, nil
}
