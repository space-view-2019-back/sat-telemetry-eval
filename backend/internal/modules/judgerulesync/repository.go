package judgerulesync

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	"sat-telemetry-eval/backend/internal/platform/database"
	"sat-telemetry-eval/backend/internal/platform/log"
)

// Repository 判读规则同步数据访问层
type Repository struct {
	manager *database.DataSourceManager
}

// NewRepository 创建 Repository
func NewRepository(manager *database.DataSourceManager) *Repository {
	return &Repository{manager: manager}
}

// QuerySatelliteStyles 查所有有效卫星及其所属型号的 styleCode
// 需处理两种挂载：卫星→批次→型号 / 卫星→型号（直挂）
// serialNums 为空时查全部有效卫星；非空时只查指定 SATELITE_SERIALNUM 的卫星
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

	// satelliteCode 取 SATELITE_CODE（平台 b_satellite.satellite_code 的口径），
	// 不用 SATELITE_SERIALNUM：两者都会出现在平台侧，但 b_satellite 现存数据是 SATELITE_CODE。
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

// QueryAlgorithms 从主数据源加载 B_ALGORITHM
func (r *Repository) QueryAlgorithms() ([]AlgorithmInfo, error) {
	db, err := r.manager.GetPrimary()
	if err != nil {
		return nil, fmt.Errorf("获取主数据源失败: %w", err)
	}

	query := `SELECT ALGORITHM_GUID, ALGORITHM_NAME, ISNULL(ALGORITHM_FUN, '') FROM B_ALGORITHM ORDER BY ALGORITHM_GUID`
	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("查询B_ALGORITHM失败: %w", err)
	}
	defer rows.Close()

	var list []AlgorithmInfo
	for rows.Next() {
		var a AlgorithmInfo
		if err := rows.Scan(&a.AlgorithmGUID, &a.AlgorithmName, &a.AlgorithmFun); err != nil {
			return nil, fmt.Errorf("扫描B_ALGORITHM失败: %w", err)
		}
		list = append(list, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历B_ALGORITHM失败: %w", err)
	}
	return list, nil
}

// QueryMonitorJudges 查询指定卫星下的常监视判读规则（B_USU_JUDGE + B_NOCMD_JUDGE）
func (r *Repository) QueryMonitorJudges(styleCode string, satGUID int64) ([]MonitorJudgeRow, error) {
	result, err := r.manager.Execute(styleCode, func(db *sql.DB) (any, error) {
		// B_USU_JUDGE（常监视判读-模拟量）
		usuQuery := `
			SELECT GU_ID, PARENT_GUID, ISNULL(JUG_CODE, ''), ALG_GUID,
			       ISNULL(JUG_DESC, ''),
			       VALUE01, VALUE02, VALUE03, VALUE04, VALUE05,
			       VALUE06, VALUE07, VALUE08, VALUE09, VALUE10,
			       VALUE11, VALUE12, VALUE13, VALUE14, VALUE15,
			       VALUE16, VALUE17, VALUE18, VALUE19, VALUE20
			FROM B_USU_JUDGE
			WHERE PARENT_GUID = @p1
			ORDER BY JUG_CODE
		`
		usuRows, err := db.Query(usuQuery, satGUID)
		if err != nil {
			return nil, fmt.Errorf("查询B_USU_JUDGE失败: %w", err)
		}
		defer usuRows.Close()

		var list []MonitorJudgeRow
		for usuRows.Next() {
			var row MonitorJudgeRow
			row.SourceType = "usu"
			if err := scanMonitorJudgeRow(usuRows, &row); err != nil {
				return nil, err
			}
			list = append(list, row)
		}
		if err := usuRows.Err(); err != nil {
			return nil, fmt.Errorf("遍历B_USU_JUDGE失败: %w", err)
		}

		// B_NOCMD_JUDGE（常监视判读-数字量/状态）
		nocmdQuery := `
			SELECT GU_ID, PARENT_GUID, ISNULL(JUG_CODE, ''), ALG_GUID,
			       ISNULL(JUG_DESC, ''), ISNULL(TIME_OUT, 0),
			       VALUE01, VALUE02, VALUE03, VALUE04, VALUE05,
			       VALUE06, VALUE07, VALUE08, VALUE09, VALUE10,
			       VALUE11, VALUE12, VALUE13, VALUE14, VALUE15,
			       VALUE16, VALUE17, VALUE18, VALUE19, VALUE20
			FROM B_NOCMD_JUDGE
			WHERE PARENT_GUID = @p1
			ORDER BY JUG_CODE
		`
		nocmdRows, err := db.Query(nocmdQuery, satGUID)
		if err != nil {
			return nil, fmt.Errorf("查询B_NOCMD_JUDGE失败: %w", err)
		}
		defer nocmdRows.Close()

		for nocmdRows.Next() {
			var row MonitorJudgeRow
			row.SourceType = "nocmd"
			if err := scanMonitorJudgeRowWithTimeout(nocmdRows, &row); err != nil {
				return nil, err
			}
			list = append(list, row)
		}
		if err := nocmdRows.Err(); err != nil {
			return nil, fmt.Errorf("遍历B_NOCMD_JUDGE失败: %w", err)
		}

		return list, nil
	})
	if err != nil {
		return nil, err
	}
	list, ok := result.([]MonitorJudgeRow)
	if !ok {
		return nil, fmt.Errorf("QueryMonitorJudges: unexpected result type")
	}
	return list, nil
}

