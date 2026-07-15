package telemetry

import (
	"database/sql"
	"fmt"
)

// Param 对应 B_PARAM 表
type Param struct {
	ID             int64          `db:"PARA_GUID"`
	ParaClassID    int64          `db:"PARA_CLASS_GUID"`
	ParentID       int64          `db:"PARENT_GUID"`
	Code           string         `db:"PARA_CODE"`
	Name           string         `db:"PARA_NAME"`
	ParaValueType  sql.NullInt64  `db:"PARA_VALUE_TYPE"`   // 工程值类型（1801=uint, 1803=float, 1804=...）
	RawValueType   sql.NullInt64  `db:"RAW_VALUE_TYPE"`    // 源码值类型（2201=uint16, 2203, 2204...）
	ParaMode       sql.NullInt64  `db:"PARA_MODE"`         // 参数模式
	ParaLen        sql.NullInt64  `db:"PARA_LEN"`          // 参数长度（字节数）
	Offset1        sql.NullInt64  `db:"OFFSET_1"`          // 字节偏移1（-1=不使用）
	Offset2        sql.NullInt64  `db:"OFFSET_2"`          // 字节偏移2
	Offset3        sql.NullInt64  `db:"OFFSET_3"`          // 字节偏移3
	Offset4        sql.NullInt64  `db:"OFFSET_4"`          // 字节偏移4
	ParaMask       sql.NullString `db:"PARA_MASK"`         // 位掩码（hex，如 "FFFF"）
	ProcID         sql.NullInt64  `db:"PROC_ID"`           // 处理算法 ID
	ProcDesc       sql.NullString `db:"PROC_DESC"`         // 算法公式代码（如 "Q0465"）
	ValueDesc      sql.NullString `db:"VALUE_DESC"`        // 枚举映射代码
	ParaUnit       sql.NullString `db:"PARA_UNIT"`         // 单位（A, V 等）
	MinValue       sql.NullFloat64 `db:"MIN_VALUE"`        // 最小值
	MaxValue       sql.NullFloat64 `db:"MAX_VALUE"`        // 最大值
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

// GetOffsets 返回有效的字节偏移量列表（过滤掉 -1 和无效值）
func (p *Param) GetOffsets() []int {
	var offsets []int
	for _, off := range []sql.NullInt64{p.Offset1, p.Offset2, p.Offset3, p.Offset4} {
		if off.Valid && off.Int64 >= 0 {
			offsets = append(offsets, int(off.Int64))
		}
	}
	return offsets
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
