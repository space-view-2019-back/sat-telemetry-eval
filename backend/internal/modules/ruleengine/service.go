package ruleengine

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"strings"
	"sync"
	"time"

	"sat-telemetry-eval/backend/internal/modules/ruleengine/algorithm"
)

// Service 规则引擎业务逻辑层
type Service struct {
	repo     Repository
	registry *algorithm.Registry
	snapshot *Snapshot
	compiler *Compiler
	mu       sync.RWMutex
}

// NewService 创建规则引擎服务
func NewService(repo Repository, registry *algorithm.Registry) *Service {
	svc := &Service{
		repo:     repo,
		registry: registry,
		snapshot: NewSnapshot(),
		compiler: NewCompiler(registry),
	}
	return svc
}

// ==================== 初始化 ====================

// Init 初始化服务，加载所有已发布规则到内存
func (s *Service) Init(ctx context.Context) error {
	// 验证所有算法执行器已注册
	if err := s.registry.ValidateAll(); err != nil {
		return fmt.Errorf("算法执行器校验失败: %w", err)
	}

	// 加载所有已发布规则
	ruleSets, err := s.repo.ListPublishedRuleSets(ctx)
	if err != nil {
		return fmt.Errorf("加载已发布规则集失败: %w", err)
	}

	snapshot := &algorithm.EngineSnapshot{
		Version: time.Now().UnixMilli(),
		Rules:   make(map[string]*algorithm.CompiledRule),
	}

	for _, rs := range ruleSets {
		rv, err := s.repo.GetPublishedRuleVersion(ctx, rs.ID)
		if err != nil {
			log.Printf("跳过规则集 %s: %v", rs.Code, err)
			continue
		}

		compiled, err := s.compiler.CompileRule(rs, rv)
		if err != nil {
			log.Printf("编译规则集 %s 失败: %v", rs.Code, err)
			continue
		}

		snapshot.Rules[rs.Code] = compiled
	}

	s.snapshot.Store(snapshot)
	log.Printf("规则引擎初始化完成，加载 %d 条规则", len(snapshot.Rules))
	return nil
}

// ==================== 管理接口 ====================

// GetDefinitions 获取所有算法定义
func (s *Service) GetDefinitions() []algorithm.AlgorithmDefinition {
	return s.registry.GetAllDefinitions()
}

