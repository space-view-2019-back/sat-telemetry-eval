package dailyreport

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	"sat-telemetry-eval/backend/internal/platform/database"
)

// satIDs 判读库与过程库使用的两套卫星标识
type satIDs struct {
	// JudgeParentGUID G_SATELITE.SATELITE_GUID（B_JUDGE.PARENT_GUID / param-rules）
	JudgeParentGUID int64
	// TDSatID TDengine s_paradata.satellite_id TAG（= SATELITE_SERIALNUM）
	TDSatID string
	Name    string
}

// resolveSatIDs 将配置中的 parentGUID 解析为判读 GUID + TD serial。
// parentGUID 可能是：卫星 GUID、SERIALNUM，或误存的批次 GUID（再按 satelliteName 兜底）。
func resolveSatIDs(parentGUID, satelliteName string) (*satIDs, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(parentGUID), 10, 64)
	if err != nil || id == 0 {
		return nil, fmt.Errorf("parentGUID 格式错误: %s", parentGUID)
	}
	mgr := database.GetManager()
	if mgr == nil {
		// SQL Server 不可用时：原样透传（TD 若存的是 serial 且配置也是 serial 仍可用）
		return &satIDs{JudgeParentGUID: id, TDSatID: strconv.FormatInt(id, 10)}, nil
	}
	db, err := mgr.GetPrimary()
	if err != nil {
		return nil, fmt.Errorf("获取主数据源失败: %w", err)
	}

	if out, ok := lookupSat(db, `
		SELECT SATELITE_GUID, SATELITE_SERIALNUM, SATELITE_NAME
		FROM G_SATELITE WHERE SATELITE_GUID = @p1`, id); ok {
		return out, nil
	}
	if out, ok := lookupSat(db, `
		SELECT SATELITE_GUID, SATELITE_SERIALNUM, SATELITE_NAME
		FROM G_SATELITE WHERE SATELITE_SERIALNUM = @p1`, id); ok {
		return out, nil
	}

	// 误存批次 GUID：按配置上的卫星名在该批次下定位
	name := strings.TrimSpace(satelliteName)
	if name != "" {
		if out, ok := lookupSat(db, `
			SELECT SATELITE_GUID, SATELITE_SERIALNUM, SATELITE_NAME
			FROM G_SATELITE WHERE PARENT_GUID = @p1 AND SATELITE_NAME = @p2`, id, name); ok {
			return out, nil
		}
	}

	return nil, fmt.Errorf("无法解析卫星标识 parentGUID=%s name=%q（需为 SATELITE_GUID 或 SERIALNUM）", parentGUID, satelliteName)
}

func lookupSat(db *sql.DB, query string, args ...any) (*satIDs, bool) {
	var guid, serial int64
	var name string
	err := db.QueryRow(query, args...).Scan(&guid, &serial, &name)
	if err == sql.ErrNoRows {
		return nil, false
	}
	if err != nil {
		return nil, false
	}
	if guid == 0 || serial == 0 {
		return nil, false
	}
	return &satIDs{
		JudgeParentGUID: guid,
		TDSatID:         strconv.FormatInt(serial, 10),
		Name:            name,
	}, true
}