// scanMonitorJudgeRow 扫描 B_USU_JUDGE 行（无 TIME_OUT）
func scanMonitorJudgeRow(rows *sql.Rows, row *MonitorJudgeRow) error {
	return rows.Scan(
		&row.GUID, &row.ParentGUID, &row.JugCode, &row.AlgGUID, &row.JugDesc,
		&row.Values[0], &row.Values[1], &row.Values[2], &row.Values[3], &row.Values[4],
		&row.Values[5], &row.Values[6], &row.Values[7], &row.Values[8], &row.Values[9],
		&row.Values[10], &row.Values[11], &row.Values[12], &row.Values[13], &row.Values[14],
		&row.Values[15], &row.Values[16], &row.Values[17], &row.Values[18], &row.Values[19],
	)
}

// scanMonitorJudgeRowWithTimeout 扫描 B_NOCMD_JUDGE 行（含 TIME_OUT）
func scanMonitorJudgeRowWithTimeout(rows *sql.Rows, row *MonitorJudgeRow) error {
	var timeout sql.NullInt64
	err := rows.Scan(
		&row.GUID, &row.ParentGUID, &row.JugCode, &row.AlgGUID, &row.JugDesc, &timeout,
		&row.Values[0], &row.Values[1], &row.Values[2], &row.Values[3], &row.Values[4],
		&row.Values[5], &row.Values[6], &row.Values[7], &row.Values[8], &row.Values[9],
		&row.Values[10], &row.Values[11], &row.Values[12], &row.Values[13], &row.Values[14],
		&row.Values[15], &row.Values[16], &row.Values[17], &row.Values[18], &row.Values[19],
	)
	if err != nil {
		return err
	}
	row.TimeOut = timeout
	return nil
}

// QueryCodecBySatGUIDs 批量查询指定卫星的 B_CODEC 帧中断相关字段（主库 HT2_GLOBAL）
// 仅取 CODEC_KEY IN ('TM_NUMPOS','TM_PERIOD')，按 (satGUID, key) 组织便于生成 map。
// satGUIDs 为空时直接返回空 map（不发起查询）。
func (r *Repository) QueryCodecBySatGUIDs(satGUIDs []int64) (map[int64]CodecInfo, error) {
	if len(satGUIDs) == 0 {
		return map[int64]CodecInfo{}, nil
	}
	db, err := r.manager.GetPrimary()
	if err != nil {
		return nil, fmt.Errorf("获取主数据源失败: %w", err)
	}

	placeholders := make([]string, len(satGUIDs))
	args := make([]any, len(satGUIDs))
	for i, g := range satGUIDs {
		placeholders[i] = fmt.Sprintf("@p%d", i+1)
		args[i] = g
	}

	query := fmt.Sprintf(`
		SELECT PARENT_GUID, CODEC_KEY, CODEC_VALUE
		FROM B_CODEC
		WHERE PARENT_GUID IN (%s)
		  AND CODEC_KEY IN ('TM_NUMPOS', 'TM_PERIOD')
	`, strings.Join(placeholders, ", "))
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("查询B_CODEC失败: %w", err)
	}
	defer rows.Close()

	result := make(map[int64]CodecInfo, len(satGUIDs))
	for rows.Next() {
		var (
			satGUID int64
			key     string
			value   sql.NullString
		)
		if err := rows.Scan(&satGUID, &key, &value); err != nil {
			return nil, fmt.Errorf("扫描B_CODEC失败: %w", err)
		}
		info := result[satGUID]
		info.SatGUID = satGUID
		switch key {
		case "TM_NUMPOS":
			if v, err := strconv.Atoi(value.String); err == nil {
				info.TMNumPos = v
			} else {
				log.Warn("[JudgeRuleSync] B_CODEC.PARENT_GUID=%d TM_NUMPOS=%q 无法解析: %v", satGUID, value.String, err)
			}
		case "TM_PERIOD":
			if v, err := strconv.Atoi(value.String); err == nil {
				info.TMPeriod = v
			} else {
				log.Warn("[JudgeRuleSync] B_CODEC.PARENT_GUID=%d TM_PERIOD=%q 无法解析: %v", satGUID, value.String, err)
			}
		}
		result[satGUID] = info
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历B_CODEC失败: %w", err)
	}
	return result, nil
}

// QueryMonitorParaClasses 查询"常监视判读规则"左侧的包列表（B_PARA_CLASS，子库）
// 对应 judge 模块 GetParaClasses 的左侧包数据源；这里只用 CLASS_NAME 作为 parameterCode。
func (r *Repository) QueryMonitorParaClasses(styleCode string) ([]ParaClassRow, error) {
	result, err := r.manager.Execute(styleCode, func(db *sql.DB) (any, error) {
		query := `SELECT PARA_CLASS_GUID, CLASS_NAME, ISNULL(MODIFY_DESC, '')
			FROM B_PARA_CLASS
			WHERE CLASS_NAME IS NOT NULL AND LTRIM(RTRIM(CLASS_NAME)) <> ''
			ORDER BY CLASS_NAME`
		rows, err := db.Query(query)
		if err != nil {
			return nil, fmt.Errorf("查询B_PARA_CLASS失败: %w", err)
		}
		defer rows.Close()

		var list []ParaClassRow
		for rows.Next() {
			var pc ParaClassRow
			if err := rows.Scan(&pc.ParaClassGUID, &pc.ClassName, &pc.ModifyDesc); err != nil {
				return nil, fmt.Errorf("扫描B_PARA_CLASS失败: %w", err)
			}
			list = append(list, pc)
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
		return nil, fmt.Errorf("QueryMonitorParaClasses: unexpected result type")
	}
	return list, nil
}

// joinValues 调试用：拼接非空 VALUE
func joinValues(vals [20]string) string {
	var parts []string
	for i, v := range vals {
		if v != "" {
			parts = append(parts, fmt.Sprintf("V%02d=%s", i+1, v))
		}
	}
	return strings.Join(parts, " ")
}