// ListRuleSets 获取规则集列表
func (s *Service) ListRuleSets(ctx context.Context, req *RuleSetListRequest) (*RuleSetListResponse, error) {
	list, total, err := s.repo.ListRuleSets(ctx, req.AlgorithmCode, req.Status, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	// 批量获取最新的规则定义和版本数量
	ruleSetIDs := make([]int64, 0, len(list))
	for _, rs := range list {
		ruleSetIDs = append(ruleSetIDs, rs.ID)
	}
	defMap, _ := s.repo.GetLatestDefinitions(ctx, ruleSetIDs)
	versionCountMap, _ := s.repo.GetVersionCounts(ctx, ruleSetIDs)

	resp := &RuleSetListResponse{
		List:  make([]*RuleSetResponse, 0, len(list)),
		Total: total,
		Page:  req.Page,
		Limit: req.PageSize,
	}
	for _, rs := range list {
		rsResp := toRuleSetResponse(rs)
		rsResp.ParamCodes = extractParamCodes(rs.AlgorithmCode, defMap[rs.ID], s.registry)
		rsResp.VersionCount = versionCountMap[rs.ID]
		resp.List = append(resp.List, rsResp)
	}
	return resp, nil
}

// GetRuleSetDetail 获取规则集详情
func (s *Service) GetRuleSetDetail(ctx context.Context, code string) (*RuleSetDetailResponse, error) {
	rs, err := s.repo.GetRuleSetByCode(ctx, code)
	if err != nil {
		return nil, err
	}

	resp := &RuleSetDetailResponse{
		RuleSetResponse: toRuleSetResponse(rs),
	}

	// 如果有当前版本，加载定义
	if rs.CurrentVersion > 0 {
		rv, err := s.repo.GetRuleVersion(ctx, rs.ID, rs.CurrentVersion)
		if err == nil {
			var def interface{}
			json.Unmarshal([]byte(rv.Definition), &def)
			resp.Definition = def
			resp.GeneratedJS = rv.GeneratedJS
		}
	}
	return resp, nil
}

// SaveDraft 保存草稿
func (s *Service) SaveDraft(ctx context.Context, code string, req *SaveDraftRequest, userID string) error {
	// 从 definition 中提取算法编码
	algoCode, _ := extractAlgorithmCode(req.Definition)

	log.Printf("[SaveDraft] code=%s, algoCode=%s, rule_type=%s, target_object=%s, name=%s, defType=%T",
		code, algoCode, req.RuleType, req.TargetObject, req.Name, req.Definition)

	rs, err := s.repo.GetRuleSetByCode(ctx, code)
	if err != nil {
		// 如果规则集不存在，自动创建
		log.Printf("[SaveDraft] 规则集不存在，新建: %s", code)
		rs = &RuleSet{
			Code:          code,
			Name:          req.Name,
			AlgorithmCode: algoCode,
			RuleType:      req.RuleType,
			TargetObject:  req.TargetObject,
			Status:        string(RuleSetStatusDisabled),
		}
		if req.ConsecutiveCount != nil {
			rs.ConsecutiveCount = *req.ConsecutiveCount
		}
		if rs.Name == "" {
			rs.Name = code
		}
		_, err = s.repo.CreateRuleSet(ctx, rs)
		if err != nil {
			return err
		}
	} else {
		// 更新已有规则集的基本信息
		log.Printf("[SaveDraft] 更新已有规则集: %s (ID=%d), 旧值: algo=%s, rule_type=%s, target_object=%s",
			code, rs.ID, rs.AlgorithmCode, rs.RuleType, rs.TargetObject)
		if req.Name != "" {
			rs.Name = req.Name
		}
		if algoCode != "" {
			rs.AlgorithmCode = algoCode
		}
		if req.RuleType != "" {
			rs.RuleType = req.RuleType
		}
		if req.TargetObject != "" {
			rs.TargetObject = req.TargetObject
		}
		if req.ConsecutiveCount != nil {
			rs.ConsecutiveCount = *req.ConsecutiveCount
		}
		if err := s.repo.UpdateRuleSet(ctx, rs); err != nil {
			return err
		}
		log.Printf("[SaveDraft] 更新后: algo=%s, rule_type=%s, target_object=%s",
			rs.AlgorithmCode, rs.RuleType, rs.TargetObject)
	}

	// 计算下一个版本号
	maxVer, _ := s.repo.GetMaxVersion(ctx, rs.ID)
	nextVer := maxVer + 1

	// 序列化定义
	defBytes, err := json.Marshal(req.Definition)
	if err != nil {
		return fmt.Errorf("序列化规则定义失败: %w", err)
	}

	// 计算校验和
	checksum := sha256.Sum256(defBytes)

	// 生成JavaScript
	ruleDef := algorithm.RuleDefinition{
		Code:          code,
		AlgorithmCode: rs.AlgorithmCode,
		Parameters:    extractParameters(req.Definition),
	}
	jsCode, _ := s.compiler.EmitJavaScript(ruleDef)

	rv := &RuleVersion{
		RuleSetID:   rs.ID,
		Version:     nextVer,
		Definition:  string(defBytes),
		GeneratedJS: jsCode,
		Checksum:    fmt.Sprintf("%x", checksum),
		Status:      string(RuleVersionStatusDraft),
		CreatedBy:   userID,
	}
	_, err = s.repo.CreateRuleVersion(ctx, rv)
	return err
}

// ValidateRule 校验规则（支持未保存的新规则）
func (s *Service) ValidateRule(ctx context.Context, code string, def interface{}) (*ValidateRuleResponse, error) {
	// 优先从请求 definition 中提取算法编码
	algoCode, _ := extractAlgorithmCode(def)
	if algoCode == "" {
		// 回退：从数据库获取
		rs, err := s.repo.GetRuleSetByCode(ctx, code)
		if err != nil {
			return nil, fmt.Errorf("无法确定算法类型，请先选择算法")
		}
		algoCode = rs.AlgorithmCode
	}

	params := extractParameters(def)
	// 如果 extractParameters 返回 nil（definition 本身就是参数格式），直接使用 def
	if params == nil {
		if m, ok := def.(map[string]interface{}); ok {
			params = m
		}
	}

	ruleDef := algorithm.RuleDefinition{
		Code:          code,
		AlgorithmCode: algoCode,
		Parameters:    params,
	}

	executor, err := s.registry.Get(algoCode)
	if err != nil {
		return nil, err
	}

	validateErr := executor.Validate(ruleDef)
	if validateErr != nil {
		return &ValidateRuleResponse{
			Valid:  false,
			Errors: []string{validateErr.Error()},
		}, nil
	}
	return &ValidateRuleResponse{Valid: true}, nil
}

// TestRule 测试规则（支持未保存的新规则）
func (s *Service) TestRule(ctx context.Context, code string, req *TestRuleRequest) (*TestRuleResponse, error) {
	// 优先从请求 definition 中提取算法编码
	algoCode, _ := extractAlgorithmCode(req.Definition)
	if algoCode == "" {
		// 回退：从数据库获取
		rs, err := s.repo.GetRuleSetByCode(ctx, code)
		if err != nil {
			return nil, fmt.Errorf("无法确定算法类型，请先选择算法")
		}
		algoCode = rs.AlgorithmCode
	}

	params := extractParameters(req.Definition)
	ruleDef := algorithm.RuleDefinition{
		Code:          code,
		AlgorithmCode: algoCode,
		Parameters:    params,
	}

	compiled, err := s.compiler.CompileRuleDef(ruleDef)
	if err != nil {
		return nil, fmt.Errorf("编译规则失败: %w", err)
	}

	result := compiled.Algorithm.Execute(req.TestData)

	// 使用OutputFormat模板格式化消息
	executor, _ := s.registry.Get(algoCode)
	if executor != nil {
		outputFormat := executor.Definition().OutputFormat
		if outputFormat != nil {
			kvReplacements := algorithm.BuildKVReplacements(params)
			extraVars := algorithm.BuildDynamicReplacements(req.TestData, params)
			formatted := algorithm.FormatMessage(outputFormat, result.Matched, kvReplacements, extraVars)
			if formatted != "" {
				result.Message = formatted
			}
		}
	}

	return &TestRuleResponse{Result: &result}, nil
}

// PublishRule 发布规则
func (s *Service) PublishRule(ctx context.Context, code string, version int64) error {
	rs, err := s.repo.GetRuleSetByCode(ctx, code)
	if err != nil {
		return err
	}

	// 如果没有指定版本，使用最新草稿版本
	if version == 0 {
		rv, err := s.repo.GetLatestRuleVersion(ctx, rs.ID)
		if err != nil {
			return err
		}
		version = rv.Version
	}

	// 获取并校验版本
	rv, err := s.repo.GetRuleVersion(ctx, rs.ID, version)
	if err != nil {
		return err
	}

	// 校验规则
	var def interface{}
	if err := json.Unmarshal([]byte(rv.Definition), &def); err != nil {
		return fmt.Errorf("解析规则定义失败: %w", err)
	}

	ruleDef := algorithm.RuleDefinition{
		Code:          code,
		AlgorithmCode: rs.AlgorithmCode,
		Parameters:    extractParameters(def),
	}

	executor, err := s.registry.Get(rs.AlgorithmCode)
	if err != nil {
		return err
	}

	if err := executor.Validate(ruleDef); err != nil {
		return fmt.Errorf("规则校验失败: %w", err)
	}

	// 编译规则
	compiled, err := s.compiler.CompileRuleDef(ruleDef)
	if err != nil {
		return fmt.Errorf("编译规则失败: %w", err)
	}

	// 更新版本状态为PUBLISHED
	if err := s.repo.UpdateRuleVersionStatus(ctx, rv.ID, RuleVersionStatusPublished); err != nil {
		return err
	}

	// 如果有旧的已发布版本，归档
	if rs.CurrentVersion > 0 && rs.CurrentVersion != version {
		oldRV, err := s.repo.GetRuleVersion(ctx, rs.ID, rs.CurrentVersion)
		if err == nil {
			s.repo.UpdateRuleVersionStatus(ctx, oldRV.ID, RuleVersionStatusArchived)
		}
	}

	// 更新规则集当前版本和状态
	if err := s.repo.UpdateRuleSetCurrentVersion(ctx, code, version); err != nil {
		return err
	}
	if err := s.repo.UpdateRuleSetStatus(ctx, code, RuleSetStatusEnabled); err != nil {
		return err
	}

	// 更新运行时快照
	s.snapshot.SetRule(code, &algorithm.CompiledRule{
		Code:          code,
		AlgorithmCode: rs.AlgorithmCode,
		Version:       version,
		Algorithm:     compiled.Algorithm,
	})

	log.Printf("规则 %s 版本 %d 已发布", code, version)
	return nil
}

// RollbackRule 回滚到指定版本
func (s *Service) RollbackRule(ctx context.Context, code string, targetVersion int64) error {
	rs, err := s.repo.GetRuleSetByCode(ctx, code)
	if err != nil {
		return err
	}

	// 获取目标版本
	rv, err := s.repo.GetRuleVersion(ctx, rs.ID, targetVersion)
	if err != nil {
		return err
	}

	// 归档当前版本
	if rs.CurrentVersion > 0 {
		currentRV, err := s.repo.GetRuleVersion(ctx, rs.ID, rs.CurrentVersion)
		if err == nil {
			s.repo.UpdateRuleVersionStatus(ctx, currentRV.ID, RuleVersionStatusArchived)
		}
	}

	// 将目标版本标记为已发布
	if err := s.repo.UpdateRuleVersionStatus(ctx, rv.ID, RuleVersionStatusPublished); err != nil {
		return err
	}

	// 更新规则集当前版本
	if err := s.repo.UpdateRuleSetCurrentVersion(ctx, code, targetVersion); err != nil {
		return err
	}

	// 编译并更新快照
	var def interface{}
	json.Unmarshal([]byte(rv.Definition), &def)
	ruleDef := algorithm.RuleDefinition{
		Code:          code,
		AlgorithmCode: rs.AlgorithmCode,
		Parameters:    extractParameters(def),
	}
	compiled, err := s.compiler.CompileRuleDef(ruleDef)
	if err != nil {
		log.Printf("回滚后编译规则失败: %v", err)
	} else {
		s.snapshot.SetRule(code, &algorithm.CompiledRule{
			Code:          code,
			AlgorithmCode: rs.AlgorithmCode,
			Version:       targetVersion,
			Algorithm:     compiled.Algorithm,
		})
	}

	log.Printf("规则 %s 已回滚到版本 %d", code, targetVersion)
	return nil
}

// ListRuleVersions 获取版本历史
func (s *Service) ListRuleVersions(ctx context.Context, code string, req *RuleVersionListRequest) (*RuleVersionListResponse, error) {
	rs, err := s.repo.GetRuleSetByCode(ctx, code)
	if err != nil {
		return nil, err
	}

	list, total, err := s.repo.ListRuleVersions(ctx, rs.ID, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	resp := &RuleVersionListResponse{
		List:  make([]*RuleVersionResponse, 0, len(list)),
		Total: total,
		Page:  req.Page,
		Limit: req.PageSize,
	}
	for _, rv := range list {
		var def interface{}
		json.Unmarshal([]byte(rv.Definition), &def)
		resp.List = append(resp.List, &RuleVersionResponse{
			ID:          rv.ID,
			RuleSetID:   rv.RuleSetID,
			Version:     rv.Version,
			Definition:  def,
			GeneratedJS: rv.GeneratedJS,
			Checksum:    rv.Checksum,
			Status:      rv.Status,
			CreatedBy:   rv.CreatedBy,
			CreatedAt:   rv.CreatedAt.Unix(),
		})
	}
	return resp, nil
}

// ==================== 执行接口 ====================

// DeleteRuleSet 删除规则集及其所有版本
func (s *Service) DeleteRuleSet(ctx context.Context, code string) error {
	return s.repo.DeleteRuleSet(ctx, code)
}

// ToggleRuleSetStatus 切换规则集启用/禁用状态
func (s *Service) ToggleRuleSetStatus(ctx context.Context, code string) error {
	rs, err := s.repo.GetRuleSetByCode(ctx, code)
	if err != nil {
		return err
	}
	newStatus := RuleSetStatusEnabled
	if rs.Status == string(RuleSetStatusEnabled) {
		newStatus = RuleSetStatusDisabled
	}
	return s.repo.UpdateRuleSetStatus(ctx, code, newStatus)
}

// ApplyVersion 应用指定版本：将该版本设为当前版本并启用规则
func (s *Service) ApplyVersion(ctx context.Context, code string, version int64) error {
	rs, err := s.repo.GetRuleSetByCode(ctx, code)
	if err != nil {
		return err
	}

	// 获取目标版本
	rv, err := s.repo.GetRuleVersion(ctx, rs.ID, version)
	if err != nil {
		return err
	}

	// 更新规则集当前版本
	if err := s.repo.UpdateRuleSetCurrentVersion(ctx, code, version); err != nil {
		return err
	}

	// 启用规则
	if err := s.repo.UpdateRuleSetStatus(ctx, code, RuleSetStatusEnabled); err != nil {
		return err
	}

	// 将目标版本标记为已发布
	if err := s.repo.UpdateRuleVersionStatus(ctx, rv.ID, RuleVersionStatusPublished); err != nil {
		return err
	}

	// 归档其他已发布版本
	versions, _, err := s.repo.ListRuleVersions(ctx, rs.ID, 1, 100)
	if err == nil {
		for _, v := range versions {
			if v.Version != version && v.Status == string(RuleVersionStatusPublished) {
				s.repo.UpdateRuleVersionStatus(ctx, v.ID, RuleVersionStatusArchived)
			}
		}
	}

	// 编译并更新快照
	var def interface{}
	json.Unmarshal([]byte(rv.Definition), &def)
	ruleDef := algorithm.RuleDefinition{
		Code:          code,
		AlgorithmCode: rs.AlgorithmCode,
		Parameters:    extractParameters(def),
	}
	compiled, err := s.compiler.CompileRuleDef(ruleDef)
	if err != nil {
		log.Printf("应用版本后编译规则失败: %v", err)
	} else {
		s.snapshot.SetRule(code, &algorithm.CompiledRule{
			Code:          code,
			AlgorithmCode: rs.AlgorithmCode,
			Version:       version,
			Algorithm:     compiled.Algorithm,
		})
	}

	log.Printf("规则 %s 已应用版本 %d", code, version)
	return nil
}

// DeleteRuleVersion 删除规则版本（仅允许删除草稿状态）
func (s *Service) DeleteRuleVersion(ctx context.Context, code string, version int64) error {
	rs, err := s.repo.GetRuleSetByCode(ctx, code)
	if err != nil {
		return err
	}
	rv, err := s.repo.GetRuleVersion(ctx, rs.ID, version)
	if err != nil {
		return err
	}
	if rv.Status != string(RuleVersionStatusDraft) {
		return fmt.Errorf("只能删除草稿状态的版本")
	}
	return s.repo.DeleteRuleVersion(ctx, rv.ID)
}

// Evaluate 执行单个规则
func (s *Service) Evaluate(ctx context.Context, req *EvaluateRuleRequest) (*EvaluateRuleResponse, error) {
	snapshot := s.snapshot.Get()
	compiled, ok := snapshot.Rules[req.RuleSetCode]
	if !ok {
		return nil, fmt.Errorf("规则不存在或未发布: %s", req.RuleSetCode)
	}

	result := compiled.Algorithm.Execute(req.Facts)
	return &EvaluateRuleResponse{Result: &result}, nil
}

// EvaluateBatch 批量执行规则
func (s *Service) EvaluateBatch(ctx context.Context, req *EvaluateBatchRequest) (*EvaluateBatchResponse, error) {
	snapshot := s.snapshot.Get()
	results := make(map[string]*algorithm.EvalResult, len(req.RuleSetCodes))

	for _, code := range req.RuleSetCodes {
		compiled, ok := snapshot.Rules[code]
		if !ok {
			results[code] = &algorithm.EvalResult{
				Matched: false,
				Code:    "RULE_NOT_FOUND",
				Message: fmt.Sprintf("规则不存在或未发布: %s", code),
			}
			continue
		}
		result := compiled.Algorithm.Execute(req.Facts)
		results[code] = &result
	}

	return &EvaluateBatchResponse{Results: results}, nil
}

// ==================== 辅助函数 ====================

func toRuleSetResponse(rs *RuleSet) *RuleSetResponse {
	return &RuleSetResponse{
		ID:               rs.ID,
		Code:             rs.Code,
		Name:             rs.Name,
		AlgorithmCode:    rs.AlgorithmCode,
		RuleType:         rs.RuleType,
		TargetObject:     rs.TargetObject,
		ConsecutiveCount: rs.ConsecutiveCount,
		CurrentVersion:   rs.CurrentVersion,
		Status:           rs.Status,
		CreatedAt:        rs.CreatedAt.Unix(),
		UpdatedAt:        rs.UpdatedAt.Unix(),
	}
}

func extractAlgorithmCode(def interface{}) (algorithm.AlgorithmCode, error) {
	if def == nil {
		log.Printf("[extractAlgorithmCode] def is nil")
		return "", fmt.Errorf("definition is nil")
	}
	m, ok := def.(map[string]interface{})
	if !ok {
		log.Printf("[extractAlgorithmCode] def is not map, type=%T, value=%v", def, def)
		return "", fmt.Errorf("invalid definition format: %T", def)
	}
	code, ok := m["algorithm_code"].(string)
	if !ok {
		log.Printf("[extractAlgorithmCode] algorithm_code not found, keys=%v", getMapKeys(m))
		return "", fmt.Errorf("missing algorithm_code")
	}
	log.Printf("[extractAlgorithmCode] extracted: %s", code)
	return algorithm.AlgorithmCode(code), nil
}

func getMapKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

func extractParameters(def interface{}) map[string]interface{} {
	m, ok := def.(map[string]interface{})
	if !ok {
		return nil
	}
	params, ok := m["parameters"].(map[string]interface{})
	if !ok {
		return nil
	}
	return params
}

// extractParamCodes 从规则定义中提取实际配置的参数代号及其值
// 返回格式如 "K01=帧计数, V01=1, V02=0, V03=255"
func extractParamCodes(algoCode algorithm.AlgorithmCode, defJSON string, registry *algorithm.Registry) string {
	if defJSON == "" {
		return ""
	}

	var def map[string]interface{}
	if err := json.Unmarshal([]byte(defJSON), &def); err != nil {
		return ""
	}

	params := extractParameters(def)
	if params == nil {
		return ""
	}

	// 获取算法定义，确定有哪些 kv_params
	executor, err := registry.Get(algoCode)
	if err != nil {
		return ""
	}
	algoDef := executor.Definition()
	if len(algoDef.KVParams) == 0 {
		return ""
	}

	// 按 param_code 排序
	sortedKV := make([]algorithm.KVParamMapping, len(algoDef.KVParams))
	copy(sortedKV, algoDef.KVParams)
	sort.Slice(sortedKV, func(i, j int) bool {
		return sortedKV[i].ParamCode < sortedKV[j].ParamCode
	})

	// 提取实际配置的值
	parts := make([]string, 0, len(sortedKV))
	for _, kv := range sortedKV {
		val, exists := params[kv.ParamCode]
		if !exists || val == nil {
			continue
		}
		valStr := fmt.Sprintf("%v", val)
		// 跳过空值
		if valStr == "" || valStr == "0" {
			// 对于 V 参数，0 可能是有效值，仍然显示
			if strings.HasPrefix(kv.ParamCode, "K") && valStr == "" {
				continue
			}
		}
		parts = append(parts, kv.ParamCode+"="+valStr)
	}

	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, ", ")
}

// ==================== 条件组合 ====================

// ListConditionGroups 获取条件组合列表
func (s *Service) ListConditionGroups(ctx context.Context, req *ConditionGroupListRequest) (*ConditionGroupListResponse, error) {
	list, total, err := s.repo.ListConditionGroups(ctx, req.Status, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	resp := &ConditionGroupListResponse{
		List:  make([]*ConditionGroupResponse, 0, len(list)),
		Total: total,
		Page:  req.Page,
		Limit: req.PageSize,
	}
	for _, cg := range list {
		var expr interface{}
		json.Unmarshal([]byte(cg.Expression), &expr)
		resp.List = append(resp.List, &ConditionGroupResponse{
			ID:           cg.ID,
			Code:         cg.Code,
			Name:         cg.Name,
			RuleType:     cg.RuleType,
			TargetObject: cg.TargetObject,
			Expression:   expr,
			Status:       cg.Status,
			CreatedAt:    cg.CreatedAt.Unix(),
			UpdatedAt:    cg.UpdatedAt.Unix(),
		})
	}
	return resp, nil
}

// SaveConditionGroup 保存条件组合（创建或更新）
func (s *Service) SaveConditionGroup(ctx context.Context, code string, req *SaveConditionGroupRequest) error {
	exprBytes, _ := json.Marshal(req.Expression)

	cg, err := s.repo.GetConditionGroupByCode(ctx, code)
	if err != nil {
		// 不存在，创建
		cg = &ConditionGroup{
			Code:       code,
			Name:       req.Name,
			RuleType:   req.RuleType,
			TargetObject: req.TargetObject,
			Expression: string(exprBytes),
			Status:     string(RuleSetStatusDisabled),
		}
		if cg.Name == "" {
			cg.Name = code
		}
		_, err = s.repo.CreateConditionGroup(ctx, cg)
		return err
	}

	// 更新已有
	if req.Name != "" {
		cg.Name = req.Name
	}
	if req.RuleType != "" {
		cg.RuleType = req.RuleType
	}
	if req.TargetObject != "" {
		cg.TargetObject = req.TargetObject
	}
	cg.Expression = string(exprBytes)
	return s.repo.UpdateConditionGroup(ctx, cg)
}

// GetConditionGroup 获取条件组合详情
func (s *Service) GetConditionGroup(ctx context.Context, code string) (*ConditionGroupResponse, error) {
	cg, err := s.repo.GetConditionGroupByCode(ctx, code)
	if err != nil {
		return nil, err
	}
	var expr interface{}
	json.Unmarshal([]byte(cg.Expression), &expr)
	return &ConditionGroupResponse{
		ID:           cg.ID,
		Code:         cg.Code,
		Name:         cg.Name,
		RuleType:     cg.RuleType,
		TargetObject: cg.TargetObject,
		Expression:   expr,
		Status:       cg.Status,
		CreatedAt:    cg.CreatedAt.Unix(),
		UpdatedAt:    cg.UpdatedAt.Unix(),
	}, nil
}

// DeleteConditionGroup 删除条件组合
func (s *Service) DeleteConditionGroup(ctx context.Context, code string) error {
	return s.repo.DeleteConditionGroup(ctx, code)
}

// ToggleConditionGroupStatus 切换条件组合启用/禁用
func (s *Service) ToggleConditionGroupStatus(ctx context.Context, code string) error {
	cg, err := s.repo.GetConditionGroupByCode(ctx, code)
	if err != nil {
		return err
	}
	newStatus := string(RuleSetStatusEnabled)
	if cg.Status == string(RuleSetStatusEnabled) {
		newStatus = string(RuleSetStatusDisabled)
	}
	return s.repo.UpdateConditionGroupStatus(ctx, code, newStatus)
}

// EvaluateConditionGroup 评估条件组合：支持树格式和流程图格式
func (s *Service) EvaluateConditionGroup(ctx context.Context, req *EvaluateConditionGroupRequest) (*EvaluateConditionGroupResponse, error) {
	cg, err := s.repo.GetConditionGroupByCode(ctx, req.ConditionGroupCode)
	if err != nil {
		return nil, err
	}

	snapshot := s.snapshot.Get()

	var expr map[string]interface{}
	if err := json.Unmarshal([]byte(cg.Expression), &expr); err != nil {
		return nil, fmt.Errorf("解析条件组合表达式失败: %w", err)
	}

	var result *algorithm.EvalResult

	// 判断是流程图格式(nodes+edges)还是树格式(children)
	if _, hasNodes := expr["nodes"]; hasNodes {
		result = s.evaluateFlowGraph(expr, snapshot, req.Facts)
	} else {
		result = s.evaluateConditionNode(expr, snapshot, req.Facts)
	}

	return &EvaluateConditionGroupResponse{Result: result}, nil
}

// evaluateFlowGraph 评估流程图格式的条件组合
func (s *Service) evaluateFlowGraph(flow map[string]interface{}, snapshot *algorithm.EngineSnapshot, facts *algorithm.Facts) *algorithm.EvalResult {
	nodes, _ := flow["nodes"].([]interface{})
	edges, _ := flow["edges"].([]interface{})

	// 构建节点索引
	nodeMap := make(map[string]map[string]interface{})
	for _, n := range nodes {
		node, ok := n.(map[string]interface{})
		if !ok {
			continue
		}
		id, _ := node["id"].(string)
		if id != "" {
			nodeMap[id] = node
		}
	}

	// 找到 END 节点，从 END 反向评估
	var endID string
	for id, node := range nodeMap {
		if t, _ := node["type"].(string); t == "end" {
			endID = id
			break
		}
	}

	if endID == "" {
		return &algorithm.EvalResult{Matched: false, Code: "NO_END", Message: "流程缺少 END 节点"}
	}

	// 收集从 START 可达的节点（防止循环）
	visited := make(map[string]*algorithm.EvalResult)

	// 找到 START 节点
	var startID string
	for id, node := range nodeMap {
		if t, _ := node["type"].(string); t == "start" {
			startID = id
			break
		}
	}

	if startID == "" {
		return &algorithm.EvalResult{Matched: false, Code: "NO_START", Message: "流程缺少 START 节点"}
	}

	return s.evaluateFlowNode(startID, nodeMap, edges, snapshot, facts, visited)
}

// evaluateFlowNode 评估单个流程节点
func (s *Service) evaluateFlowNode(
	nodeID string,
	nodeMap map[string]map[string]interface{},
	edges []interface{},
	snapshot *algorithm.EngineSnapshot,
	facts *algorithm.Facts,
	cache map[string]*algorithm.EvalResult,
) *algorithm.EvalResult {
	if cached, ok := cache[nodeID]; ok {
		return cached
	}

	node, ok := nodeMap[nodeID]
	if !ok {
		return &algorithm.EvalResult{Matched: false, Code: "NODE_NOT_FOUND", Message: fmt.Sprintf("节点不存在: %s", nodeID)}
	}

	nodeType, _ := node["type"].(string)

	switch nodeType {
	case "start":
		for _, e := range edges {
			edge, ok := e.(map[string]interface{})
			if !ok {
				continue
			}
			src, _ := edge["source"].(string)
			if src == nodeID {
				tgt, _ := edge["target"].(string)
				return s.evaluateFlowNode(tgt, nodeMap, edges, snapshot, facts, cache)
			}
		}
		return &algorithm.EvalResult{Matched: false, Code: "NO_OUTPUT", Message: "START 节点无输出连接"}

	case "rule":
		data, _ := node["data"].(map[string]interface{})
		ruleCode, _ := data["rule_code"].(string)
		if ruleCode == "" {
			result := &algorithm.EvalResult{Matched: false, Code: "EMPTY_RULE", Message: "规则节点未配置"}
			cache[nodeID] = result
			return result
		}
		compiled, ok := snapshot.Rules[ruleCode]
		if !ok {
			result := &algorithm.EvalResult{Matched: false, Code: "RULE_NOT_FOUND", Message: fmt.Sprintf("规则不存在: %s", ruleCode)}
			cache[nodeID] = result
			return result
		}
		evalResult := compiled.Algorithm.Execute(facts)
		cache[nodeID] = &evalResult
		return &evalResult

	case "logic":
		data, _ := node["data"].(map[string]interface{})
		operator, _ := data["operator"].(string)
		if operator == "" {
			operator = "AND"
		}

		// 收集所有输入节点的结果
		var inputResults []*algorithm.EvalResult
		for _, e := range edges {
			edge, ok := e.(map[string]interface{})
			if !ok {
				continue
			}
			tgt, _ := edge["target"].(string)
			if tgt == nodeID {
				src, _ := edge["source"].(string)
				r := s.evaluateFlowNode(src, nodeMap, edges, snapshot, facts, cache)
				inputResults = append(inputResults, r)
			}
		}

		if len(inputResults) == 0 {
			return &algorithm.EvalResult{Matched: false, Code: "NO_INPUTS", Message: "逻辑节点无输入"}
		}

		matched := operator == "AND"
		var messages []string
		for _, r := range inputResults {
			if operator == "AND" {
				matched = matched && r.Matched
			} else {
				matched = matched || r.Matched
			}
			if r.Message != "" {
				messages = append(messages, r.Message)
			}
		}

		code := "CONDITION_MATCHED"
		if !matched {
			code = "CONDITION_NOT_MATCHED"
		}

		result := &algorithm.EvalResult{
			Matched: matched,
			Code:    code,
			Message: strings.Join(messages, "; "),
		}
		cache[nodeID] = result
		return result

	case "end":
		for _, e := range edges {
			edge, ok := e.(map[string]interface{})
			if !ok {
				continue
			}
			tgt, _ := edge["target"].(string)
			if tgt == nodeID {
				src, _ := edge["source"].(string)
				return s.evaluateFlowNode(src, nodeMap, edges, snapshot, facts, cache)
			}
		}
		return &algorithm.EvalResult{Matched: false, Code: "NO_INPUT", Message: "END 节点无输入连接"}

	default:
		return &algorithm.EvalResult{Matched: false, Code: "UNKNOWN_TYPE", Message: fmt.Sprintf("未知节点类型: %s", nodeType)}
	}
}

// evaluateConditionNode 递归评估条件节点
func (s *Service) evaluateConditionNode(node map[string]interface{}, snapshot *algorithm.EngineSnapshot, facts *algorithm.Facts) *algorithm.EvalResult {
	operator, _ := node["operator"].(string)
	children, _ := node["children"].([]interface{})
	nodeType, _ := node["type"].(string)

	// 叶子节点：评估单个规则
	if nodeType == "rule" {
		ruleCode, _ := node["rule_code"].(string)
		if ruleCode == "" {
			return &algorithm.EvalResult{Matched: false, Code: "INVALID_NODE", Message: "条件节点缺少 rule_code"}
		}
		compiled, ok := snapshot.Rules[ruleCode]
		if !ok {
			return &algorithm.EvalResult{Matched: false, Code: "RULE_NOT_FOUND", Message: fmt.Sprintf("规则不存在: %s", ruleCode)}
		}
		result := compiled.Algorithm.Execute(facts)
		return &result
	}

	// 非叶子节点：评估子节点并组合
	if operator == "" && len(children) == 0 {
		return &algorithm.EvalResult{Matched: false, Code: "INVALID_NODE", Message: "条件节点缺少 operator 或 children"}
	}

	var allMessages []string
	matched := operator == "AND" // AND 默认为 true，OR 默认为 false

	for _, child := range children {
		childNode, ok := child.(map[string]interface{})
		if !ok {
			continue
		}
		result := s.evaluateConditionNode(childNode, snapshot, facts)

		if operator == "AND" {
			if !result.Matched {
				matched = false
			}
		} else if operator == "OR" {
			if result.Matched {
				matched = true
			}
		}

		if result.Message != "" {
			allMessages = append(allMessages, result.Message)
		}
	}

	code := "CONDITION_MATCHED"
	if !matched {
		code = "CONDITION_NOT_MATCHED"
	}

	return &algorithm.EvalResult{
		Matched: matched,
		Code:    code,
		Message: strings.Join(allMessages, "; "),
	}
}

// InitConditionGroups 加载已启用的条件组合到快照（可用于单独的快照管理）
func (s *Service) InitConditionGroups(ctx context.Context) error {
	cgs, err := s.repo.ListPublishedConditionGroups(ctx)
	if err != nil {
		return err
	}
	log.Printf("已加载 %d 个条件组合", len(cgs))
	return nil
}
