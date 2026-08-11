package paramsync

import (
	"encoding/json"
	"testing"

	"sat-telemetry-eval/backend/internal/platform/config"
	"sat-telemetry-eval/backend/internal/platform/database"
	"sat-telemetry-eval/backend/internal/platform/log"
)

// TestParamSyncAssembly 连 dev 库验证数据组装（需要可访问 dev 环境数据库）
func TestParamSyncAssembly(t *testing.T) {
	// 1. 加载配置 + 初始化多数据源
	cfgPath := "../../../configs/config.dev.yaml"
	if _, err := config.LoadConfig(cfgPath); err != nil {
		t.Skipf("加载配置失败，跳过: %v", err)
	}
	log.InitLogger()
	if err := database.InitSQLServer(); err != nil {
		t.Skipf("初始化多数据源失败，跳过: %v", err)
	}
	defer database.Manager.CloseAll()

	repo := NewRepository(database.Manager)

	// 2. 查所有卫星 + styleCode
	sats, err := repo.QuerySatelliteStyles(nil)
	if err != nil {
		t.Fatalf("查询卫星型号信息失败: %v", err)
	}
	t.Logf("卫星数量: %d", len(sats))
	for _, s := range sats {
		t.Logf("  卫星: guid=%d name=%s code=%s styleCode=%s", s.SatGUID, s.SatName, s.SatCode, s.StyleCode)
	}

	// 3. 遍历 styleCode，选第一个可用子库验证查询与归包组装（跳过不可用的库）
	styleCode, paraClasses := pickAvailableStyle(t, repo, sats)

	if paraClasses == nil {
		t.Skip("没有可用的子库，跳过组装验证")
	}
	t.Logf("参数包数量(styleCode=%s): %d", styleCode, len(paraClasses))

	// 按卫星查 B_PARAM（第1层关联：PARENT_GUID = SATELITE_GUID，每个参数唯一）
	var satGUIDs []int64
	for _, s := range sats {
		if s.StyleCode == styleCode {
			satGUIDs = append(satGUIDs, s.SatGUID)
		}
	}
	params, err := repo.QueryParams(styleCode, satGUIDs)
	if err != nil {
		t.Fatalf("查询参数失败 styleCode=%s: %v", styleCode, err)
	}
	t.Logf("参数行数(styleCode=%s, 卫星数=%d): %d", styleCode, len(satGUIDs), len(params))

	// 4. 取第一个卫星的参数，通过 PARA_CLASS_GUID 归包组装
	var satParams []ParamRow
	for _, p := range params {
		if p.ParentGUID == satGUIDs[0] {
			satParams = append(satParams, p)
		}
	}
	packageList := buildPackageList(paraClasses, satParams)

	matched := 0
	for _, pkg := range packageList {
		matched += len(pkg.ParamList)
		t.Logf("  参数包: code=%s name=%s params=%d", pkg.PackageCode, pkg.PackageName, len(pkg.ParamList))
	}
	t.Logf("归包参数总数: %d / %d", matched, len(satParams))

	// 5. 输出完整 JSON 检查格式
	data := []SatelliteSyncData{{
		SatelliteName: "test-sat",
		SatelliteCode: "00000",
		Source:        0,
		PackageList:   packageList,
	}}
	out, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		t.Fatalf("序列化失败: %v", err)
	}
	t.Logf("推送 JSON:\n%s", string(out))
}

// pickAvailableStyle 遍历去重后的 styleCode，返回第一个可成功查询 B_PARA_CLASS 的子库
func pickAvailableStyle(t *testing.T, repo *Repository, sats []SatelliteStyleInfo) (string, []ParaClassRow) {
	t.Helper()
	seen := make(map[string]bool)
	for _, s := range sats {
		if seen[s.StyleCode] {
			continue
		}
		seen[s.StyleCode] = true

		paraClasses, err := repo.QueryParaClasses(s.StyleCode)
		if err != nil {
			t.Logf("子库不可用，跳过 styleCode=%s: %v", s.StyleCode, err)
			continue
		}
		return s.StyleCode, paraClasses
	}
	return "", nil
}
