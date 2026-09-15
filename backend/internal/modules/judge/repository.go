package judge

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	"sat-telemetry-eval/backend/internal/platform/database"
)

// Repository 判读数据访问层
type Repository struct {
	manager *database.DataSourceManager
}

// NewRepository 创建判读数据访问层
func NewRepository(manager *database.DataSourceManager) *Repository {
	return &Repository{manager: manager}
}

// QueryStyles 查询可用型号列表（主数据源 G_STYLE）
func (r *Repository) QueryStyles() ([]StyleInfo, error) {
	db, err := r.manager.GetPrimary()
	if err != nil {
		return nil, fmt.Errorf("获取主数据源失败: %w", err)
	}

	query := `SELECT STYLE_GUID, STYLE_CODE, STYLE_NAME FROM G_STYLE ORDER BY STYLE_CODE`
	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("查询G_STYLE失败: %w", err)
	}
	defer rows.Close()

	// 仅保留已成功注册数据源的型号：G_STYLE 中指向的库不存在或连接失败时，
	// 启动阶段会跳过注册（见 InitSQLServer），此类型号若下发前端，后续判读查询必报"数据源未找到"
	available := make(map[string]bool)
	for _, name := range r.manager.Names() {
		available[name] = true
	}

	var list []StyleInfo
	for rows.Next() {
		var s StyleInfo
		if err := rows.Scan(&s.StyleGUID, &s.StyleCode, &s.StyleName); err != nil {
			return nil, fmt.Errorf("扫描G_STYLE失败: %w", err)
		}
		if !available[s.StyleCode] {
			continue
		}
		list = append(list, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历G_STYLE失败: %w", err)
	}
	return list, nil
}

// QueryParaClasses queries parameter package groups (SysClass -> ParaClass tree)
func (r *Repository) QueryParaClasses(styleCode string) ([]ParaClassGroup, error) {
	result, err := r.manager.Execute(styleCode, func(db *sql.DB) (any, error) {
		sysRows, err := db.Query(`SELECT GU_ID, SYS_NAME, SYS_CODE, ISNULL(MODIFY_DESC, '') FROM B_SYS_CLASS ORDER BY SYS_CODE`)
		if err != nil {
			return nil, fmt.Errorf("查询B_SYS_CLASS失败: %w", err)
		}
		defer sysRows.Close()

		var sysClasses []SysClass
		for sysRows.Next() {
			var sc SysClass
			if err := sysRows.Scan(&sc.GUID, &sc.SYSName, &sc.SYSCode, &sc.ModifyDesc); err != nil {
				return nil, fmt.Errorf("扫描B_SYS_CLASS失败: %w", err)
			}
			sysClasses = append(sysClasses, sc)
		}

		pkgRows, err := db.Query(`SELECT PARA_CLASS_GUID, PARENT_GUID, STYLE_GUID, CLASS_NAME, ISNULL(MODIFY_DESC, '') FROM B_PARA_CLASS ORDER BY CLASS_NAME`)
		if err != nil {
			return nil, fmt.Errorf("查询B_PARA_CLASS失败: %w", err)
		}
		defer pkgRows.Close()

		pkgMap := make(map[int64][]ParaClassDTO)
		for pkgRows.Next() {
			var pc ParaClass
			if err := pkgRows.Scan(&pc.ParaClassGUID, &pc.ParentGUID, &pc.StyleGUID, &pc.ClassName, &pc.ModifyDesc); err != nil {
				return nil, fmt.Errorf("扫描B_PARA_CLASS失败: %w", err)
			}
			pkgMap[pc.ParentGUID] = append(pkgMap[pc.ParentGUID], ParaClassDTO{
				ParaClassGUID: pc.ParaClassGUID,
				ClassName:     pc.ClassName,
				ModifyDesc:    pc.ModifyDesc.String,
			})
		}

		var groups []ParaClassGroup
		for _, sc := range sysClasses {
			children := pkgMap[sc.GUID]
			if len(children) == 0 {
				continue
			}
			groups = append(groups, ParaClassGroup{
				SysClassGUID: sc.GUID,
				SysClassName: sc.SYSName,
				SysClassCode: sc.SYSCode,
				Children:     children,
			})
		}
		return groups, nil
	})
	if err != nil {
		return nil, err
	}
	groups, ok := result.([]ParaClassGroup)
	if !ok {
		return nil, fmt.Errorf("QueryParaClasses: unexpected result type")
	}
	return groups, nil
}

// QueryCmdClasses queries command class groups (SysClass -> CmdClass tree) for command judging
func (r *Repository) QueryCmdClasses(styleCode string) ([]CmdClassGroup, error) {
	result, err := r.manager.Execute(styleCode, func(db *sql.DB) (any, error) {
		sysRows, err := db.Query(`SELECT GU_ID, SYS_NAME, SYS_CODE, ISNULL(MODIFY_DESC, '') FROM B_SYS_CLASS ORDER BY SYS_CODE`)
		if err != nil {
			return nil, fmt.Errorf("查询B_SYS_CLASS失败: %w", err)
		}
		defer sysRows.Close()

		var sysClasses []SysClass
		for sysRows.Next() {
			var sc SysClass
			if err := sysRows.Scan(&sc.GUID, &sc.SYSName, &sc.SYSCode, &sc.ModifyDesc); err != nil {
				return nil, fmt.Errorf("扫描B_SYS_CLASS失败: %w", err)
			}
			sysClasses = append(sysClasses, sc)
		}

		cmdRows, err := db.Query(`SELECT CMD_CLASS_GUID, PARENT_GUID, STYLE_GUID, ISNULL(CMD_CLASS_NAME, ''), ISNULL(INHERIT_TYPE, 0), ISNULL(CMD_CLASS__DESC, ''), ISNULL(UPDATE_TIME, ''), ISNULL(UPDATEUSER_GUID, 0), ISNULL(CMD_CLASS_OTHERNAME, '') FROM B_CMD_CLASS ORDER BY CMD_CLASS_NAME`)
		if err != nil {
			return nil, fmt.Errorf("查询B_CMD_CLASS失败: %w", err)
		}
		defer cmdRows.Close()

		cmdMap := make(map[int64][]CmdClassDTO)
		for cmdRows.Next() {
			var cc CmdClass
			if err := cmdRows.Scan(&cc.CmdClassGUID, &cc.ParentGUID, &cc.StyleGUID, &cc.CmdClassName, &cc.InheritType, &cc.CmdClassDesc, &cc.UpdateTime, &cc.UpdateUserGUID, &cc.CmdClassOtherName); err != nil {
				return nil, fmt.Errorf("扫描B_CMD_CLASS失败: %w", err)
			}
			cmdMap[cc.ParentGUID] = append(cmdMap[cc.ParentGUID], CmdClassDTO{
				CmdClassGUID: cc.CmdClassGUID,
				ClassName:    cc.CmdClassName.String,
				OtherName:    cc.CmdClassOtherName.String,
			})
		}

		var groups []CmdClassGroup
		for _, sc := range sysClasses {
			children := cmdMap[sc.GUID]
			if len(children) == 0 {
				continue
			}
			groups = append(groups, CmdClassGroup{
				SysClassGUID: sc.GUID,
				SysClassName: sc.SYSName,
				SysClassCode: sc.SYSCode,
				Children:     children,
			})
		}
		return groups, nil
	})
	if err != nil {
		return nil, err
	}
	groups, ok := result.([]CmdClassGroup)
	if !ok {
		return nil, fmt.Errorf("QueryCmdClasses: unexpected result type")
	}
	return groups, nil
}

