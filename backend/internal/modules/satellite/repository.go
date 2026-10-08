package satellite

import (
	"database/sql"
	"fmt"
)

// Repository 卫星数据访问层
type Repository struct {
	db *sql.DB
}

// NewRepository 创建卫星数据访问层
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// QueryStyles 查询所有样式
func (r *Repository) QueryStyles() ([]Style, error) {
	query := `SELECT STYLE_GUID, STYLE_NAME, STYLE_CODE, STYLE_SERIALNUM,
		STYLE_DESC, STYLE_DB_NAME, STYLE_DB_IP, STYLE_DB_PORT,
		STYLE_DB_USER, SYTLE_DB_PASS
		FROM G_STYLE ORDER BY STYLE_SERIALNUM`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("查询G_STYLE失败: %w", err)
	}
	defer rows.Close()

	var styles []Style
	for rows.Next() {
		var s Style
		if err := rows.Scan(&s.ID, &s.Name, &s.Code, &s.SerialNum,
			&s.Desc, &s.DbName, &s.DbIP, &s.DbPort,
			&s.DbUser, &s.SytleDBPass); err != nil {
			return nil, fmt.Errorf("扫描G_STYLE失败: %w", err)
		}
		styles = append(styles, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历G_STYLE失败: %w", err)
	}
	return styles, nil
}

// QueryBathsByStyleID 根据样式ID查询批次
func (r *Repository) QueryBathsByStyleID(styleID int64) ([]Bath, error) {
	query := `SELECT BATH_GUID, STYLE_GUID, BATH_NAME, BATH_CODE, BATH_SERIALNUM
		FROM G_BATH WHERE STYLE_GUID = @p1 ORDER BY BATH_SERIALNUM`
	rows, err := r.db.Query(query, styleID)
	if err != nil {
		return nil, fmt.Errorf("查询G_BATH失败(styleID=%d): %w", styleID, err)
	}
	defer rows.Close()

	var baths []Bath
	for rows.Next() {
		var b Bath
		if err := rows.Scan(&b.ID, &b.StyleID, &b.Name, &b.Code, &b.SerialNum); err != nil {
			return nil, fmt.Errorf("扫描G_BATH失败: %w", err)
		}
		baths = append(baths, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历G_BATH失败: %w", err)
	}
	return baths, nil
}

// QuerySatellitesByParentID 根据父级ID查询卫星
// parentID 可以是 G_BATH.BATH_GUID（正常批次），也可以是 G_STYLE.STYLE_GUID（型号下无批次时直挂）
func (r *Repository) QuerySatellitesByParentID(parentID int64) ([]Satellite, error) {
	query := `SELECT SATELITE_GUID, PARENT_GUID, SATELITE_NAME, SATELITE_CODE,
		SATELITE_SERIALNUM, SATELITE_DB_NAME
		FROM G_SATELITE WHERE PARENT_GUID = @p1 ORDER BY SATELITE_SERIALNUM`
	rows, err := r.db.Query(query, parentID)
	if err != nil {
		return nil, fmt.Errorf("查询G_SATELITE失败(parentID=%d): %w", parentID, err)
	}
	defer rows.Close()

	var satellites []Satellite
	for rows.Next() {
		var s Satellite
		if err := rows.Scan(&s.ID, &s.ParentID, &s.Name, &s.Code, &s.SerialNum, &s.DbName); err != nil {
			return nil, fmt.Errorf("扫描G_SATELITE失败: %w", err)
		}
		satellites = append(satellites, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历G_SATELITE失败: %w", err)
	}
	return satellites, nil
}

// QueryAllSatellitesWithSerialNum 查询所有有序列号的卫星
func (r *Repository) QueryAllSatellitesWithSerialNum() ([]Satellite, error) {
	query := `SELECT SATELITE_GUID, PARENT_GUID, SATELITE_NAME, SATELITE_CODE,
		SATELITE_SERIALNUM, SATELITE_DB_NAME
		FROM G_SATELITE WHERE SATELITE_SERIALNUM > 0 ORDER BY SATELITE_SERIALNUM`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("查询G_SATELITE失败: %w", err)
	}
	defer rows.Close()

	var satellites []Satellite
	for rows.Next() {
		var s Satellite
		if err := rows.Scan(&s.ID, &s.ParentID, &s.Name, &s.Code, &s.SerialNum, &s.DbName); err != nil {
			return nil, fmt.Errorf("扫描G_SATELITE失败: %w", err)
		}
		satellites = append(satellites, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历G_SATELITE失败: %w", err)
	}
	return satellites, nil
}

// QuerySatelliteByID 根据ID查询单个卫星
func (r *Repository) QuerySatelliteByID(id int64) (*Satellite, error) {
	query := `SELECT SATELITE_GUID, PARENT_GUID, SATELITE_NAME, SATELITE_CODE,
		SATELITE_SERIALNUM, SATELITE_DB_NAME
		FROM G_SATELITE WHERE SATELITE_GUID = @p1`
	s := &Satellite{}
	err := r.db.QueryRow(query, id).Scan(&s.ID, &s.ParentID, &s.Name, &s.Code, &s.SerialNum, &s.DbName)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("卫星不存在: %d", id)
		}
		return nil, fmt.Errorf("查询G_SATELITE失败(id=%d): %w", id, err)
	}
	return s, nil
}
