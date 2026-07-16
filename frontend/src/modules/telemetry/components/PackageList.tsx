import { Spin, Input, Tabs } from "antd";
import { SearchOutlined } from "@ant-design/icons";
import {
  useEffect,
  useState,
  useMemo,
  useCallback,
} from "react";
import { fetchParamGroups } from "../api";
import type { ParamGroupRes, PackageGroup } from "../types";
import { useTelemetryStore } from "../store";

interface PackageListProps {
  satelliteIds: string[];
  onSelectionChange: (packages: ParamGroupRes[]) => void;
  /** 父容器高度（px），用于固定列表滚动区域 */
  containerHeight?: number;
}

const PackageList: React.FC<PackageListProps> = ({
  satelliteIds,
  onSelectionChange,
  containerHeight,
}) => {
  const [loading, setLoading] = useState(false);
  const [search, setSearch] = useState("");
  const [hoveredTab, setHoveredTab] = useState<string | null>(null);
  const { paramGroups, setParamGroups, selectedPackages } = useTelemetryStore();

  // 加载参数包
  useEffect(() => {
    if (satelliteIds.length === 0) {
      setParamGroups([]);
      onSelectionChange([]);
      return;
    }

    const load = async () => {
      setLoading(true);
      try {
        const data = await fetchParamGroups(satelliteIds, true);
        setParamGroups(data);

        // 同步刷新 selectedPackages：用 API 返回的新鲜 pkgId/paramList 替换旧数据
        // （新增卫星后，旧 selectedPackages 中的 pkgId 不含新卫星映射，
        //   导致 WindowContent.availableSatellites 过滤掉新卫星）
        const currentSelected = useTelemetryStore.getState().selectedPackages;
        if (currentSelected.length > 0) {
          const freshSelected: ParamGroupRes[] = [];
          for (const group of currentSelected) {
            const freshPkgs: PackageGroup[] = [];
            for (const pkg of group.packageGroups) {
              for (const freshGroup of data) {
                const freshPkg = freshGroup.packageGroups.find(
                  (fp) => fp.pkgCode === pkg.pkgCode,
                );
                if (freshPkg) {
                  freshPkgs.push(freshPkg);
                  break;
                }
              }
            }
            if (freshPkgs.length > 0) {
              freshSelected.push({ ...group, packageGroups: freshPkgs });
            }
          }
          onSelectionChange(freshSelected);
        }
      } catch (err) {
        const msg = err instanceof Error ? err.message : "加载参数包失败";
        console.error("[PackageList]", msg);
      } finally {
        setLoading(false);
      }
    };
    load();
  }, [satelliteIds]);

  // 获取当前选中的 pkgCode 集合
  const selectedPkgCodes = useMemo(() => {
    const codes = new Set<string>();
    for (const group of selectedPackages) {
      for (const pkg of group.packageGroups) {
        codes.add(pkg.pkgCode);
      }
    }
    return codes;
  }, [selectedPackages]);

  // 点击参数包
  const handleClick = useCallback(
    (item: PackageGroup, sysCode: string) => {
      // 直接从 store 读取最新状态，避免闭包过期问题
      const currentPackages = useTelemetryStore.getState().selectedPackages;
      const isSelected = currentPackages.some((g) =>
        g.packageGroups.some((p) => p.pkgCode === item.pkgCode),
      );

      if (isSelected) {
        // 已选中，激活对应窗口
        window.dispatchEvent(
          new CustomEvent("telemetry:activate-tab", {
            detail: { pkgCode: item.pkgCode },
          }),
        );
        return;
      }

      // 未选中，添加到选中列表
      const existingGroup = currentPackages.find((g) => g.sysCode === sysCode);
      let newPackages: ParamGroupRes[];

      if (existingGroup) {
        // 已有该系统分组，添加包到该分组
        newPackages = currentPackages.map((g) =>
          g.sysCode === sysCode
            ? { ...g, packageGroups: [...g.packageGroups, item] }
            : g,
        );
      } else {
        // 新增系统分组
        newPackages = [...currentPackages, { sysCode, packageGroups: [item] }];
      }

      onSelectionChange(newPackages);
    },
    [onSelectionChange],
  );

  // 过滤参数包
  const filteredGroups = useMemo(() => {
    if (!search) return paramGroups;

    return paramGroups
      .map((group) => ({
        ...group,
        packageGroups: group.packageGroups.filter((pkg) =>
          pkg.pkgCode.toLowerCase().includes(search.toLowerCase()),
        ),
      }))
      .filter((group) => group.packageGroups.length > 0);
  }, [paramGroups, search]);

  // 构建 Tabs items
  const tabItems = useMemo(() => {
    // 将包含"星上"的分组排在最前面
    const sortedGroups = [...filteredGroups].sort((a, b) => {
      const aHasStar = a.sysCode.includes('星上') ? 1 : 0;
      const bHasStar = b.sysCode.includes('星上') ? 1 : 0;
      return bHasStar - aHasStar;
    });

    return sortedGroups.map((group) => ({
      key: group.sysCode,
      label: group.sysCode,
      children: (
        <div
          onMouseEnter={() => setHoveredTab(group.sysCode)}
          onMouseLeave={() => setHoveredTab(null)}
          style={{
            height: containerHeight ? containerHeight - 100 : undefined,
            flex: containerHeight ? undefined : 1,
            minHeight: 0,
            overflow: hoveredTab === group.sysCode ? "auto" : "hidden",
          }}
        >
          {group.packageGroups.map((pkg) => {
            const isSelected = selectedPkgCodes.has(pkg.pkgCode);
            return (
              <div
                key={pkg.pkgCode}
                onClick={() => handleClick(pkg, group.sysCode)}
                style={{
                  padding: "8px 12px",
                  cursor: "pointer",
                  borderRight: isSelected
                    ? "2px solid #1890ff"
                    : "2px solid transparent",
                  color: isSelected ? "#1890ff" : "#333",
                  backgroundColor: isSelected ? "#e6f7ff" : "transparent",
                  transition: "all 0.2s",
                  overflow: "hidden",
                  textOverflow: "ellipsis",
                  whiteSpace: "nowrap",
                }}
                title={pkg.pkgCode}
              >
                {pkg.pkgCode}
              </div>
            );
          })}
        </div>
      ),
    }));
  }, [filteredGroups, selectedPkgCodes, handleClick, hoveredTab]);

  return (
    <Spin spinning={loading}>
      <div
        style={{
          display: "flex",
          flexDirection: "column",
          flex: 1,
          minHeight: 0,
          overflow: "hidden",
          padding: 10,
          boxSizing: "border-box",
        }}
      >
        <Input
          placeholder="搜索参数包"
          prefix={<SearchOutlined />}
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          allowClear
          style={{ marginBottom: 8 }}
        />

        <Tabs
          items={tabItems}
          size="small"
          style={{
            flex: 1,
            minHeight: 0,
            overflow: "hidden",
            display: "flex",
            flexDirection: "column",
          }}
          tabBarStyle={{ marginBottom: 0 }}
        > </Tabs>
      </div>
    </Spin>
  );
};

export default PackageList;