// QueryDataVersions 查询指定型号下的批次列表（B_COMMAND.PARENT_GUID → G_BATH.BATH_GUID）
func (r *Repository) QueryDataVersions(styleCode string) ([]DataVersion, error) {
	result, err := r.manager.Execute(styleCode, func(db *sql.DB) (any, error) {
		query := `
			SELECT DISTINCT c.PARENT_GUID
			FROM B_COMMAND c
			WHERE c.PARENT_GUID IS NOT NULL AND c.PARENT_GUID != 0
			ORDER BY c.PARENT_GUID
		`
		rows, err := db.Query(query)
		if err != nil {
			return nil, fmt.Errorf("查询批次列表失败: %w", err)
		}
		defer rows.Close()

		var versions []DataVersion
		for rows.Next() {
			var parentGUID int64
			if err := rows.Scan(&parentGUID); err != nil {
				return nil, fmt.Errorf("扫描批次列表失败: %w", err)
			}
			versions = append(versions, DataVersion{
				ParentGUID: parentGUID,
			})
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("遍历批次列表失败: %w", err)
		}
		return versions, nil
	})
	if err != nil {
		return nil, err
	}
	versions, ok := result.([]DataVersion)
	if !ok {
		return nil, fmt.Errorf("QueryDataVersions: unexpected result type")
	}

	// 从主库获取标签：G_BATH → G_STYLE → G_SATELLITE → 回退
	primaryDB, err := r.manager.GetPrimary()
	if err == nil {
		for i := range versions {
			// 先查 G_BATH
			var bathName string
			err := primaryDB.QueryRow(`SELECT BATH_NAME FROM G_BATH WHERE BATH_GUID = @p1`, versions[i].ParentGUID).Scan(&bathName)
			if err == nil {
				versions[i].Label = bathName
				continue
			}
			// 再查 G_STYLE（有些数据直接挂 STYLE_GUID）
			var styleName string
			err = primaryDB.QueryRow(`SELECT STYLE_NAME FROM G_STYLE WHERE STYLE_GUID = @p1`, versions[i].ParentGUID).Scan(&styleName)
			if err == nil {
				versions[i].Label = styleName
				continue
			}
			// 再查 G_SATELLITE
			var satName string
			err = primaryDB.QueryRow(`SELECT SATELITE_NAME FROM G_SATELITE WHERE SATELITE_GUID = @p1`, versions[i].ParentGUID).Scan(&satName)
			if err == nil {
				versions[i].Label = satName
				continue
			}
			// 回退
			versions[i].Label = fmt.Sprintf("批次-%d", versions[i].ParentGUID)
		}
	} else {
		for i := range versions {
			versions[i].Label = fmt.Sprintf("批次-%d", versions[i].ParentGUID)
		}
	}

	return versions, nil
}

// QueryAlgorithms 从主数据源加载 B_ALGORITHM（18 条，可缓存）
func (r *Repository) QueryAlgorithms() ([]Algorithm, error) {
	db, err := r.manager.GetPrimary()
	if err != nil {
		return nil, fmt.Errorf("获取主数据源失败: %w", err)
	}

	query := `SELECT ALGORITHM_GUID, ALGORITHM_NAME, ALGORITHM_FUN, ALGORITHM_USETYPE, ALGORITHM_DESC
		FROM B_ALGORITHM ORDER BY ALGORITHM_GUID`
	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("查询B_ALGORITHM失败: %w", err)
	}
	defer rows.Close()

	var list []Algorithm
	for rows.Next() {
		var a Algorithm
		if err := rows.Scan(&a.AlgorithmGUID, &a.AlgorithmName, &a.AlgorithmFun,
			&a.AlgorithmUseType, &a.AlgorithmDesc); err != nil {
			return nil, fmt.Errorf("扫描B_ALGORITHM失败: %w", err)
		}
		list = append(list, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历B_ALGORITHM失败: %w", err)
	}
	return list, nil
}

// QueryCommandJudges 查询指令关联判读参数（按 CMD_GUID 分组聚合，DENSE_RANK 分页）
func (r *Repository) QueryCommandJudges(styleCode string, parentGUID int64, cmdClassGUID int64, page, pageSize int, keyword string) ([]CommandJudgeListItem, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	result, err := r.manager.Execute(styleCode, func(db *sql.DB) (any, error) {
		argIdx := 1
		var args []any
		var conditions []string

		if parentGUID > 0 {
			conditions = append(conditions, fmt.Sprintf("c.PARENT_GUID = @p%d", argIdx))
			args = append(args, parentGUID)
			argIdx++
		}
		if keyword != "" {
			conditions = append(conditions, fmt.Sprintf("(c.CMD_CODE LIKE @p%d OR c.CMD_NAME LIKE @p%d)", argIdx, argIdx))
			args = append(args, "%"+keyword+"%")
			argIdx++
		}
		if cmdClassGUID > 0 {
			conditions = append(conditions, fmt.Sprintf("c.CMD_CLASS_GUID = @p%d", argIdx))
			args = append(args, cmdClassGUID)
			argIdx++
		}

		whereClause := ""
		if len(conditions) > 0 {
			whereClause = "WHERE " + conditions[0]
			for i := 1; i < len(conditions); i++ {
				whereClause += " AND " + conditions[i]
			}
		}

		query := fmt.Sprintf(`
			SELECT CMD_GUID, CMD_CODE, CMD_NAME, JUDGE_CODES, JUDGE_COUNT
			FROM (
				SELECT c.CMD_GUID, c.CMD_CODE, c.CMD_NAME,
					ISNULL(STUFF((
						SELECT ',' + j2.JUDGE_CODE
						FROM B_JUDGE j2
						WHERE j2.CMD_GUID = c.CMD_GUID
						ORDER BY j2.JUDGE_CODE
						FOR XML PATH(''), TYPE
					).value('.', 'NVARCHAR(MAX)'), 1, 1, ''), '') AS JUDGE_CODES,
					COUNT(*) AS JUDGE_COUNT,
					DENSE_RANK() OVER (ORDER BY c.CMD_GUID) AS RN
				FROM B_JUDGE j
				INNER JOIN B_COMMAND c ON j.CMD_GUID = c.CMD_GUID
				%s
				GROUP BY c.CMD_GUID, c.CMD_CODE, c.CMD_NAME
			) sub
			WHERE RN BETWEEN @p%d AND @p%d
			ORDER BY RN
		`, whereClause, argIdx, argIdx+1)
		args = append(args, offset+1, offset+pageSize)

		rows, err := db.Query(query, args...)
		if err != nil {
			return nil, fmt.Errorf("查询B_JUDGE失败: %w", err)
		}
		defer rows.Close()

		var list []CommandJudgeListItem
		for rows.Next() {
			var item CommandJudgeListItem
			if err := rows.Scan(&item.CmdGUID, &item.CmdCode, &item.CmdName, &item.JudgeCodes, &item.JudgeCount); err != nil {
				return nil, fmt.Errorf("扫描B_JUDGE失败: %w", err)
			}
			list = append(list, item)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("遍历B_JUDGE失败: %w", err)
		}
		return list, nil
	})
	if err != nil {
		return nil, err
	}
	list, ok := result.([]CommandJudgeListItem)
	if !ok {
		return nil, fmt.Errorf("QueryCommandJudges: unexpected result type")
	}
	return list, nil
}

