package telemetry

import (
	"database/sql"
	"fmt"
)

// Param 对应 B_PARAM 表
type Param struct {
	ID          int64  `db:"PARA_GUID"`
	ParaClassID int64  `db:"PARA_CLASS_GUID"`
	ParentID    int64  `db:"PARENT_GUID"`
	Code        string `db:"PARA_CODE"`
	Name        string `db:"PARA_NAME"`
}

// ShowCode 返回参数显示编码: paraCode + "_" + paraName
func (p *Param) ShowCode() string {
	return p.Code + "_" + p.Name
}

// GetPKGCode 返回包编码: paraCode 前2个字符
func (p *Param) GetPKGCode() string {
	if len(p.Code) >= 2 {
		return p.Code[:2]
	}
	return p.Code
}

// ParaClass 对应 B_PARA_CLASS 表
type ParaClass struct {
	ID         int64          `db:"PARA_CLASS_GUID"`
	ParentID   int64          `db:"PARENT_GUID"`
	StyleID    int64          `db:"STYLE_GUID"`
	ClassName  string         `db:"CLASS_NAME"`
	ModifyDesc sql.NullString `db:"MODIFY_DESC"`
}

// ShowCode 返回参数类显示编码
func (pc *ParaClass) ShowCode() string {
	return pc.ClassName + pc.ModifyDesc.String
}

// GroupKey 返回分组键: parentGuid + "_" + dbName
func (pc *ParaClass) GroupKey(dbName string) string {
	return fmt.Sprintf("%d_%s", pc.ParentID, dbName)
}

// SysClass 对应 B_SYS_CLASS 表
type SysClass struct {
	ID         int64          `db:"GU_ID"`
	SysName    string         `db:"SYS_NAME"`
	SysCode    string         `db:"SYS_CODE"`
	ModifyDesc sql.NullString `db:"MODIFY_DESC"`
}

// ShowCode 返回系统类显示编码
func (sc *SysClass) ShowCode() string {
	return sc.SysName
}

// Pkg 对应 B_PKG 表
type Pkg struct {
	ID       int64          `db:"PKG_GUID"`
	ParentID int64          `db:"PARENT_GUID"`
	PkgCode  string         `db:"PKG_CODE"`
	PkgFlag  string         `db:"PKG_FLAG"`
	PkgLen   int            `db:"PKG_LEN"`
	SubMask  sql.NullString `db:"SUB_MASK"`
	SubFlag  sql.NullString `db:"SUB_FLAG"`
	PkgDesc  sql.NullString `db:"PKG_DESC"`
}
