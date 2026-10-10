package instructionsync

import (
	"database/sql"
	"fmt"
	"strings"

	"sat-telemetry-eval/backend/internal/platform/database"
)

// Repository 卫星指令同步数据访问层
type Repository struct {
	manager *database.DataSourceManager
}

// NewRepository 创建 Repository
func NewRepository(manager *database.DataSourceManager) *Repository {
	return &Repository{manager: manager}
}

// QuerySatellites 查有效卫星及其型号、批次挂载键
// 需处理两种挂载：卫星→批次→型号 / 卫星→型号（直挂，与 paramsync 一致）
// serialNums 为空时查全部有效卫星；非空时只查指定 SATELITE_SERIALNUM 的卫星
func (r *Repository) QuerySatellites(serialNums []int64) ([]SatelliteSourceInfo, error) {
	db, err := r.manager.GetPrimary()
	if err != nil {
		return nil, fmt.Errorf("获取主数据源失败: %w", err)
	}

	var condViaBath, condDirect string
	var args []any
	if len(serialNums) == 0 {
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

	// satelliteCode 取 SATELITE_CODE（平台 b_satellite.satellite_code 的口径），
	// 不用 SATELITE_SERIALNUM：两者都会出现在平台侧，但 b_satellite 现存数据是 SATELITE_CODE。
	query := fmt.Sprintf(`
		SELECT s.SATELITE_GUID, s.SATELITE_NAME, ISNULL(LTRIM(RTRIM(s.SATELITE_CODE)), ''), st.STYLE_CODE, b.BATH_GUID
		FROM G_SATELITE s
		INNER JOIN G_BATH b ON s.PARENT_GUID = b.BATH_GUID
		INNER JOIN G_STYLE st ON b.STYLE_GUID = st.STYLE_GUID
		WHERE %s

		UNION ALL

		SELECT s.SATELITE_GUID, s.SATELITE_NAME, ISNULL(LTRIM(RTRIM(s.SATELITE_CODE)), ''), st.STYLE_CODE, 0
		FROM G_SATELITE s
		INNER JOIN G_STYLE st ON s.PARENT_GUID = st.STYLE_GUID
		WHERE %s
	`, condViaBath, condDirect)
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("查询卫星型号信息失败: %w", err)
	}
	defer rows.Close()

	var list []SatelliteSourceInfo
	for rows.Next() {
		var info SatelliteSourceInfo
		if err := rows.Scan(&info.SatGUID, &info.SatName, &info.SatCode, &info.StyleCode, &info.BathGUID); err != nil {
			return nil, fmt.Errorf("扫描卫星信息失败: %w", err)
		}
		list = append(list, info)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历卫星信息失败: %w", err)
	}
	return list, nil
}

// QueryCommands 查指定挂载键下的全部指令（B_COMMAND ⋈ B_CMD_CLASS）
// mountGUIDs 为卫星 GUID / 批次 GUID，命中任一即属于该卫星；
// 返回行携带 PARENT_GUID，供调用方按卫星的挂载键在内存归组。
// 单个 styleCode 内的所有卫星挂载键一次性传入即可，避免逐卫星 N+1 查询。
func (r *Repository) QueryCommands(styleCode string, mountGUIDs []int64) ([]CommandRow, error) {
	if len(mountGUIDs) == 0 {
		return nil, nil
	}
	placeholders := make([]string, len(mountGUIDs))
	args := make([]any, len(mountGUIDs))
	for i, g := range mountGUIDs {
		placeholders[i] = fmt.Sprintf("@p%d", i+1)
		args[i] = g
	}

	result, err := r.manager.Execute(styleCode, func(db *sql.DB) (any, error) {
		query := fmt.Sprintf(`
			SELECT c.PARENT_GUID, ISNULL(cc.CMD_CLASS_NAME, ''), ISNULL(cc.CMD_CLASS_OTHERNAME, ''),
			       ISNULL(c.CMD_CODE, ''), ISNULL(c.CMD_NAME, '')
			FROM B_COMMAND c
			INNER JOIN B_CMD_CLASS cc ON c.CMD_CLASS_GUID = cc.CMD_CLASS_GUID
			WHERE c.PARENT_GUID IN (%s)
			ORDER BY cc.CMD_CLASS_NAME, c.CMD_CODE
		`, strings.Join(placeholders, ", "))
		rows, err := db.Query(query, args...)
		if err != nil {
			return nil, fmt.Errorf("查询B_COMMAND失败: %w", err)
		}
		defer rows.Close()

		var list []CommandRow
		for rows.Next() {
			var row CommandRow
			if err := rows.Scan(&row.ParentGUID, &row.GroupCode, &row.GroupName, &row.CmdCode, &row.CmdName); err != nil {
				return nil, fmt.Errorf("扫描B_COMMAND失败: %w", err)
			}
			list = append(list, row)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("遍历B_COMMAND失败: %w", err)
		}
		return list, nil
	})
	if err != nil {
		return nil, err
	}
	list, ok := result.([]CommandRow)
	if !ok {
		return nil, fmt.Errorf("QueryCommands: unexpected result type")
	}
	return list, nil
}