// CountCommandJudges 统计指令关联判读参数分组数（按 CMD_GUID 去重）
func (r *Repository) CountCommandJudges(styleCode string, parentGUID int64, cmdClassGUID int64, keyword string) (int64, error) {
	result, err := r.manager.Execute(styleCode, func(db *sql.DB) (any, error) {
		argIdx := 1
		var args []any
		var conditions []string

		if parentGUID > 0 {
			conditions = append(conditions, fmt.Sprintf("c.PARENT_GUID = @p%d", argIdx))
			args = append(args, parentGUID)
			argIdx++
		}
		if keyword != "" {
			conditions = append(conditions, fmt.Sprintf("(c.CMD_CODE LIKE @p%d OR c.CMD_NAME LIKE @p%d)", argIdx, argIdx))
			args = append(args, "%"+keyword+"%")
			argIdx++
		}
		if cmdClassGUID > 0 {
			conditions = append(conditions, fmt.Sprintf("c.CMD_CLASS_GUID = @p%d", argIdx))
			args = append(args, cmdClassGUID)
			argIdx++
		}

		whereClause := ""
		if len(conditions) > 0 {
			whereClause = "WHERE " + conditions[0]
			for i := 1; i < len(conditions); i++ {
				whereClause += " AND " + conditions[i]
			}
		}

		query := fmt.Sprintf(`
			SELECT COUNT(DISTINCT c.CMD_GUID)
			FROM B_JUDGE j
			INNER JOIN B_COMMAND c ON j.CMD_GUID = c.CMD_GUID
			%s
		`, whereClause)

		var count int64
		if err := db.QueryRow(query, args...).Scan(&count); err != nil {
			return nil, fmt.Errorf("统计B_JUDGE失败: %w", err)
		}
		return count, nil
	})
	if err != nil {
		return 0, err
	}
	count, ok := result.(int64)
	if !ok {
		return 0, fmt.Errorf("CountCommandJudges: unexpected result type")
	}
	return count, nil
}

// QueryJudgesByCmdGUID 查询指定 CMD_GUID 下的所有判据记录，同时返回指令编码和名称
func (r *Repository) QueryJudgesByCmdGUID(styleCode string, cmdGUID int64) ([]JudgeDetailItem, string, string, error) {
	result, err := r.manager.Execute(styleCode, func(db *sql.DB) (any, error) {
		query := `
			SELECT j.JUDGE_GUID, j.JUDGE_CODE,
			       ISNULL(NULLIF(j.EXP_TEXT, ''), ''), ISNULL(NULLIF(j.TIME_OUT, ''), ''),
			       ISNULL(j.PRENEXFLAG, 0), ISNULL(j.IS_EFT_SEQ, 0),
			       ISNULL(NULLIF(c.CMD_CODE, ''), ''), ISNULL(NULLIF(c.CMD_NAME, ''), '')
			FROM B_JUDGE j
			INNER JOIN B_COMMAND c ON j.CMD_GUID = c.CMD_GUID
			WHERE j.CMD_GUID = @p1
			ORDER BY j.JUDGE_CODE
		`
		rows, err := db.Query(query, cmdGUID)
		if err != nil {
			return nil, fmt.Errorf("查询B_JUDGE失败: %w", err)
		}
		defer rows.Close()

		var cmdCode, cmdName string
		var list []JudgeDetailItem
		for rows.Next() {
			var item JudgeDetailItem
			var code, name string
			if err := rows.Scan(&item.JudgeGUID, &item.JudgeCode,
				&item.ExpText, &item.TimeOut, &item.PrenexFlag, &item.IsEftSeq,
				&code, &name); err != nil {
				return nil, fmt.Errorf("扫描B_JUDGE失败: %w", err)
			}
			if cmdCode == "" {
				cmdCode = code
				cmdName = name
			}
			list = append(list, item)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("遍历B_JUDGE失败: %w", err)
		}
		return &cmdJudgeResult{Judges: list, CmdCode: cmdCode, CmdName: cmdName}, nil
	})
	if err != nil {
		return nil, "", "", err
	}
	res, ok := result.(*cmdJudgeResult)
	if !ok {
		return nil, "", "", fmt.Errorf("QueryJudgesByCmdGUID: unexpected result type")
	}
	return res.Judges, res.CmdCode, res.CmdName, nil
}

// cmdJudgeResult 内部使用的结果结构
type cmdJudgeResult struct {
	Judges  []JudgeDetailItem
	CmdCode string
	CmdName string
}

// QueryJudgeItemsByJudgeGUID 查询指定判读的所有判读项
func (r *Repository) QueryJudgeItemsByJudgeGUID(styleCode string, judgeGUID int64) ([]JudgeItem, error) {
	result, err := r.manager.Execute(styleCode, func(db *sql.DB) (any, error) {
		query := `
			SELECT GUID, JUDGE_GUID, ALGORITHM_GUID, ISNULL(NULLIF(ITEM_DESC, ''), ''),
			       VALUE01, VALUE02, VALUE03, VALUE04, VALUE05,
			       VALUE06, VALUE07, VALUE08, VALUE09, VALUE10,
			       VALUE11, VALUE12, VALUE13, VALUE14, VALUE15,
			       VALUE16, VALUE17, VALUE18, VALUE19, VALUE20,
			       ISNULL(ORDER_BY, 0),
			       ISNULL(INHERIT_TYPE, 0)
			FROM B_JUDGE_ITEM
			WHERE JUDGE_GUID = @p1
			ORDER BY ORDER_BY
		`
		rows, err := db.Query(query, judgeGUID)
		if err != nil {
			return nil, fmt.Errorf("查询B_JUDGE_ITEM失败: %w", err)
		}
		defer rows.Close()

		var list []JudgeItem
		for rows.Next() {
			var item JudgeItem
			var orderBy, inheritType int64
			err := rows.Scan(
				&item.GUID, &item.JudgeGUID, &item.AlgorithmGUID, &item.ItemDesc,
				&item.Values[0], &item.Values[1], &item.Values[2], &item.Values[3], &item.Values[4],
				&item.Values[5], &item.Values[6], &item.Values[7], &item.Values[8], &item.Values[9],
				&item.Values[10], &item.Values[11], &item.Values[12], &item.Values[13], &item.Values[14],
				&item.Values[15], &item.Values[16], &item.Values[17], &item.Values[18], &item.Values[19],
				&orderBy, &inheritType,
			)
			if err != nil {
				return nil, fmt.Errorf("扫描B_JUDGE_ITEM失败: %w", err)
			}
			item.OrderBy = sql.NullInt64{Int64: orderBy, Valid: true}
			item.InheritType = sql.NullInt64{Int64: inheritType, Valid: true}
			list = append(list, item)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("遍历B_JUDGE_ITEM失败: %w", err)
		}
		return list, nil
	})
	if err != nil {
		return nil, err
	}
	items, ok := result.([]JudgeItem)
	if !ok {
		return nil, fmt.Errorf("QueryJudgeItemsByJudgeGUID: unexpected result type")
	}
	return items, nil
}

