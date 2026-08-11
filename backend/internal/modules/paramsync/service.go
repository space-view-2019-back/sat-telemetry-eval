package paramsync

import (
	"context"
	"strings"

	"sat-telemetry-eval/backend/internal/platform/log"
)

// Service 参数同步业务层
type Service struct {
	repo   *Repository
	client *Client
}

// NewService 创建 Service
func NewService(repo *Repository, client *Client) *Service {
	return &Service{repo: repo, client: client}
}

// SyncAll 执行同步：查卫星 → 按型号查参数 → 归包组装 → 推送
// serialNums 为空时同步全部有效卫星；非空时只同步指定 SATELITE_SERIALNUM 的卫星
// SyncAll 执行同步：查卫星 → 按型号查参数 → 归包组装 → 推送
// serialNums 为空时同步全部有效卫星；非空时只同步指定 SATELITE_SERIALNUM 的卫星
func (s *Service) SyncAll(serialNums []int64) error {
	// 1. 查卫星 + styleCode（可按序列号过滤）
	satellites, err := s.repo.QuerySatelliteStyles(serialNums)
	if err != nil {
		return err
	}
	log.Info("[ParamSync] 查询到卫星数量: %d", len(satellites))
	if len(satellites) == 0 {
		log.Warn("[ParamSync] 未查询到任何卫星（serialNums=%v），跳过推送", serialNums)
		return nil
	}

	// 2. 按 styleCode 分组
	styleGroups := groupByStyleCode(satellites)
	log.Info("[ParamSync] 按型号(styleCode)分组数量: %d", len(styleGroups))

	var allData []SatelliteSyncData

	for styleCode, satGroup := range styleGroups {
		// 2a. 查 B_PARA_CLASS（参数包）；失败不阻断其他 styleCode
		paraClasses, err := s.repo.QueryParaClasses(styleCode)
		if err != nil {
			log.Error("[ParamSync] 查询参数包失败 styleCode=%s: %v", styleCode, err)
			continue
		}

		// 2b. 按卫星查 B_PARAM（PARENT_GUID = SATELITE_GUID，第1层关联，每个参数只1行）
		satGUIDs := make([]int64, 0, len(satGroup))
		for _, sat := range satGroup {
			satGUIDs = append(satGUIDs, sat.SatGUID)
		}
		params, err := s.repo.QueryParams(styleCode, satGUIDs)
		if err != nil {
			log.Error("[ParamSync] 查询参数失败 styleCode=%s: %v", styleCode, err)
			continue
		}
		log.Info("[ParamSync] 组装 styleCode=%s: 卫星=%d, 参数包=%d, 参数行=%d", styleCode, len(satGroup), len(paraClasses), len(params))

		// 2c. 参数按所属卫星归组
		paramsBySat := make(map[int64][]ParamRow, len(satGroup))
		for _, p := range params {
			paramsBySat[p.ParentGUID] = append(paramsBySat[p.ParentGUID], p)
		}

		// 2d. 每个卫星用自己的参数独立组装 packageList（跨卫星不再共享，避免重复）
		for _, sat := range satGroup {
			allData = append(allData, SatelliteSyncData{
				SatelliteName: sat.SatName,
				SatelliteCode: sat.SatCode,
				Source:        0,
				PackageList:   buildPackageList(paraClasses, paramsBySat[sat.SatGUID]),
			})
		}
	}

	// 3. 推送
	log.Info("[ParamSync] 组装完成，待推送卫星数量: %d", len(allData))
	return s.client.Push(context.Background(), allData)
}

// groupByStyleCode 按 styleCode 对卫星分组
func groupByStyleCode(satellites []SatelliteStyleInfo) map[string][]SatelliteStyleInfo {
	groups := make(map[string][]SatelliteStyleInfo)
	for _, sat := range satellites {
		groups[sat.StyleCode] = append(groups[sat.StyleCode], sat)
	}
	return groups
}

// buildPackageList 将 B_PARAM 通过 PARA_CLASS_GUID 外键归入 B_PARA_CLASS
// 替代原来的 PARA_CODE[:2] 截取匹配，与判读模块使用同一套参数包数据源
// procIDMapping 本地 PROC_ID → 远程 procId 转换映射（推送给远程平台时使用）
var procIDMapping = map[int]int{
	1901: 67,
	1902: 68,
	1903: 69,
	1904: 70,
	1905: 77,
	1906: 82,
	1907: 84,
	1908: 87,
	1909: 88,
}

// convertProcID 将本地 PROC_ID 转换为远程 procId；未命中映射时统一转为 82
func convertProcID(procID int) int {
	if mapped, ok := procIDMapping[procID]; ok {
		return mapped
	}
	return 82
}

func buildPackageList(paraClasses []ParaClassRow, params []ParamRow) []PackageSync {
	// 1. 初始化参数包（按 ClassName 排序，保证空包也出现且输出顺序确定）
	packages := make([]PackageSync, 0, len(paraClasses))
	pkgIndex := make(map[int64]int, len(paraClasses)) // PARA_CLASS_GUID → packages 下标

	for i, pc := range paraClasses {
		pkgIndex[pc.ParaClassGUID] = i
		packages = append(packages, PackageSync{
			PackageCode: pc.ClassName,
			PackageName: strings.TrimPrefix(pc.ModifyDesc.String, "_"),
			ParamList:   []ParamSync{},
		})
	}

	// 2. 遍历参数，通过 PARA_CLASS_GUID 外键归包
	unmatched := 0
	for _, p := range params {
		if !p.ParaClassGUID.Valid {
			unmatched++
			continue
		}
		idx, ok := pkgIndex[p.ParaClassGUID.Int64]
		if !ok {
			unmatched++
			continue
		}
		packages[idx].ParamList = append(packages[idx].ParamList, ParamSync{
			ParamCode: p.ParaCode,
			ParamName: p.ParaName,
			ProcId:    convertProcID(int(p.ProcID.Int64)), // NullInt64 无效时 = 0；推送前做本地→远程映射
			ProcDesc:  p.ProcDesc.String,                  // NullString 无效时 = ""
		})
	}

	if unmatched > 0 {
		log.Warn("[ParamSync] %d 个参数未关联到参数包（PARA_CLASS_GUID 为空或无效）", unmatched)
	}

	return packages
}

