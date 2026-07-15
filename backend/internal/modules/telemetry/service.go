package telemetry

import (
	"fmt"
	"sort"
	"strconv"
)

// Service 遥测业务逻辑层
type Service struct {
	repo *Repository
}

// NewService 创建遥测服务
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// satelliteInfo 卫星信息（内部使用）
type satelliteInfo struct {
	dbName    string
	styleCode string
	serialNum int64
}

// GetParamGroups 获取参数包分组
// 对应 Java: PkgController.paramGroup()
// 构建树形结构: SystemClassGroup -> PackageGroup -> PackageParamGroup
func (s *Service) GetParamGroups(req ParamGroupRequest) ([]SystemClassGroup, error) {
	// 1. 解析卫星ID并获取卫星信息
	satInfos := make(map[int64]satelliteInfo)
	for _, idStr := range req.SatelliteIds {
		satID, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("无效的卫星ID: %s", idStr)
		}

		dbName, styleCode, serialNum, err := s.repo.QuerySatelliteDBName(satID)
		if err != nil {
			return nil, fmt.Errorf("查询卫星信息失败(satID=%s): %w", idStr, err)
		}
		satInfos[satID] = satelliteInfo{dbName: dbName, styleCode: styleCode, serialNum: serialNum}
	}

	// 2. 按 styleCode 去重查询，避免相同数据源重复查询
	type styleData struct {
		sysClasses  []SysClass
		paraClasses []ParaClass
		params      []Param
	}
	styleCache := make(map[string]*styleData)

	type satelliteData struct {
		satID int64
		info  satelliteInfo
		data  *styleData
	}
	var allData []satelliteData

	for satID, info := range satInfos {
		sd, cached := styleCache[info.styleCode]
		if !cached {
			sysClasses, err := s.repo.QuerySysClasses(info.styleCode)
			if err != nil {
				return nil, fmt.Errorf("查询系统分类失败(satID=%d): %w", satID, err)
			}
			paraClasses, err := s.repo.QueryParaClasses(info.styleCode)
			if err != nil {
				return nil, fmt.Errorf("查询参数分类失败(satID=%d): %w", satID, err)
			}
			params, err := s.repo.QueryParams(info.styleCode)
			if err != nil {
				return nil, fmt.Errorf("查询参数失败(satID=%d): %w", satID, err)
			}
			sd = &styleData{
				sysClasses:  sysClasses,
				paraClasses: paraClasses,
				params:      params,
			}
			styleCache[info.styleCode] = sd
		}

		allData = append(allData, satelliteData{
			satID: satID,
			info:  info,
			data:  sd,
		})
	}

	// 3. 构建树形结构（对应 Java: SystemClassGroup -> PackageGroup(ParaClass) -> PackageParamGroup）
	// pkgCode = ParaClass.ShowCode()（ClassName + ModifyDesc），与 Java BParaClass.showCode() 一致
	type paramEntry struct {
		param  Param
		satIds map[string]string // satID -> formatted paramId
	}
	// sysCode -> pkgCode -> paramShowCode -> paramEntry
	sysPkgParams := make(map[string]map[string]map[string]*paramEntry)
	// sysCode -> pkgCode -> satID -> pkgID
	sysPkgIds := make(map[string]map[string]map[string]string)

	for _, data := range allData {
		satIDStr := fmt.Sprintf("%d", data.satID)

		// 构建 ParaClass.ParentID -> []ParaClass 映射
		paraClassByParentID := make(map[int64][]ParaClass)
		for _, pc := range data.data.paraClasses {
			paraClassByParentID[pc.ParentID] = append(paraClassByParentID[pc.ParentID], pc)
		}

		// 构建 ParaClass.ID -> []Param 映射
		paramsByClassID := make(map[int64][]Param)
		for _, p := range data.data.params {
			paramsByClassID[p.ParaClassID] = append(paramsByClassID[p.ParaClassID], p)
		}

		// 按 sysCode -> pkgCode(ParaClass.ShowCode) 组织参数
		for _, sc := range data.data.sysClasses {
			if _, ok := sysPkgParams[sc.SysCode]; !ok {
				sysPkgParams[sc.SysCode] = make(map[string]map[string]*paramEntry)
				sysPkgIds[sc.SysCode] = make(map[string]map[string]string)
			}

			paraClasses := paraClassByParentID[sc.ID]
			for _, pc := range paraClasses {
				pkgCode := pc.ShowCode() // ClassName + ModifyDesc，与 Java 一致

				if _, ok := sysPkgParams[sc.SysCode][pkgCode]; !ok {
					sysPkgParams[sc.SysCode][pkgCode] = make(map[string]*paramEntry)
					sysPkgIds[sc.SysCode][pkgCode] = make(map[string]string)
				}

				// pkgId: {serialNum}_{className}（与原项目一致，WebSocket 订阅使用此格式）
				sysPkgIds[sc.SysCode][pkgCode][satIDStr] = fmt.Sprintf("%d_%s", data.info.serialNum, pc.ClassName)

				// 收集该 ParaClass 下的参数
				params := paramsByClassID[pc.ID]
				for _, p := range params {
					showCode := p.ShowCode()
					if _, ok := sysPkgParams[sc.SysCode][pkgCode][showCode]; !ok {
						sysPkgParams[sc.SysCode][pkgCode][showCode] = &paramEntry{
							param:  p,
							satIds: make(map[string]string),
						}
					}
					sysPkgParams[sc.SysCode][pkgCode][showCode].satIds[satIDStr] = fmt.Sprintf("%d_%s_%s", data.info.serialNum, pc.ClassName, p.Code)
				}
			}
		}
	}

	// 4. 构建最终结果（确保 slice 不为 nil，避免前端 JSON 解析 null）
	result := make([]SystemClassGroup, 0, len(sysPkgParams))
	for sysCode, pkgMap := range sysPkgParams {
		scg := SystemClassGroup{
			SysCode:       sysCode,
			PackageGroups: make([]PackageGroup, 0, len(pkgMap)),
		}

		for pkgCode, paramMap := range pkgMap {
			pg := PackageGroup{
				PkgCode:   pkgCode,
				PkgId:     sysPkgIds[sysCode][pkgCode],
				ParamList: make([]PackageParamGroup, 0, len(paramMap)),
			}

			for _, entry := range paramMap {
				pg.ParamList = append(pg.ParamList, PackageParamGroup{
					Pc:      entry.param.ShowCode(),
					Pn:      entry.param.Name,
					ParamId: entry.satIds,
				})
			}

			scg.PackageGroups = append(scg.PackageGroups, pg)
		}

		// 按 pkgCode 升序排序
		sort.Slice(scg.PackageGroups, func(i, j int) bool {
			return scg.PackageGroups[i].PkgCode < scg.PackageGroups[j].PkgCode
		})

		result = append(result, scg)
	}

	return result, nil
}