// QueryMonitorJudges 查询常监视判读规则（UNION ALL B_USU_JUDGE + B_NOCMD_JUDGE，分页）
func (r *Repository) QueryMonitorJudges(styleCode string, parentGUID int64, paraClassGUID int64, page, pageSize int, keyword, monType string) ([]MonitorJudgeListItem, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	result, err := r.manager.Execute(styleCode, func(db *sql.DB) (any, error) {
		var args []any
		argIdx := 1

		// 构建各过滤条件片段
		var parentFilter string
		if parentGUID > 0 {
			parentFilter = fmt.Sprintf("u.PARENT_GUID = @p%d", argIdx)
			args = append(args, parentGUID)
			argIdx++
		}

		var keywordFilter string
		if keyword != "" {
			keywordFilter = fmt.Sprintf("(u.JUG_CODE LIKE @p%d OR u.JUG_DESC LIKE @p%d)", argIdx, argIdx)
			args = append(args, "%"+keyword+"%")
			argIdx++
		}

		// CROSS APPLY + JOIN 子句（参数包过滤，替代慢速的 20 个子查询）
		var crossApplyClause string
		if paraClassGUID > 0 {
			crossApplyClause = fmt.Sprintf(`
			CROSS APPLY (VALUES (u.VALUE01),(u.VALUE02),(u.VALUE03),(u.VALUE04),(u.VALUE05),
			                     (u.VALUE06),(u.VALUE07),(u.VALUE08),(u.VALUE09),(u.VALUE10),
			                     (u.VALUE11),(u.VALUE12),(u.VALUE13),(u.VALUE14),(u.VALUE15),
			                     (u.VALUE16),(u.VALUE17),(u.VALUE18),(u.VALUE19),(u.VALUE20)) AS v(val)
			INNER JOIN B_PARAM p ON v.val = p.PARA_CODE AND p.PARA_CLASS_GUID = @p%d`, argIdx)
			args = append(args, paraClassGUID)
			argIdx++
		}

		// 辅助函数：组装 WHERE 子句
		buildWhere := func(conditions ...string) string {
			var parts []string
			for _, c := range conditions {
				if c != "" {
					parts = append(parts, c)
				}
			}
			if len(parts) == 0 {
				return ""
			}
			return "WHERE " + parts[0] + func() string {
				if len(parts) > 1 {
					result := ""
					for _, p := range parts[1:] {
						result += " AND " + p
					}
					return result
				}
				return ""
			}()
		}

		// 参数包过滤时用 SELECT DISTINCT（CROSS APPLY 可能产生重复行）
		usuSelect := "SELECT u.GU_ID, u.JUG_CODE, ISNULL(NULLIF(u.JUG_DESC, ''), '') AS JUG_DESC, u.ALG_GUID, '' AS TIME_OUT, u.B_JUDGE_CLASS_GUID, 'usu' AS judge_type"
		nocmdSelect := "SELECT u.GU_ID, u.JUG_CODE, ISNULL(NULLIF(u.JUG_DESC, ''), '') AS JUG_DESC, u.ALG_GUID, ISNULL(NULLIF(u.TIME_OUT, ''), '') AS TIME_OUT, u.B_JUDGE_CLASS_GUID, 'nocmd' AS judge_type"
		if paraClassGUID > 0 {
			usuSelect = "SELECT DISTINCT u.GU_ID, u.JUG_CODE, ISNULL(NULLIF(u.JUG_DESC, ''), '') AS JUG_DESC, u.ALG_GUID, '' AS TIME_OUT, u.B_JUDGE_CLASS_GUID, 'usu' AS judge_type"
			nocmdSelect = "SELECT DISTINCT u.GU_ID, u.JUG_CODE, ISNULL(NULLIF(u.JUG_DESC, ''), '') AS JUG_DESC, u.ALG_GUID, ISNULL(NULLIF(u.TIME_OUT, ''), '') AS TIME_OUT, u.B_JUDGE_CLASS_GUID, 'nocmd' AS judge_type"
		}

		// 为 USU 和 NoCmd 分别构建 WHERE（typeFilter 需要特殊处理）
		var usuConditions, nocmdConditions []string
		if monType == "usu" {
			usuConditions = append(usuConditions, parentFilter, keywordFilter)
			nocmdConditions = append(nocmdConditions, "1=0")
		} else if monType == "nocmd" {
			usuConditions = append(usuConditions, "1=0")
			nocmdConditions = append(nocmdConditions, parentFilter, keywordFilter)
		} else {
			usuConditions = append(usuConditions, parentFilter, keywordFilter)
			nocmdConditions = append(nocmdConditions, parentFilter, keywordFilter)
		}

		usuWhere := buildWhere(usuConditions...)
		nocmdWhere := buildWhere(nocmdConditions...)

		// 外层 Combined 的 WHERE（keyword 过滤）
		outerWhere := ""
		if keyword != "" {
			outerWhere = fmt.Sprintf("WHERE t.JUG_CODE LIKE @p%d OR t.JUG_DESC LIKE @p%d", argIdx-1, argIdx-1)
		}

		query := fmt.Sprintf(`
			WITH Combined AS (
				%s
				FROM B_USU_JUDGE u %s %s
				UNION ALL
				%s
				FROM B_NOCMD_JUDGE u %s %s
			)
			SELECT t.GU_ID, t.JUG_CODE, t.JUG_DESC, t.ALG_GUID, t.TIME_OUT,
			       t.B_JUDGE_CLASS_GUID, t.judge_type
			FROM Combined t
			%s
			ORDER BY t.judge_type, t.JUG_CODE
			OFFSET %d ROWS FETCH NEXT %d ROWS ONLY
		`, usuSelect, crossApplyClause, usuWhere,
			nocmdSelect, crossApplyClause, nocmdWhere,
			outerWhere, offset, pageSize)

		rows, err := db.Query(query, args...)
		if err != nil {
			return nil, fmt.Errorf("查询常监视判读失败: %w", err)
		}
		defer rows.Close()

		var list []MonitorJudgeListItem
		for rows.Next() {
			var item MonitorJudgeListItem
			var classGUID sql.NullInt64
			err := rows.Scan(&item.GUID, &item.JugCode, &item.JugDesc,
				&item.AlgGUID, &item.TimeOut, &classGUID, &item.Type)
			if err != nil {
				return nil, fmt.Errorf("扫描常监视判读失败: %w", err)
			}
			if classGUID.Valid {
				item.JudgeClassGUID = classGUID.Int64
			}
			list = append(list, item)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("遍历常监视判读失败: %w", err)
		}
		return list, nil
	})
	if err != nil {
		return nil, err
	}
	list, ok := result.([]MonitorJudgeListItem)
	if !ok {
		return nil, fmt.Errorf("QueryMonitorJudges: unexpected result type")
	}
	return list, nil
}

