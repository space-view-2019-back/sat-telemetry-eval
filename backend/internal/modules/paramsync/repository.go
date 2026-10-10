package paramsync

import (
	"database/sql"
	"fmt"
	"strings"

	"sat-telemetry-eval/backend/internal/platform/database"
)

// Repository 参数同步数据访问层
type Repository struct {
	manager *database.DataSourceManager
}

// NewRepository 创建 Repository
func NewRepository(manager *database.DataSourceManager) *Repository {
	return &Repository{manager: manager}
}

// QuerySatelliteStyles 查所有有效卫星及其所属型号的 styleCode
// 需处理两种挂载：卫星→批次→型号 / 卫星→型号（直挂）
// QuerySatelliteStyles 查有效卫星及其所属型号的 styleCode
// serialNums 为空时查全部有效卫星；非空时只查指定 SATELITE_SERIALNUM 的卫星
// 需处理两种挂载：卫星→批次→型号 / 卫星→型号（直挂）
func (r *Repository) QuerySatelliteStyles(serialNums []int64) ([]SatelliteStyleInfo, error) {
	db, err := r.manager.GetPrimary()
	if err != nil {
		return nil, fmt.Errorf("获取主数据源失败: %w", err)
	}

	var condViaBath, condDirect string
	var args []any
	if len(serialNums) == 0 {
		// 全量：保持原有有效性过滤
		condViaBath = "s.SATELITE_SERIALNUM > 0"
		condDirect = condViaBath
	} else {
		// 指定卫星：两个 UNION 分支各用一组占位符，参数传两遍
		n := len(serialNums)
		phBath := make([]string, n)
		phDirect := make([]string, n)
		for i := 0; i < n; i++ {
			phBath[i] = fmt.Sprintf("@p%d", i+1)
			phDirect[i] = fmt.Sprintf("@p%d", i+1+n)
		}
		condViaBath = "s.SATELITE_SERIALNUM IN (" + strings.Join(phBath, ", ") + ")"
		condDirect = "s.SATELITE_SERIALNUM IN (" + strings.Join(phDirect, ", ") + ")"
		for _, v := range serialNums {
			args = append(args, v)
		}
		args = append(args, args...)
	}

	query := fmt.Sprintf(`
		SELECT s.SATELITE_GUID, s.SATELITE_NAME, ISNULL(LTRIM(RTRIM(s.SATELITE_CODE)), ''), st.STYLE_CODE
		FROM G_SATELITE s
		INNER JOIN G_BATH b ON s.PARENT_GUID = b.BATH_GUID
		INNER JOIN G_STYLE st ON b.STYLE_GUID = st.STYLE_GUID
		WHERE %s

		UNION ALL

		SELECT s.SATELITE_GUID, s.SATELITE_NAME, ISNULL(LTRIM(RTRIM(s.SATELITE_CODE)), ''), st.STYLE_CODE
		FROM G_SATELITE s
		INNER JOIN G_STYLE st ON s.PARENT_GUID = st.STYLE_GUID
		WHERE %s
	`, condViaBath, condDirect)
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("查询卫星型号信息失败: %w", err)
	}
	defer rows.Close()

	var list []SatelliteStyleInfo
	for rows.Next() {
		var info SatelliteStyleInfo
		if err := rows.Scan(&info.SatGUID, &info.SatName, &info.SatCode, &info.StyleCode); err != nil {
			return nil, fmt.Errorf("扫描卫星型号信息失败: %w", err)
		}
		list = append(list, info)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历卫星型号信息失败: %w", err)
	}
	return list, nil
}

// QueryParaClasses 查参数包列表（B_PARA_CLASS，与判读模块同源）
func (r *Repository) QueryParaClasses(styleCode string) ([]ParaClassRow, error) {
	result, err := r.manager.Execute(styleCode, func(db *sql.DB) (any, error) {
		query := `
			SELECT PARA_CLASS_GUID, CLASS_NAME, ISNULL(MODIFY_DESC, '')
			FROM B_PARA_CLASS
			ORDER BY CLASS_NAME
		`
		rows, err := db.Query(query)
		if err != nil {
			return nil, fmt.Errorf("查询B_PARA_CLASS失败: %w", err)
		}
		defer rows.Close()

		var list []ParaClassRow
		for rows.Next() {
			var p ParaClassRow
			if err := rows.Scan(&p.ParaClassGUID, &p.ClassName, &p.ModifyDesc); err != nil {
				return nil, fmt.Errorf("扫描B_PARA_CLASS失败: %w", err)
			}
			list = append(list, p)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("遍历B_PARA_CLASS失败: %w", err)
		}
		return list, nil
	})
	if err != nil {
		return nil, err
	}
	list, ok := result.([]ParaClassRow)
	if !ok {
		return nil, fmt.Errorf("QueryParaClasses: unexpected result type")
	}
	return list, nil
}

// QueryParams 查全部参数（含 PARA_CLASS_GUID 用于 GUID 归包）
// QueryParams 查指定卫星下的参数（PARENT_GUID = SATELITE_GUID，第1层关联，每个参数唯一）
func (r *Repository) QueryParams(styleCode string, satGUIDs []int64) ([]ParamRow, error) {
	if len(satGUIDs) == 0 {
		return nil, nil
	}
	placeholders := make([]string, len(satGUIDs))
	args := make([]any, len(satGUIDs))
	for i, g := range satGUIDs {
		placeholders[i] = fmt.Sprintf("@p%d", i+1)
		args[i] = g
	}

	result, err := r.manager.Execute(styleCode, func(db *sql.DB) (any, error) {
		query := fmt.Sprintf(`
			SELECT PARA_CODE, PARA_NAME, PROC_ID, PROC_DESC, PARA_CLASS_GUID, PARENT_GUID
			FROM B_PARAM
			WHERE PARENT_GUID IN (%s)
			ORDER BY PARA_CODE
		`, strings.Join(placeholders, ", "))
		rows, err := db.Query(query, args...)
		if err != nil {
			return nil, fmt.Errorf("查询B_PARAM失败: %w", err)
		}
		defer rows.Close()

		var list []ParamRow
		for rows.Next() {
			var p ParamRow
			if err := rows.Scan(&p.ParaCode, &p.ParaName, &p.ProcID, &p.ProcDesc, &p.ParaClassGUID, &p.ParentGUID); err != nil {
				return nil, fmt.Errorf("扫描B_PARAM失败: %w", err)
			}
			list = append(list, p)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("遍历B_PARAM失败: %w", err)
		}
		return list, nil
	})
	if err != nil {
		return nil, err
	}
	list, ok := result.([]ParamRow)
	if !ok {
		return nil, fmt.Errorf("QueryParams: unexpected result type")
	}
	return list, nil
}
