import { Spin, Input, Tabs } from 'antd';
import { SearchOutlined } from '@ant-design/icons';
import { useEffect, useState, useMemo, useCallback } from 'react';
import { fetchParamGroups } from '../api';
import type { ParamGroupRes, PackageGroup } from '../types';
import { useTelemetryStore } from '../store';

interface PackageListProps {
  satelliteIds: string[];
  onSelectionChange: (packages: ParamGroupRes[]) => void;
}

const PackageList: React.FC<PackageListProps> = ({ satelliteIds, onSelectionChange }) => {
  const [loading, setLoading] = useState(false);
  const [search, setSearch] = useState('');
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
      } catch (err) {
        const msg = err instanceof Error ? err.message : '加载参数包失败';
        console.error('[PackageList]', msg);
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
        g.packageGroups.some((p) => p.pkgCode === item.pkgCode)
      );

      if (isSelected) {
        // 已选中，激活对应窗口
        window.dispatchEvent(
          new CustomEvent('telemetry:activate-tab', {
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
            : g
        );
      } else {
        // 新增系统分组
        newPackages = [...currentPackages, { sysCode, packageGroups: [item] }];
      }

      onSelectionChange(newPackages);
    },
    [onSelectionChange]
  );

  // 过滤参数包
  const filteredGroups = useMemo(() => {
    if (!search) return paramGroups;

    return paramGroups
      .map((group) => ({
        ...group,
        packageGroups: group.packageGroups.filter(
          (pkg) =>
            pkg.pkgCode.toLowerCase().includes(search.toLowerCase())
        ),
      }))
      .filter((group) => group.packageGroups.length > 0);
  }, [paramGroups, search]);

  // 构建 Tabs items
  const tabItems = useMemo(() => {
    return filteredGroups.map((group) => ({
      key: group.sysCode,
      label: group.sysCode,
      children: (
        <div style={{ maxHeight: 400, overflow: 'auto' }}>
          {group.packageGroups.map((pkg) => {
            const isSelected = selectedPkgCodes.has(pkg.pkgCode);
            return (
              <div
                key={pkg.pkgCode}
                onClick={() => handleClick(pkg, group.sysCode)}
                style={{
                  padding: '8px 12px',
                  cursor: 'pointer',
                  borderRight: isSelected ? '2px solid #1890ff' : '2px solid transparent',
                  color: isSelected ? '#1890ff' : '#333',
                  backgroundColor: isSelected ? '#e6f7ff' : 'transparent',
                  transition: 'all 0.2s',
                  overflow: 'hidden',
                  textOverflow: 'ellipsis',
                  whiteSpace: 'nowrap',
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
  }, [filteredGroups, selectedPkgCodes, handleClick]);

  return (
    <Spin spinning={loading}>
      <div style={{ display: 'flex', flexDirection: 'column', height: '100%' }}>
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
          style={{ flex: 1, overflow: 'hidden' }}
          tabBarStyle={{ marginBottom: 0 }}
        />
      </div>
    </Spin>
  );
};

export default PackageList;