// CountMonitorJudges 统计常监视判读规则总数
func (r *Repository) CountMonitorJudges(styleCode string, parentGUID int64, paraClassGUID int64, keyword, monType string) (int64, error) {
	result, err := r.manager.Execute(styleCode, func(db *sql.DB) (any, error) {
		// CROSS APPLY + JOIN 子句（参数包过滤）
		var crossApplyClause string
		var crossApplyArg any
		if paraClassGUID > 0 {
			crossApplyClause = `
				CROSS APPLY (VALUES (u.VALUE01),(u.VALUE02),(u.VALUE03),(u.VALUE04),(u.VALUE05),
				                     (u.VALUE06),(u.VALUE07),(u.VALUE08),(u.VALUE09),(u.VALUE10),
				                     (u.VALUE11),(u.VALUE12),(u.VALUE13),(u.VALUE14),(u.VALUE15),
				                     (u.VALUE16),(u.VALUE17),(u.VALUE18),(u.VALUE19),(u.VALUE20)) AS v(val)
				INNER JOIN B_PARAM p ON v.val = p.PARA_CODE AND p.PARA_CLASS_GUID = @p1`
			crossApplyArg = paraClassGUID
		}

		var usuCount, nocmdCount int64

		// 统计 B_USU_JUDGE
		if monType == "" || monType == "usu" {
			var args []any
			var conditions []string
			argIdx := 1
			if paraClassGUID > 0 {
				args = append(args, crossApplyArg)
				argIdx++
			}
			if parentGUID > 0 {
				conditions = append(conditions, fmt.Sprintf("u.PARENT_GUID = @p%d", argIdx))
				args = append(args, parentGUID)
				argIdx++
			}
			if keyword != "" {
				conditions = append(conditions, fmt.Sprintf("(u.JUG_CODE LIKE @p%d OR u.JUG_DESC LIKE @p%d)", argIdx, argIdx))
				args = append(args, "%"+keyword+"%")
				argIdx++
			}
			whereClause := ""
			if len(conditions) > 0 {
				whereClause = "WHERE " + conditions[0]
				for i := 1; i < len(conditions); i++ {
					whereClause += " AND " + conditions[i]
				}
			}

			var query string
			if paraClassGUID > 0 {
				query = fmt.Sprintf(`SELECT COUNT(DISTINCT GU_ID) FROM B_USU_JUDGE u %s %s`, crossApplyClause, whereClause)
			} else {
				query = fmt.Sprintf(`SELECT COUNT(*) FROM B_USU_JUDGE u %s`, whereClause)
			}
			if err := db.QueryRow(query, args...).Scan(&usuCount); err != nil {
				return nil, fmt.Errorf("统计B_USU_JUDGE失败: %w", err)
			}
		}

		// 统计 B_NOCMD_JUDGE
		if monType == "" || monType == "nocmd" {
			var args []any
			var conditions []string
			argIdx := 1
			if paraClassGUID > 0 {
				args = append(args, crossApplyArg)
				argIdx++
			}
			if parentGUID > 0 {
				conditions = append(conditions, fmt.Sprintf("u.PARENT_GUID = @p%d", argIdx))
				args = append(args, parentGUID)
				argIdx++
			}
			if keyword != "" {
				conditions = append(conditions, fmt.Sprintf("(u.JUG_CODE LIKE @p%d OR u.JUG_DESC LIKE @p%d)", argIdx, argIdx))
				args = append(args, "%"+keyword+"%")
				argIdx++
			}
			whereClause := ""
			if len(conditions) > 0 {
				whereClause = "WHERE " + conditions[0]
				for i := 1; i < len(conditions); i++ {
					whereClause += " AND " + conditions[i]
				}
			}

			var query string
			if paraClassGUID > 0 {
				query = fmt.Sprintf(`SELECT COUNT(DISTINCT GU_ID) FROM B_NOCMD_JUDGE u %s %s`, crossApplyClause, whereClause)
			} else {
				query = fmt.Sprintf(`SELECT COUNT(*) FROM B_NOCMD_JUDGE u %s`, whereClause)
			}
			if err := db.QueryRow(query, args...).Scan(&nocmdCount); err != nil {
				return nil, fmt.Errorf("统计B_NOCMD_JUDGE失败: %w", err)
			}
		}

		return usuCount + nocmdCount, nil
	})
	if err != nil {
		return 0, err
	}
	count, ok := result.(int64)
	if !ok {
		return 0, fmt.Errorf("CountMonitorJudges: unexpected result type")
	}
	return count, nil
}

// QueryJudgeClasses 查询判读分类列表（子数据源）
func (r *Repository) QueryJudgeClasses(styleCode string) ([]JudgeClass, error) {
	result, err := r.manager.Execute(styleCode, func(db *sql.DB) (any, error) {
		query := `SELECT B_JUDGE_CLASS_GUID, JUDGE_CLASS_NAME, JUDGE_CLASS_TYPE
			FROM B_JUDGE_CLASS ORDER BY B_JUDGE_CLASS_GUID`
		rows, err := db.Query(query)
		if err != nil {
			return nil, fmt.Errorf("查询B_JUDGE_CLASS失败: %w", err)
		}
		defer rows.Close()

		var list []JudgeClass
		for rows.Next() {
			var jc JudgeClass
			if err := rows.Scan(&jc.GUID, &jc.ClassName, &jc.ClassType); err != nil {
				return nil, fmt.Errorf("扫描B_JUDGE_CLASS失败: %w", err)
			}
			list = append(list, jc)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("遍历B_JUDGE_CLASS失败: %w", err)
		}
		return list, nil
	})
	if err != nil {
		return nil, err
	}
	list, ok := result.([]JudgeClass)
	if !ok {
		return nil, fmt.Errorf("QueryJudgeClasses: unexpected result type")
	}
	return list, nil
}

