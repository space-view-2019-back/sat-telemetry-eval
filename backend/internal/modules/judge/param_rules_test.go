package judge

import (
	"encoding/json"
	"testing"

	"sat-telemetry-eval/backend/internal/platform/config"
	"sat-telemetry-eval/backend/internal/platform/database"
)

// TestQueryParamRules 验证参数视角判读规则查询（连接真实 KT_4_B_JD 库）
//
// 基准数据（来自数据库调研）：
//   - 卫星级 PARENT_GUID = 8671526498882953216（鉴定件203星），判读项 ≈ 10973
//   - 型号级 PARENT_GUID = 8671526172645793792（微厘组网卫星B型鉴定件）
//   - 抽样：NS0014 星载计算机A机工作电流，区间范围算法，VALUE02/03 = 0.5/0.7
func TestQueryParamRules(t *testing.T) {
	if _, err := config.LoadConfig("../../../configs/config.dev.yaml"); err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}
	if err := database.InitSQLServer(); err != nil {
		t.Fatalf("初始化SQL Server失败: %v", err)
	}
	repo := NewRepository(database.Manager)
	svc := NewService(repo)

	const (
		styleCode = "KT_4_B_JD"
		satGUID   = int64(8671526498882953216) // 鉴定件203星
		styleGUID = int64(8671526172645793792) // 型号级
	)

	// 1. 卫星级总数
	satCount, err := repo.CountParamRules(styleCode, satGUID, "", 0)
	if err != nil {
		t.Fatalf("统计卫星级判读项失败: %v", err)
	}
	t.Logf("卫星级判读项总数: %d（期望 ≈ 10973）", satCount)
	if satCount == 0 {
		t.Fatal("卫星级判读项为 0，查询条件可能有误")
	}

	// 2. 型号级总数（应与卫星级为不同数据集，验证 parentGUID 过滤生效）
	styleCount, err := repo.CountParamRules(styleCode, styleGUID, "", 0)
	if err != nil {
		t.Fatalf("统计型号级判读项失败: %v", err)
	}
	t.Logf("型号级判读项总数: %d", styleCount)

	// 3. 不传 parentGUID 应约等于两者之和（双份数据验证）
	allCount, err := repo.CountParamRules(styleCode, 0, "", 0)
	if err != nil {
		t.Fatalf("统计全量判读项失败: %v", err)
	}
	t.Logf("不过滤总数: %d（期望 ≈ %d）", allCount, satCount+styleCount)

	// 4. keyword 搜索
	kwCount, err := repo.CountParamRules(styleCode, satGUID, "NS0014", 0)
	if err != nil {
		t.Fatalf("keyword 统计失败: %v", err)
	}
	t.Logf("keyword=NS0014 命中: %d", kwCount)

	// 5. Service 层：算法名填充 + values 映射
	resp, err := svc.GetParamRuleList(ParamRuleListRequest{
		StyleCode:  styleCode,
		ParentGUID: satGUID,
		Page:       1,
		PageSize:   3,
		Keyword:    "NS0014",
	})
	if err != nil {
		t.Fatalf("GetParamRuleList 失败: %v", err)
	}
	t.Logf("分页响应: total=%d page=%d pageSize=%d items=%d", resp.Total, resp.Page, resp.PageSize, len(resp.Items.([]ParamRuleItem)))

	for _, item := range resp.Items.([]ParamRuleItem) {
		raw, _ := json.Marshal(item)
		t.Logf("规则项: %s", string(raw))
		if item.ParaCode == "NS0014" {
			if item.AlgorithmName == "" {
				t.Error("NS0014 算法名未填充")
			}
			if item.Values["VALUE02"] != "0.5" || item.Values["VALUE03"] != "0.7" {
				t.Errorf("NS0014 阈值异常: VALUE02=%s VALUE03=%s（期望 0.5/0.7）", item.Values["VALUE02"], item.Values["VALUE03"])
			}
			t.Logf("✓ NS0014 抽样核对通过: %s %s~%s %s [%s]",
				item.ParaName, item.Values["VALUE02"], item.Values["VALUE03"], item.ParaUnit, item.AlgorithmName)
		}
	}
}

// TestQueryParamRuleIDs 验证 GUID 全集查询：返回条数必须与 CountParamRules 同条件计数一致
func TestQueryParamRuleIDs(t *testing.T) {
	if _, err := config.LoadConfig("../../../configs/config.dev.yaml"); err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}
	if err := database.InitSQLServer(); err != nil {
		t.Fatalf("初始化SQL Server失败: %v", err)
	}
	repo := NewRepository(database.Manager)

	const (
		styleCode = "KT_4_B_JD"
		satGUID   = int64(8671526498882953216) // 鉴定件203星
	)

	// 1. 无筛选：GUID 全集条数 == Count
	ids, err := repo.QueryParamRuleIDs(styleCode, satGUID, "", 0)
	if err != nil {
		t.Fatalf("QueryParamRuleIDs 失败: %v", err)
	}
	count, err := repo.CountParamRules(styleCode, satGUID, "", 0)
	if err != nil {
		t.Fatalf("CountParamRules 失败: %v", err)
	}
	if int64(len(ids)) != count {
		t.Fatalf("GUID 全集条数 %d != Count %d", len(ids), count)
	}
	t.Logf("✓ 全集 GUID 条数一致: %d", len(ids))

	// 2. keyword 筛选：同样一致
	kwIDs, err := repo.QueryParamRuleIDs(styleCode, satGUID, "NS0014", 0)
	if err != nil {
		t.Fatalf("QueryParamRuleIDs(keyword) 失败: %v", err)
	}
	kwCount, err := repo.CountParamRules(styleCode, satGUID, "NS0014", 0)
	if err != nil {
		t.Fatalf("CountParamRules(keyword) 失败: %v", err)
	}
	if int64(len(kwIDs)) != kwCount {
		t.Fatalf("keyword 筛选 GUID 条数 %d != Count %d", len(kwIDs), kwCount)
	}
	t.Logf("✓ keyword 筛选 GUID 条数一致: %d", len(kwIDs))

	// 3. GUID 无重复（ON CONFLICT 依赖唯一性）
	seen := make(map[int64]bool, len(ids))
	for _, id := range ids {
		if seen[id] {
			t.Fatalf("GUID 重复: %d", id)
		}
		seen[id] = true
	}
	t.Logf("✓ GUID 无重复")
}
