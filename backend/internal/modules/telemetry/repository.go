package telemetry

import (
	"database/sql"
	"fmt"

	"sat-telemetry-eval/backend/internal/platform/database"
)

// Repository 遥测数据访问层
type Repository struct {
	manager *database.DataSourceManager
}

// NewRepository 创建遥测数据访问层
func NewRepository(manager *database.DataSourceManager) *Repository {
	return &Repository{manager: manager}
}

// QuerySysClasses 查询系统分类（动态数据源）
func (r *Repository) QuerySysClasses(styleCode string) ([]SysClass, error) {
	result, err := r.manager.Execute(styleCode, func(db *sql.DB) (any, error) {
		query := `SELECT GU_ID, SYS_NAME, SYS_CODE, MODIFY_DESC FROM B_SYS_CLASS ORDER BY GU_ID`
		rows, err := db.Query(query)
		if err != nil {
			return nil, fmt.Errorf("查询B_SYS_CLASS失败: %w", err)
		}
		defer rows.Close()

		var list []SysClass
		for rows.Next() {
			var s SysClass
			if err := rows.Scan(&s.ID, &s.SysName, &s.SysCode, &s.ModifyDesc); err != nil {
				return nil, fmt.Errorf("扫描B_SYS_CLASS失败: %w", err)
			}
			list = append(list, s)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("遍历B_SYS_CLASS失败: %w", err)
		}
		return list, nil
	})
	if err != nil {
		return nil, err
	}
	list, ok := result.([]SysClass)
	if !ok {
		return nil, fmt.Errorf("QuerySysClasses: unexpected result type")
	}
	return list, nil
}

// QueryParaClasses 查询参数分类（动态数据源）
func (r *Repository) QueryParaClasses(styleCode string) ([]ParaClass, error) {
	result, err := r.manager.Execute(styleCode, func(db *sql.DB) (any, error) {
		query := `SELECT PARA_CLASS_GUID, PARENT_GUID, STYLE_GUID, CLASS_NAME, MODIFY_DESC FROM B_PARA_CLASS ORDER BY PARA_CLASS_GUID`
		rows, err := db.Query(query)
		if err != nil {
			return nil, fmt.Errorf("查询B_PARA_CLASS失败: %w", err)
		}
		defer rows.Close()

		var list []ParaClass
		for rows.Next() {
			var pc ParaClass
			if err := rows.Scan(&pc.ID, &pc.ParentID, &pc.StyleID, &pc.ClassName, &pc.ModifyDesc); err != nil {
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
	list, ok := result.([]ParaClass)
	if !ok {
		return nil, fmt.Errorf("QueryParaClasses: unexpected result type")
	}
	return list, nil
}

// QueryParams 查询参数（动态数据源）
func (r *Repository) QueryParams(styleCode string) ([]Param, error) {
	result, err := r.manager.Execute(styleCode, func(db *sql.DB) (any, error) {
		query := `SELECT PARA_GUID, PARA_CLASS_GUID, PARENT_GUID, PARA_CODE, PARA_NAME,
			PARA_VALUE_TYPE, RAW_VALUE_TYPE, PARA_MODE, PARA_LEN,
			OFFSET_1, OFFSET_2, OFFSET_3, OFFSET_4,
			PARA_MASK, PROC_ID, PROC_DESC, VALUE_DESC,
			PARA_UNIT, MIN_VALUE, MAX_VALUE
			FROM B_PARAM ORDER BY PARA_CODE`
		rows, err := db.Query(query)
		if err != nil {
			return nil, fmt.Errorf("查询B_PARAM失败: %w", err)
		}
		defer rows.Close()

		var list []Param
		for rows.Next() {
			var p Param
			if err := rows.Scan(
				&p.ID, &p.ParaClassID, &p.ParentID, &p.Code, &p.Name,
				&p.ParaValueType, &p.RawValueType, &p.ParaMode, &p.ParaLen,
				&p.Offset1, &p.Offset2, &p.Offset3, &p.Offset4,
				&p.ParaMask, &p.ProcID, &p.ProcDesc, &p.ValueDesc,
				&p.ParaUnit, &p.MinValue, &p.MaxValue,
			); err != nil {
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
	list, ok := result.([]Param)
	if !ok {
		return nil, fmt.Errorf("QueryParams: unexpected result type")
	}
	return list, nil
}

// QueryPkgs 查询遥测包（动态数据源）
func (r *Repository) QueryPkgs(styleCode string) ([]Pkg, error) {
	result, err := r.manager.Execute(styleCode, func(db *sql.DB) (any, error) {
		query := `SELECT PKG_GUID, PARENT_GUID, PKG_CODE, PKG_FLAG, PKG_LEN, SUB_MASK, SUB_FLAG, PKG_DESC FROM B_PKG ORDER BY PKG_CODE`
		rows, err := db.Query(query)
		if err != nil {
			return nil, fmt.Errorf("查询B_PKG失败: %w", err)
		}
		defer rows.Close()

		var list []Pkg
		for rows.Next() {
			var p Pkg
			if err := rows.Scan(&p.ID, &p.ParentID, &p.PkgCode, &p.PkgFlag, &p.PkgLen, &p.SubMask, &p.SubFlag, &p.PkgDesc); err != nil {
				return nil, fmt.Errorf("扫描B_PKG失败: %w", err)
			}
			list = append(list, p)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("遍历B_PKG失败: %w", err)
		}
		return list, nil
	})
	if err != nil {
		return nil, err
	}
	list, ok := result.([]Pkg)
	if !ok {
		return nil, fmt.Errorf("QueryPkgs: unexpected result type")
	}
	return list, nil
}

// QuerySatelliteDBName 查询卫星数据库名称、样式编码和序列号（主数据源）
// 通过关联 G_SATELITE、G_BATH、G_STYLE 三表获取
func (r *Repository) QuerySatelliteDBName(satID int64) (dbName string, styleCode string, serialNum int64, err error) {
	db, err := r.manager.GetPrimary()
	if err != nil {
		return "", "", 0, fmt.Errorf("获取主数据源失败: %w", err)
	}

	query := `SELECT s.SATELITE_DB_NAME, st.STYLE_CODE, s.SATELITE_SERIALNUM
		FROM G_SATELITE s
		JOIN G_BATH b ON s.PARENT_GUID = b.BATH_GUID
		JOIN G_STYLE st ON b.STYLE_GUID = st.STYLE_GUID
		WHERE s.SATELITE_SERIALNUM = @p1`

	err = db.QueryRow(query, satID).Scan(&dbName, &styleCode, &serialNum)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", "", 0, fmt.Errorf("卫星不存在: %d", satID)
		}
		return "", "", 0, fmt.Errorf("查询卫星信息失败(satID=%d): %w", satID, err)
	}
	return dbName, styleCode, serialNum, nil
}