// QueryVersionChildren 查询版本树子节点（G_STYLE → G_BATH / G_SATELLITE）
// parentType: "style" 查 G_BATH + G_SATELLITE, "bath" 查 G_SATELLITE
func (r *Repository) QueryVersionChildren(parentGUID int64, parentType string) ([]VersionTreeNode, error) {
	db, err := r.manager.GetPrimary()
	if err != nil {
		return nil, fmt.Errorf("获取主数据源失败: %w", err)
	}

	var nodes []VersionTreeNode

	switch parentType {
	case "style":
		// 查 G_BATH（STYLE_GUID = parentGUID）
		bathRows, err := db.Query(`SELECT BATH_GUID, BATH_NAME FROM G_BATH WHERE STYLE_GUID = @p1 ORDER BY BATH_NAME`, parentGUID)
		if err != nil {
			return nil, fmt.Errorf("查询G_BATH失败: %w", err)
		}
		defer bathRows.Close()
		for bathRows.Next() {
			var guid int64
			var name string
			if err := bathRows.Scan(&guid, &name); err != nil {
				return nil, fmt.Errorf("扫描G_BATH失败: %w", err)
			}
			nodes = append(nodes, VersionTreeNode{
				Label:    name,
				Value:    fmt.Sprintf("%d", guid),
				NodeType: "bath",
				IsLeaf:   false,
			})
		}
		if err := bathRows.Err(); err != nil {
			return nil, fmt.Errorf("遍历G_BATH失败: %w", err)
		}

		// 查 G_SATELLITE（PARENT_GUID = parentGUID，直接挂在 G_STYLE 下）
		satRows, err := db.Query(`SELECT SATELITE_GUID, SATELITE_NAME FROM G_SATELITE WHERE PARENT_GUID = @p1 ORDER BY SATELITE_NAME`, parentGUID)
		if err != nil {
			return nil, fmt.Errorf("查询G_SATELLITE失败: %w", err)
		}
		defer satRows.Close()
		for satRows.Next() {
			var guid int64
			var name sql.NullString
			if err := satRows.Scan(&guid, &name); err != nil {
				return nil, fmt.Errorf("扫描G_SATELLITE失败: %w", err)
			}
			label := name.String
			if label == "" {
				label = fmt.Sprintf("卫星-%d", guid)
			}
			nodes = append(nodes, VersionTreeNode{
				Label:    label,
				Value:    fmt.Sprintf("%d", guid),
				NodeType: "satellite",
				IsLeaf:   true,
			})
		}
		if err := satRows.Err(); err != nil {
			return nil, fmt.Errorf("遍历G_SATELLITE失败: %w", err)
		}

	case "bath":
		// 查 G_SATELLITE（PARENT_GUID = parentGUID，挂在 G_BATH 下）
		satRows, err := db.Query(`SELECT SATELITE_GUID, SATELITE_NAME FROM G_SATELITE WHERE PARENT_GUID = @p1 ORDER BY SATELITE_NAME`, parentGUID)
		if err != nil {
			return nil, fmt.Errorf("查询G_SATELLITE失败: %w", err)
		}
		defer satRows.Close()
		for satRows.Next() {
			var guid int64
			var name sql.NullString
			if err := satRows.Scan(&guid, &name); err != nil {
				return nil, fmt.Errorf("扫描G_SATELLITE失败: %w", err)
			}
			label := name.String
			if label == "" {
				label = fmt.Sprintf("卫星-%d", guid)
			}
			nodes = append(nodes, VersionTreeNode{
				Label:    label,
				Value:    fmt.Sprintf("%d", guid),
				NodeType: "satellite",
				IsLeaf:   true,
			})
		}
		if err := satRows.Err(); err != nil {
			return nil, fmt.Errorf("遍历G_SATELLITE失败: %w", err)
		}
	}

	return nodes, nil
}

// paramRuleRow 参数判读规则查询行（repository 内部使用，Service 层转换为 ParamRuleItem）
type paramRuleRow struct {
	ItemGUID      int64
	AlgorithmGUID int64
	ItemDesc      string
	Values        [20]sql.NullString // VALUE01~VALUE20，其中 Values[0] = 参数代号
	OrderBy       int64
	JudgeGUID     int64
	JudgeCode     string
	TimeOut       string
	IsEftSeq      int64
	PrenexFlag    int64
	CmdCode       string
	CmdName       string
	ParaName      string
	ParaUnit      string
	ParaClassGUID int64
}

// paramRuleFromClause 参数判读规则查询的 FROM 子句
// OUTER APPLY TOP 1 关联 B_PARAM，保证不产生重复行；
// 关联键：VALUE01 = PARA_CODE 且 PARENT_GUID 与判读数据同级（避免型号级/卫星级交叉）
const paramRuleFromClause = `
	FROM B_JUDGE_ITEM ji
	INNER JOIN B_JUDGE j ON ji.JUDGE_GUID = j.JUDGE_GUID
	INNER JOIN B_COMMAND c ON j.CMD_GUID = c.CMD_GUID
	OUTER APPLY (
		SELECT TOP 1 PARA_NAME, PARA_UNIT, PARA_CLASS_GUID
		FROM B_PARAM
		WHERE PARA_CODE = ji.VALUE01 AND PARENT_GUID = j.PARENT_GUID
	) p`

// buildParamRuleWhere 构建参数判读规则查询的 WHERE 子句与参数
// paraClassGUID>0 时追加参数包过滤（EXISTS B_PARAM，与常监视判读 QueryMonitorJudges 相同 join 路径）
func buildParamRuleWhere(parentGUID int64, keyword string, paraClassGUID int64) (string, []any) {
	argIdx := 1
	var args []any
	var conditions []string

	if parentGUID > 0 {
		conditions = append(conditions, fmt.Sprintf("j.PARENT_GUID = @p%d", argIdx))
		args = append(args, parentGUID)
		argIdx++
	}
	if keyword != "" {
		conditions = append(conditions, fmt.Sprintf(
			"(ji.VALUE01 LIKE @p%d OR p.PARA_NAME LIKE @p%d OR c.CMD_CODE LIKE @p%d OR c.CMD_NAME LIKE @p%d OR j.JUDGE_CODE LIKE @p%d)",
			argIdx, argIdx, argIdx, argIdx, argIdx))
		args = append(args, "%"+keyword+"%")
		argIdx++
	}
	if paraClassGUID > 0 {
		conditions = append(conditions, fmt.Sprintf(
			"EXISTS (SELECT 1 FROM B_PARAM px WHERE px.PARA_CODE = ji.VALUE01 AND px.PARENT_GUID = j.PARENT_GUID AND px.PARA_CLASS_GUID = @p%d)",
			argIdx))
		args = append(args, paraClassGUID)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + conditions[0]
		for i := 1; i < len(conditions); i++ {
			whereClause += " AND " + conditions[i]
		}
	}
	return whereClause, args
}

// scanParamRuleRow 扫描参数判读规则行（34 列）
func scanParamRuleRow(rows *sql.Rows) (paramRuleRow, error) {
	var row paramRuleRow
	err := rows.Scan(
		&row.ItemGUID, &row.AlgorithmGUID, &row.ItemDesc,
		&row.Values[0], &row.Values[1], &row.Values[2], &row.Values[3], &row.Values[4],
		&row.Values[5], &row.Values[6], &row.Values[7], &row.Values[8], &row.Values[9],
		&row.Values[10], &row.Values[11], &row.Values[12], &row.Values[13], &row.Values[14],
		&row.Values[15], &row.Values[16], &row.Values[17], &row.Values[18], &row.Values[19],
		&row.OrderBy,
		&row.JudgeGUID, &row.JudgeCode, &row.TimeOut, &row.IsEftSeq, &row.PrenexFlag,
		&row.CmdCode, &row.CmdName,
		&row.ParaName, &row.ParaUnit,
		&row.ParaClassGUID,
	)
	return row, err
}

// QueryParamRules 查询参数视角判读规则列表（B_JUDGE_ITEM ⋈ B_JUDGE ⋈ B_COMMAND ⋈ B_PARAM，分页）
// paraClassGUID>0 时仅返回该参数包内参数的规则；0=不过滤
func (r *Repository) QueryParamRules(styleCode string, parentGUID int64, page, pageSize int, keyword string, paraClassGUID int64) ([]paramRuleRow, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	offset := (page - 1) * pageSize

	result, err := r.manager.Execute(styleCode, func(db *sql.DB) (any, error) {
		whereClause, args := buildParamRuleWhere(parentGUID, keyword, paraClassGUID)

		query := fmt.Sprintf(`
			SELECT ji.GUID, ji.ALGORITHM_GUID, ISNULL(NULLIF(ji.ITEM_DESC, ''), ''),
			       ji.VALUE01, ji.VALUE02, ji.VALUE03, ji.VALUE04, ji.VALUE05,
			       ji.VALUE06, ji.VALUE07, ji.VALUE08, ji.VALUE09, ji.VALUE10,
			       ji.VALUE11, ji.VALUE12, ji.VALUE13, ji.VALUE14, ji.VALUE15,
			       ji.VALUE16, ji.VALUE17, ji.VALUE18, ji.VALUE19, ji.VALUE20,
			       ISNULL(ji.ORDER_BY, 0),
			       j.JUDGE_GUID, ISNULL(NULLIF(j.JUDGE_CODE, ''), ''),
			       ISNULL(NULLIF(j.TIME_OUT, ''), ''), ISNULL(j.IS_EFT_SEQ, 0), ISNULL(j.PRENEXFLAG, 0),
			       ISNULL(NULLIF(c.CMD_CODE, ''), ''), ISNULL(NULLIF(c.CMD_NAME, ''), ''),
			       ISNULL(p.PARA_NAME, ''), ISNULL(p.PARA_UNIT, ''),
			       ISNULL(p.PARA_CLASS_GUID, 0)
			%s
			%s
			ORDER BY ji.VALUE01, c.CMD_CODE, j.JUDGE_CODE
			OFFSET %d ROWS FETCH NEXT %d ROWS ONLY
		`, paramRuleFromClause, whereClause, offset, pageSize)

		rows, err := db.Query(query, args...)
		if err != nil {
			return nil, fmt.Errorf("查询参数判读规则失败: %w", err)
		}
		defer rows.Close()

		var list []paramRuleRow
		for rows.Next() {
			row, err := scanParamRuleRow(rows)
			if err != nil {
				return nil, fmt.Errorf("扫描参数判读规则失败: %w", err)
			}
			list = append(list, row)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("遍历参数判读规则失败: %w", err)
		}
		return list, nil
	})
	if err != nil {
		return nil, err
	}
	list, ok := result.([]paramRuleRow)
	if !ok {
		return nil, fmt.Errorf("QueryParamRules: unexpected result type")
	}
	return list, nil
}

// CountParamRules 统计参数判读规则总数（与 QueryParamRules 同条件）
func (r *Repository) CountParamRules(styleCode string, parentGUID int64, keyword string, paraClassGUID int64) (int64, error) {
	result, err := r.manager.Execute(styleCode, func(db *sql.DB) (any, error) {
		whereClause, args := buildParamRuleWhere(parentGUID, keyword, paraClassGUID)

		query := fmt.Sprintf(`SELECT COUNT(*) %s %s`, paramRuleFromClause, whereClause)

		var count int64
		if err := db.QueryRow(query, args...).Scan(&count); err != nil {
			return nil, fmt.Errorf("统计参数判读规则失败: %w", err)
		}
		return count, nil
	})
	if err != nil {
		return 0, err
	}
	count, ok := result.(int64)
	if !ok {
		return 0, fmt.Errorf("CountParamRules: unexpected result type")
	}
	return count, nil
}

// QueryParamRuleIDs 按条件查询匹配的判读项 GUID 全集（不分页）。
// 供 dailyreport 配置"一键批量添加"使用：条件与 QueryParamRules 完全一致（keyword/paraClassGUID 可组合）。
func (r *Repository) QueryParamRuleIDs(styleCode string, parentGUID int64, keyword string, paraClassGUID int64) ([]int64, error) {
	result, err := r.manager.Execute(styleCode, func(db *sql.DB) (any, error) {
		whereClause, args := buildParamRuleWhere(parentGUID, keyword, paraClassGUID)

		query := fmt.Sprintf(`SELECT ji.GUID %s %s`, paramRuleFromClause, whereClause)

		rows, err := db.Query(query, args...)
		if err != nil {
			return nil, fmt.Errorf("查询参数判读规则GUID失败: %w", err)
		}
		defer rows.Close()

		var ids []int64
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				return nil, fmt.Errorf("扫描参数判读规则GUID失败: %w", err)
			}
			ids = append(ids, id)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("遍历参数判读规则GUID失败: %w", err)
		}
		return ids, nil
	})
	if err != nil {
		return nil, err
	}
	ids, ok := result.([]int64)
	if !ok {
		return nil, fmt.Errorf("QueryParamRuleIDs: unexpected result type")
	}
	return ids, nil
}

// QueryParamRulesByItemGUIDs 按判读项 GUID 列表查询参数判读规则（只读、不分页）。
// 纯新增方法，供 dailyreport 配置详情回显已添加规则的完整信息；
// SELECT/FROM/WHERE 构造与 QueryParamRules 完全一致，仅追加 ji.GUID IN 过滤。
func (r *Repository) QueryParamRulesByItemGUIDs(styleCode string, parentGUID int64, guids []int64) ([]paramRuleRow, error) {
	if len(guids) == 0 {
		return nil, nil
	}

	result, err := r.manager.Execute(styleCode, func(db *sql.DB) (any, error) {
		whereClause, args := buildParamRuleWhere(parentGUID, "", 0)

		list := make([]paramRuleRow, 0, len(guids))
		// IN 子句按 1000 个分批，避免单条 SQL 过长
		const chunk = 1000
		for start := 0; start < len(guids); start += chunk {
			end := start + chunk
			if end > len(guids) {
				end = len(guids)
			}
			ids := make([]string, 0, end-start)
			for _, g := range guids[start:end] {
				ids = append(ids, strconv.FormatInt(g, 10))
			}

			combined := whereClause
			if combined == "" {
				combined = "WHERE ji.GUID IN (" + strings.Join(ids, ",") + ")"
			} else {
				combined += " AND ji.GUID IN (" + strings.Join(ids, ",") + ")"
			}

			query := fmt.Sprintf(`
				SELECT ji.GUID, ji.ALGORITHM_GUID, ISNULL(NULLIF(ji.ITEM_DESC, ''), ''),
				       ji.VALUE01, ji.VALUE02, ji.VALUE03, ji.VALUE04, ji.VALUE05,
				       ji.VALUE06, ji.VALUE07, ji.VALUE08, ji.VALUE09, ji.VALUE10,
				       ji.VALUE11, ji.VALUE12, ji.VALUE13, ji.VALUE14, ji.VALUE15,
				       ji.VALUE16, ji.VALUE17, ji.VALUE18, ji.VALUE19, ji.VALUE20,
				       ISNULL(ji.ORDER_BY, 0),
				       j.JUDGE_GUID, ISNULL(NULLIF(j.JUDGE_CODE, ''), ''),
				       ISNULL(NULLIF(j.TIME_OUT, ''), ''), ISNULL(j.IS_EFT_SEQ, 0), ISNULL(j.PRENEXFLAG, 0),
				       ISNULL(NULLIF(c.CMD_CODE, ''), ''), ISNULL(NULLIF(c.CMD_NAME, ''), ''),
				       ISNULL(p.PARA_NAME, ''), ISNULL(p.PARA_UNIT, ''),
				       ISNULL(p.PARA_CLASS_GUID, 0)
				%s
				%s
				ORDER BY ji.VALUE01, c.CMD_CODE, j.JUDGE_CODE
			`, paramRuleFromClause, combined)

			rows, err := db.Query(query, args...)
			if err != nil {
				return nil, fmt.Errorf("按GUID查询参数判读规则失败: %w", err)
			}
			for rows.Next() {
				row, err := scanParamRuleRow(rows)
				if err != nil {
					rows.Close()
					return nil, fmt.Errorf("扫描参数判读规则失败: %w", err)
				}
				list = append(list, row)
			}
			if err := rows.Err(); err != nil {
				rows.Close()
				return nil, fmt.Errorf("遍历参数判读规则失败: %w", err)
			}
			rows.Close()
		}
		return list, nil
	})
	if err != nil {
		return nil, err
	}
	list, ok := result.([]paramRuleRow)
	if !ok {
		return nil, fmt.Errorf("QueryParamRulesByItemGUIDs: unexpected result type")
	}
	return list, nil
}

type paramCatalogRow struct {
	ParaCode      string
	ParaName      string
	ParaUnit      string
	ParaClassGUID int64
}

func buildParamCatalogWhere(parentGUID, paraClassGUID int64, keyword string, versionOnly bool, softwareCategory string) (string, []any) {
	where := "WHERE PARENT_GUID = @p1"
	args := []any{sql.Named("p1", parentGUID)}
	argIdx := 2
	if paraClassGUID > 0 {
		where += fmt.Sprintf(" AND PARA_CLASS_GUID = @p%d", argIdx)
		args = append(args, sql.Named(fmt.Sprintf("p%d", argIdx), paraClassGUID))
		argIdx++
	}
	if versionOnly {
		// 仅版本号类参数：名称含「版本」（覆盖「软件版本号」「引导软件版本号」「FPGA软件版本号」等）
		where += fmt.Sprintf(" AND PARA_NAME LIKE @p%d", argIdx)
		args = append(args, sql.Named(fmt.Sprintf("p%d", argIdx), "%版本%"))
		argIdx++
		switch strings.TrimSpace(softwareCategory) {
		case "FPGA":
			where += fmt.Sprintf(" AND PARA_NAME LIKE @p%d", argIdx)
			args = append(args, sql.Named(fmt.Sprintf("p%d", argIdx), "%FPGA%"))
			argIdx++
		case "CPU软件":
			where += fmt.Sprintf(" AND PARA_NAME NOT LIKE @p%d", argIdx)
			args = append(args, sql.Named(fmt.Sprintf("p%d", argIdx), "%FPGA%"))
			argIdx++
		}
	}
	if kw := strings.TrimSpace(keyword); kw != "" {
		like := "%" + kw + "%"
		where += fmt.Sprintf(" AND (PARA_CODE LIKE @p%d OR PARA_NAME LIKE @p%d)", argIdx, argIdx+1)
		args = append(args,
			sql.Named(fmt.Sprintf("p%d", argIdx), like),
			sql.Named(fmt.Sprintf("p%d", argIdx+1), like),
		)
	}
	return where, args
}

// QueryParams 查询卫星下遥测参数目录（按 PARA_CODE 去重分页）
func (r *Repository) QueryParams(styleCode string, parentGUID, paraClassGUID int64, page, pageSize int, keyword string, versionOnly bool, softwareCategory string) ([]paramCatalogRow, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	offset := (page - 1) * pageSize

	result, err := r.manager.Execute(styleCode, func(db *sql.DB) (any, error) {
		where, args := buildParamCatalogWhere(parentGUID, paraClassGUID, keyword, versionOnly, softwareCategory)
		query := `
SELECT PARA_CODE,
       MAX(ISNULL(PARA_NAME, '')) AS PARA_NAME,
       MAX(ISNULL(PARA_UNIT, '')) AS PARA_UNIT,
       MAX(ISNULL(PARA_CLASS_GUID, 0)) AS PARA_CLASS_GUID
FROM B_PARAM
` + where + `
GROUP BY PARA_CODE
ORDER BY PARA_CODE
OFFSET @offset ROWS FETCH NEXT @limit ROWS ONLY`
		args = append(args, sql.Named("offset", offset), sql.Named("limit", pageSize))
		rows, err := db.Query(query, args...)
		if err != nil {
			return nil, fmt.Errorf("查询 B_PARAM 失败: %w", err)
		}
		defer rows.Close()
		list := make([]paramCatalogRow, 0)
		for rows.Next() {
			var row paramCatalogRow
			if err := rows.Scan(&row.ParaCode, &row.ParaName, &row.ParaUnit, &row.ParaClassGUID); err != nil {
				return nil, fmt.Errorf("扫描 B_PARAM 失败: %w", err)
			}
			list = append(list, row)
		}
		return list, rows.Err()
	})
	if err != nil {
		return nil, err
	}
	list, ok := result.([]paramCatalogRow)
	if !ok {
		return nil, fmt.Errorf("QueryParams: unexpected result type")
	}
	return list, nil
}

// CountParams 统计卫星下遥测参数去重后的总数（与 QueryParams 同条件）
func (r *Repository) CountParams(styleCode string, parentGUID, paraClassGUID int64, keyword string, versionOnly bool, softwareCategory string) (int64, error) {
	result, err := r.manager.Execute(styleCode, func(db *sql.DB) (any, error) {
		where, args := buildParamCatalogWhere(parentGUID, paraClassGUID, keyword, versionOnly, softwareCategory)
		query := `SELECT COUNT(*) FROM (SELECT PARA_CODE FROM B_PARAM ` + where + ` GROUP BY PARA_CODE) t`
		var total int64
		if err := db.QueryRow(query, args...).Scan(&total); err != nil {
			return nil, fmt.Errorf("统计 B_PARAM 失败: %w", err)
		}
		return total, nil
	})
	if err != nil {
		return 0, err
	}
	total, ok := result.(int64)
	if !ok {
		return 0, fmt.Errorf("CountParams: unexpected result type")
	}
	return total, nil
}
