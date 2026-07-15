import { Modal, Tree, Input, Button, Space, List, Tag, Empty, message, Tabs, Checkbox, Popconfirm, Drawer } from 'antd';
import { SaveOutlined, ExportOutlined, ImportOutlined, DeleteOutlined, SearchOutlined, CloseOutlined, SettingOutlined } from '@ant-design/icons';
import { useState, useEffect, useCallback, useMemo, useRef, type Key } from 'react';
import type { DataNode } from 'antd/es/tree';
import { fetchParamGroups } from '../api';
import type { ParamGroupRes, SavedParamGroup, CustomParamRow, PackageParamGroup } from '../types';
import type { SatelliteGroupNode } from '@/modules/satellite/types';

const STORAGE_KEY = "custom_param_groups";

interface ParamSelectDialogProps {
  open: boolean;
  onClose: () => void;
  onApply: (payload: {
    rows: CustomParamRow[];
    satelliteCount: number;
    paramCount: number;
  }) => void;
  satelliteIds: string[];
  satelliteIdNameMap?: Record<string, { cnName?: string }>;
  satelliteGroups?: SatelliteGroupNode[];
}

// 包项接口
interface PackageItem {
  label: string;
  pkgCode: string;
  paramList: PackageParamGroup[];
}

const ParamSelectDialog: React.FC<ParamSelectDialogProps> = ({
  open,
  onClose,
  onApply,
  satelliteIds,
  satelliteIdNameMap = {},
  satelliteGroups = [],
}) => {
  const [paramGroups, setParamGroups] = useState<ParamGroupRes[]>([]);
  const [loading, setLoading] = useState(false);
  const [checkedKeys, setCheckedKeys] = useState<Key[]>([]);
  const [savedGroups, setSavedGroups] = useState<SavedParamGroup[]>([]);
  const [newGroupName, setNewGroupName] = useState('');
  const [groupSearchText, setGroupSearchText] = useState('');
  const [activeTab, setActiveTab] = useState('');
  const [focusedPkgCode, setFocusedPkgCode] = useState('');
  const [pkgSearchText, setPkgSearchText] = useState('');
  const [paramSearchText, setParamSearchText] = useState('');
  const [selectedGroupIds, setSelectedGroupIds] = useState<string[]>([]);
  const [selectedSatelliteIds, setSelectedSatelliteIds] = useState<string[]>([]);
  const [satelliteSearchText, setSatelliteSearchText] = useState('');
  const [quickSearchText, setQuickSearchText] = useState('');
  const importInputRef = useRef<HTMLInputElement>(null);
  const pendingRestoreGroupRef = useRef<SavedParamGroup | null>(null);
  const [groupDrawerVisible, setGroupDrawerVisible] = useState(false);

  // 加载保存的分组
  useEffect(() => {
    try {
      const stored = localStorage.getItem(STORAGE_KEY);
      if (stored) setSavedGroups(JSON.parse(stored));
    } catch {}
  }, []);

  // 将卫星分组数据递归转为 Ant Design Tree 的 DataNode 格式
  const buildSatelliteTree = useCallback((nodes: SatelliteGroupNode[]): DataNode[] => {
    return nodes.map((node) => ({
      title: node.label,
      key: node.value,
      children: node.children?.length ? buildSatelliteTree(node.children) : undefined,
      isLeaf: !node.children?.length,
    }));
  }, []);

  // 递归过滤卫星树
  const filterSatelliteTree = useCallback((nodes: DataNode[], keyword: string): DataNode[] => {
    if (!keyword) return nodes;
    return nodes
      .map((node) => {
        const children = node.children ? filterSatelliteTree(node.children, keyword) : undefined;
        const selfMatch = String(node.title).toLowerCase().includes(keyword);
        if (selfMatch || (children && children.length > 0)) {
          return { ...node, children };
        }
        return null;
      })
      .filter(Boolean) as DataNode[];
  }, []);

  // 收集树中所有叶子节点的 key
  const collectLeafKeys = useCallback((nodes: DataNode[]): Set<string> => {
    const leafSet = new Set<string>();
    const walk = (nodeList: DataNode[]) => {
      nodeList.forEach((node) => {
        if (!node.children?.length) {
          leafSet.add(String(node.key));
        } else {
          walk(node.children);
        }
      });
    };
    walk(nodes);
    return leafSet;
  }, []);

  // 完整卫星树
  const fullSatelliteTree = useMemo(() => buildSatelliteTree(satelliteGroups), [satelliteGroups, buildSatelliteTree]);

  // 过滤后的卫星树
  const filteredSatelliteTree = useMemo(() => {
    const keyword = satelliteSearchText.trim().toLowerCase();
    return filterSatelliteTree(fullSatelliteTree, keyword);
  }, [fullSatelliteTree, satelliteSearchText, filterSatelliteTree]);

  // 所有叶子节点 key 集合
  const allLeafKeys = useMemo(() => collectLeafKeys(fullSatelliteTree), [fullSatelliteTree, collectLeafKeys]);

  // 当前选中的卫星中只保留叶子节点
  const selectedSatelliteLeafIds = useMemo(() => {
    return selectedSatelliteIds.filter((id) => allLeafKeys.has(id));
  }, [selectedSatelliteIds, allLeafKeys]);

  // 卫星 checkbox 变化
  const handleSatelliteCheck = useCallback((checked: any) => {
    const keys: string[] = Array.isArray(checked) ? checked.map(String) : (checked as any)?.checked?.map?.(String) || [];
    setSelectedSatelliteIds(keys);
  }, []);

  // 卫星名称查找（从卫星树中构建）
  const satelliteNameLookup = useMemo(() => {
    const map = new Map<string, string>();
    const walk = (nodes: SatelliteGroupNode[]) => {
      nodes.forEach((node) => {
        map.set(node.value, node.label);
        if (node.children) walk(node.children);
      });
    };
    walk(satelliteGroups);
    Object.entries(satelliteIdNameMap).forEach(([key, val]) => {
      if (!map.has(key) && val.cnName) map.set(key, val.cnName);
    });
    return map;
  }, [satelliteGroups, satelliteIdNameMap]);

  // 加载参数包
  useEffect(() => {
    if (!open || selectedSatelliteLeafIds.length === 0) {
      if (open && selectedSatelliteLeafIds.length === 0) {
        setParamGroups([]);
      }
      return;
    }
    const load = async () => {
      setLoading(true);
      try {
        const data = await fetchParamGroups(selectedSatelliteLeafIds, true);
        setParamGroups(data);
        if (data.length > 0 && !activeTab) {
          setActiveTab(data[0].sysCode);
        }
      } catch (err) {
        console.error("[ParamSelectDialog] 加载参数包失败:", err);
      } finally {
        setLoading(false);
      }
    };
    load();
  }, [open, selectedSatelliteLeafIds]);

  // 当前 Tab 下的包列表
  const currentPackages = useMemo((): PackageItem[] => {
    const group = paramGroups.find((g) => g.sysCode === activeTab);
    if (!group) return [];
    return group.packageGroups.map((pkg) => ({
      label: pkg.pkgCode,
      pkgCode: pkg.pkgCode,
      paramList: pkg.paramList,
    }));
  }, [paramGroups, activeTab]);

  // 过滤后的包列表
  const filteredPackages = useMemo(() => {
    if (!pkgSearchText.trim()) return currentPackages;
    const kw = pkgSearchText.toLowerCase();
    return currentPackages.filter((p) => p.label.toLowerCase().includes(kw));
  }, [currentPackages, pkgSearchText]);

  // 当前查看包的参数列表
  const focusedPkgParams = useMemo(() => {
    if (!focusedPkgCode) return [];
    const pkg = currentPackages.find((p) => p.pkgCode === focusedPkgCode);
    return pkg?.paramList || [];
  }, [currentPackages, focusedPkgCode]);

  // 过滤后的参数列表
  const filteredParams = useMemo(() => {
    if (!paramSearchText.trim()) return focusedPkgParams;
    const kw = paramSearchText.toLowerCase();
    return focusedPkgParams.filter(
      (p) => p.pc.toLowerCase().includes(kw) || p.pn.toLowerCase().includes(kw),
    );
  }, [focusedPkgParams, paramSearchText]);

  // 快速找参数：跨分包全局搜索
  const quickSearchResults = useMemo(() => {
    if (!quickSearchText.trim()) return null;
    const kw = quickSearchText.toLowerCase();
    const results: { pkgCode: string; param: PackageParamGroup; paramKey: string }[] = [];
    for (const pkg of currentPackages) {
      for (const param of pkg.paramList) {
        if (param.pc.toLowerCase().includes(kw) || param.pn.toLowerCase().includes(kw)) {
          results.push({
            pkgCode: pkg.pkgCode,
            param,
            paramKey: `${activeTab}-${pkg.pkgCode}-${param.pc}`,
          });
        }
      }
    }
    return results;
  }, [quickSearchText, currentPackages, activeTab]);

  // 构建选中参数的行数据
  const buildRows = useCallback((): CustomParamRow[] => {
    const keySet = new Set(checkedKeys.map(String));
    const rows: CustomParamRow[] = [];

    for (const sysGroup of paramGroups) {
      for (const pkg of sysGroup.packageGroups) {
        const pkgKey = `${sysGroup.sysCode}-${pkg.pkgCode}`;
        for (const param of pkg.paramList) {
          const paramKey = `${sysGroup.sysCode}-${pkg.pkgCode}-${param.pc}`;
          if (keySet.has(sysGroup.sysCode) || keySet.has(pkgKey) || keySet.has(paramKey)) {
            for (const satId of selectedSatelliteLeafIds) {
              const satName = satelliteNameLookup.get(satId) || satId;
              rows.push({
                satelliteName: satName,
                satelliteId: satId,
                modelName: "",
                sourceLabel: pkg.pkgCode,
                paramName: param.pn,
                paramCode: param.pc,
                paramId: param.paramIdMap?.[satId] || `${satId}_${param.pc}`,
                currentValue: "",
                rawValue: "",
                unit: "",
                updateTime: "",
              });
            }
          }
        }
      }
    }
    return rows;
  }, [checkedKeys, paramGroups, selectedSatelliteLeafIds, satelliteNameLookup]);

  // 从选中构建保存分组的 paramIdMap
  const buildParamIdMap = useCallback((): Record<
    string,
    Record<string, string>
  > => {
    const paramIdMap: Record<string, Record<string, string>> = {};
    const keySet = new Set(checkedKeys.map(String));

    for (const sysGroup of paramGroups) {
      for (const pkg of sysGroup.packageGroups) {
        const pkgKey = `${sysGroup.sysCode}-${pkg.pkgCode}`;
        for (const param of pkg.paramList) {
          const paramKey = `${sysGroup.sysCode}-${pkg.pkgCode}-${param.pc}`;
          if (keySet.has(sysGroup.sysCode) || keySet.has(pkgKey) || keySet.has(paramKey)) {
            for (const satId of selectedSatelliteLeafIds) {
              if (!paramIdMap[satId]) paramIdMap[satId] = {};
              paramIdMap[satId][param.pn] =
                param.paramIdMap?.[satId] || `${satId}_${param.pc}`;
            }
          }
        }
      }
    }
    return paramIdMap;
  }, [checkedKeys, paramGroups, selectedSatelliteLeafIds]);

  // 已选参数数量
  const selectedParamCount = useMemo(() => {
    return new Set(checkedKeys.filter((k) => String(k).split("-").length === 3))
      .size;
  }, [checkedKeys]);

  // 全部可选参数总数
  const totalParamCount = useMemo(() => {
    let count = 0;
    for (const sysGroup of paramGroups) {
      for (const pkg of sysGroup.packageGroups) {
        count += pkg.paramList.length;
      }
    }
    return count;
  }, [paramGroups]);

  // 包的 checkbox 状态
  const getPackageCheckState = useCallback(
    (pkg: PackageItem) => {
      const total = pkg.paramList.length;
      if (total === 0) return { checked: false, indeterminate: false };
      const keySet = new Set(checkedKeys.map(String));
      let selected = 0;
      for (const param of pkg.paramList) {
        const paramKey = `${activeTab}-${pkg.pkgCode}-${param.pc}`;
        if (keySet.has(paramKey)) selected++;
      }
      return {
        checked: selected === total,
        indeterminate: selected > 0 && selected < total,
      };
    },
    [checkedKeys, activeTab],
  );

  // 切换包的全选/取消
  const togglePackageParams = useCallback(
    (pkg: PackageItem, selectAll: boolean) => {
      const keysToAdd: string[] = [];
      const keysToRemove: string[] = [];
      for (const param of pkg.paramList) {
        const paramKey = `${activeTab}-${pkg.pkgCode}-${param.pc}`;
        if (selectAll) {
          keysToAdd.push(paramKey);
        } else {
          keysToRemove.push(paramKey);
        }
      }

      setCheckedKeys((prev) => {
        const set = new Set(prev.map(String));
        if (selectAll) {
          keysToAdd.forEach((k) => set.add(k));
        } else {
          keysToRemove.forEach((k) => set.delete(k));
        }
        return Array.from(set);
      });
    },
    [activeTab],
  );

  // 点击包名查看参数
  const handleViewPackage = useCallback((pkg: PackageItem) => {
    setFocusedPkgCode(pkg.pkgCode);
    setParamSearchText("");
  }, []);

  // 参数 checkbox 变更
  const handleParamCheck = useCallback((paramKey: string, checked: boolean) => {
    setCheckedKeys((prev) => {
      const set = new Set(prev.map(String));
      if (checked) {
        set.add(paramKey);
      } else {
        set.delete(paramKey);
      }
      return Array.from(set);
    });
  }, []);

  // 保存分组
  const saveGroup = () => {
    if (!newGroupName.trim()) {
      message.warning("请输入分组名称");
      return;
    }
    if (selectedParamCount === 0) {
      message.warning("请至少选择一个参数");
      return;
    }

    const paramIdMap = buildParamIdMap();
    const existingIndex = savedGroups.findIndex((g) => g.name === newGroupName.trim());

    if (existingIndex >= 0) {
      // 覆盖已有分组
      const updated = [...savedGroups];
      updated[existingIndex] = {
        ...updated[existingIndex],
        satelliteIds: selectedSatelliteLeafIds,
        packageValue: focusedPkgCode || paramGroups[0]?.packageGroups[0]?.pkgCode || '',
        paramIdMap,
        createdAt: new Date().toISOString(),
      };
      setSavedGroups(updated);
      localStorage.setItem(STORAGE_KEY, JSON.stringify(updated));
      setNewGroupName('');
      message.success('分组已覆盖');
    } else {
      // 新增分组
      const group: SavedParamGroup = {
        id: Date.now().toString(),
        name: newGroupName.trim(),
        satelliteIds: selectedSatelliteLeafIds,
        packageValue: focusedPkgCode || paramGroups[0]?.packageGroups[0]?.pkgCode || '',
        paramIdMap,
        createdAt: new Date().toISOString(),
      };
      const updated = [...savedGroups, group];
      setSavedGroups(updated);
      localStorage.setItem(STORAGE_KEY, JSON.stringify(updated));
      setNewGroupName('');
      message.success('分组已保存');
    }
  };

  // 是否可以保存
  const canSaveGroup = useMemo(() => {
    return newGroupName.trim().length > 0 && selectedParamCount > 0;
  }, [newGroupName, selectedParamCount]);

  // 删除分组
  const deleteGroup = (groupId: string) => {
    const updated = savedGroups.filter((g) => g.id !== groupId);
    setSavedGroups(updated);
    localStorage.setItem(STORAGE_KEY, JSON.stringify(updated));
  };

  // 批量删除
  const batchDeleteGroups = () => {
    const updated = savedGroups.filter((g) => !selectedGroupIds.includes(g.id));
    setSavedGroups(updated);
    localStorage.setItem(STORAGE_KEY, JSON.stringify(updated));
    setSelectedGroupIds([]);
    message.success(`已删除 ${selectedGroupIds.length} 个分组`);
  };

  // 加载分组
  const loadGroup = (group: SavedParamGroup) => {
    // 同步卫星选择（会触发 paramGroups 重新加载）
    setSelectedSatelliteIds(group.satelliteIds);
    // 保存待恢复的分组，等 paramGroups 加载完成后恢复参数勾选
    pendingRestoreGroupRef.current = group;
    // 尝试立即匹配（如果当前 paramGroups 已包含所需数据）
    restoreParamsFromGroup(group);
  };

  // 从分组恢复参数勾选
  const restoreParamsFromGroup = useCallback((group: SavedParamGroup) => {
    const keys: Key[] = [];
    for (const sysGroup of paramGroups) {
      for (const pkg of sysGroup.packageGroups) {
        for (const param of pkg.paramList) {
          for (const satId of group.satelliteIds) {
            const savedId = group.paramIdMap?.[satId]?.[param.pn];
            if (savedId) {
              keys.push(`${sysGroup.sysCode}-${pkg.pkgCode}-${param.pc}`);
              break;
            }
          }
        }
      }
    }
    if (keys.length > 0) {
      setCheckedKeys(keys);
      pendingRestoreGroupRef.current = null;
      message.success(`已加载分组 "${group.name}"`);
    }
  }, [paramGroups]);

  // 当 paramGroups 更新后，检查是否有待恢复的分组
  useEffect(() => {
    const pending = pendingRestoreGroupRef.current;
    if (pending && paramGroups.length > 0) {
      restoreParamsFromGroup(pending);
    }
  }, [paramGroups, restoreParamsFromGroup]);

  // 导出单个分组
  const exportGroup = (group: SavedParamGroup) => {
    const blob = new Blob([JSON.stringify([group], null, 2)], {
      type: "application/json",
    });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `param_group_${group.name}.json`;
    a.click();
    URL.revokeObjectURL(url);
  };

  // 批量导出
  const batchExportGroups = () => {
    const groups = savedGroups.filter((g) => selectedGroupIds.includes(g.id));
    const blob = new Blob([JSON.stringify(groups, null, 2)], {
      type: "application/json",
    });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = "custom_param_groups.json";
    a.click();
    URL.revokeObjectURL(url);
  };

  // 导入分组
  const importGroups = () => {
    importInputRef.current?.click();
  };

  const handleImportFile = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;
    try {
      const text = await file.text();
      const imported = JSON.parse(text) as SavedParamGroup[];
      const updated = [...savedGroups, ...imported];
      setSavedGroups(updated);
      localStorage.setItem(STORAGE_KEY, JSON.stringify(updated));
      message.success(`导入 ${imported.length} 个分组`);
    } catch {
      message.error("导入失败，请检查文件格式");
    }
    // 重置 input 以允许重复导入同一文件
    if (importInputRef.current) importInputRef.current.value = "";
  };

  // 过滤后的分组列表
  const filteredGroups = useMemo(() => {
    if (!groupSearchText.trim()) return savedGroups;
    const kw = groupSearchText.toLowerCase();
    return savedGroups.filter((g) => g.name.toLowerCase().includes(kw));
  }, [savedGroups, groupSearchText]);

  // 构建当前选择的树形结构
  const selectedTreeData = useMemo((): DataNode[] => {
    const keySet = new Set(checkedKeys.map(String));
    const tree: DataNode[] = [];

    for (const sysGroup of paramGroups) {
      const sysKey = sysGroup.sysCode;
      const sysChildren: DataNode[] = [];

      for (const pkg of sysGroup.packageGroups) {
        const pkgKey = `${sysKey}-${pkg.pkgCode}`;
        const pkgChildren: DataNode[] = [];

        for (const param of pkg.paramList) {
          const paramKey = `${sysKey}-${pkg.pkgCode}-${param.pc}`;
          if (keySet.has(paramKey)) {
            pkgChildren.push({
              title: `${param.pc} (${param.pn})`,
              key: paramKey,
              isLeaf: true,
            });
          }
        }

        if (pkgChildren.length > 0 || keySet.has(pkgKey)) {
          sysChildren.push({
            title: `${pkg.pkgCode} (${pkgChildren.length})`,
            key: pkgKey,
            children: pkgChildren.length > 0 ? pkgChildren : undefined,
          });
        }
      }

      if (sysChildren.length > 0 || keySet.has(sysKey)) {
        tree.push({
          title: sysGroup.sysCode,
          key: sysKey,
          children: sysChildren.length > 0 ? sysChildren : undefined,
        });
      }
    }

    return tree;
  }, [checkedKeys, paramGroups]);

  // 移除选中的参数
  const removeSelectedParams = () => {
    setCheckedKeys([]);
  };

  const handleApply = () => {
    const rows = buildRows();
    if (rows.length === 0) {
      message.warning("请至少选择一个参数");
      return;
    }
    const paramIds = [...new Set(rows.map((r) => r.paramId))];
    onApply({
      rows,
      satelliteCount: selectedSatelliteLeafIds.length,
      paramCount: paramIds.length,
    });
    onClose();
  };

  return (
    <>
      <Modal
      title={null}
      open={open}
      onCancel={onClose}
      onOk={handleApply}
      okText="确定"
      cancelText="取消"
      width="90vw"
      style={{ top: 20 }}
      closable={false}
      styles={{ body: { height: 'calc(80vh - 120px)', padding: 0, display: 'flex', flexDirection: 'column' } }}
    >
      <input
        ref={importInputRef}
        type="file"
        accept=".json"
        style={{ display: "none" }}
        onChange={handleImportFile}
      />
      {/* 自定义头部栏 — 对齐参考项目 BaseDialog 的 header */}
      <div style={{
        display: 'flex',
        alignItems: 'flex-start',
        justifyContent: 'space-between',
        padding: '12px 16px',
        background: '#fafafa',
        borderBottom: '1px solid #f0f0f0',
        flex: 'none',
      }}>
        <div style={{ flex: 1, minWidth: 0 }}>
          <div style={{ fontSize: 16, fontWeight: 600, color: '#1f1f1f', marginBottom: 4 }}>
            参数选择与配置管理
          </div>
          <div style={{ fontSize: 13, color: '#8c8c8c' }}>
            选择自定义监视参数，并复用已有参数分组
          </div>
        </div>
        <Space size={8} style={{ flex: 'none', marginLeft: 16 }}>
          <Button size="small" icon={<SettingOutlined />} onClick={() => setGroupDrawerVisible(true)}>
            参数配置
          </Button>
          <Button type="text" size="small" icon={<CloseOutlined />} onClick={onClose} />
        </Space>
      </div>
      <div style={{ flex: 1, display: 'flex', gap: 8, padding: 12, minHeight: 0 }}>
        {/* 中栏：参数选择 */}
        <div style={{ flex: 1, display: 'flex', flexDirection: 'column', border: '1px solid #f0f0f0', borderRadius: 6, padding: 8, background: '#fafafa' }}>
          <div style={{ marginBottom: 8, display: 'flex', alignItems: 'baseline', justifyContent: 'space-between' }}>
            <div>
              <span style={{ fontWeight: 600, fontSize: 14 }}>遥测参数</span>
              <span style={{ fontSize: 12, color: '#8c8c8c', marginLeft: 8 }}>先选卫星后可直接搜索参数，也可按遥测包精确筛选</span>
            </div>
            <span style={{ fontSize: 12, color: '#8c8c8c', flex: 'none', marginLeft: 8 }}>
              {selectedParamCount} / {totalParamCount}
            </span>
          </div>
          <div style={{ marginBottom: 8 }}>
            <Input
              size="small"
              placeholder="输入参数名称或编码快速查找"
              prefix={<SearchOutlined />}
              value={quickSearchText}
              onChange={(e) => setQuickSearchText(e.target.value)}
              allowClear
            />
            <div style={{ fontSize: 12, color: '#8c8c8c', marginTop: 4 }}>
              {quickSearchResults
                ? `找到 ${quickSearchResults.length} 个匹配参数，点击结果即可加入或取消`
                : `已加载 ${totalParamCount} 个可选参数，点击结果即可加入或取消`}
            </div>
          </div>
          {quickSearchResults ? (
            /* 快速找参数结果：跨分包展示 */
            <div style={{ flex: 1, overflow: 'auto', border: '1px solid #f0f0f0', borderRadius: 4, background: '#fff' }}>
              {quickSearchResults.length === 0 ? (
                <Empty description="未找到匹配参数" image={Empty.PRESENTED_IMAGE_SIMPLE} style={{ marginTop: 40 }} />
              ) : (
                <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13 }}>
                  <thead>
                    <tr style={{ background: '#fafafa', position: 'sticky', top: 0 }}>
                      <th style={{ width: 40, padding: '6px 8px', textAlign: 'center', borderBottom: '1px solid #f0f0f0' }}></th>
                      <th style={{ padding: '6px 8px', textAlign: 'left', borderBottom: '1px solid #f0f0f0' }}>参数编码</th>
                      <th style={{ padding: '6px 8px', textAlign: 'left', borderBottom: '1px solid #f0f0f0' }}>参数名称</th>
                      <th style={{ padding: '6px 8px', textAlign: 'left', borderBottom: '1px solid #f0f0f0' }}>所属分包</th>
                    </tr>
                  </thead>
                  <tbody>
                    {quickSearchResults.map(({ pkgCode, param, paramKey }) => {
                      const isChecked = checkedKeys.map(String).includes(paramKey);
                      return (
                        <tr
                          key={paramKey}
                          style={{ cursor: 'pointer' }}
                          onClick={() => handleParamCheck(paramKey, !isChecked)}
                        >
                          <td style={{ textAlign: 'center', padding: '4px 8px', borderBottom: '1px solid #f0f0f0' }}>
                            <Checkbox checked={isChecked} />
                          </td>
                          <td style={{ padding: '4px 8px', borderBottom: '1px solid #f0f0f0' }}>{param.pc}</td>
                          <td style={{ padding: '4px 8px', borderBottom: '1px solid #f0f0f0' }}>{param.pn}</td>
                          <td style={{ padding: '4px 8px', borderBottom: '1px solid #f0f0f0', color: '#8c8c8c' }}>{pkgCode}</td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              )}
            </div>
          ) : (
          <div style={{ flex: 1, display: 'flex', gap: 8, minHeight: 0 }}>
            {/* 卫星树 */}
            <div style={{ flex: 3, border: '1px solid #f0f0f0', borderRadius: 4, background: '#fff', display: 'flex', flexDirection: 'column', minWidth: 0 }}>
              <div style={{ padding: 8, borderBottom: '1px solid #f0f0f0' }}>
                <Input
                  size="small"
                  placeholder="请输入卫星搜索"
                  value={satelliteSearchText}
                  onChange={(e) => setSatelliteSearchText(e.target.value)}
                  allowClear
                />
              </div>
              <div style={{ flex: 1, overflow: 'auto', padding: 4 }}>
                {filteredSatelliteTree.length === 0 ? (
                  <Empty description="暂无卫星数据" image={Empty.PRESENTED_IMAGE_SIMPLE} style={{ marginTop: 20 }} />
                ) : (
                  <Tree
                    checkable
                    checkStrictly
                    treeData={filteredSatelliteTree}
                    checkedKeys={selectedSatelliteIds}
                    onCheck={handleSatelliteCheck}
                    defaultExpandAll
                  />
                )}
              </div>
            </div>

            {/* 数据源包 */}
            <div style={{ flex: 4, border: '1px solid #f0f0f0', borderRadius: 4, background: '#fff', display: 'flex', flexDirection: 'column', minWidth: 0 }}>
              <div style={{ padding: 8, borderBottom: '1px solid #f0f0f0' }}>
                <Input
                  size="small"
                  placeholder="搜索包名"
                  value={pkgSearchText}
                  onChange={(e) => setPkgSearchText(e.target.value)}
                  allowClear
                />
              </div>
              <Tabs
                size="small"
                activeKey={activeTab}
                onChange={setActiveTab}
                style={{ flex: 'none' }}
                items={paramGroups.map((g) => ({
                  key: g.sysCode,
                  label: g.sysCode,
                  children: null,
                }))}
              />
              <div style={{ flex: 1, overflow: "auto", padding: "0 4px" }}>
                {filteredPackages.map((pkg) => {
                  const { checked, indeterminate } = getPackageCheckState(pkg);
                  const isFocused = focusedPkgCode === pkg.pkgCode;
                  return (
                    <div
                      key={pkg.pkgCode}
                      style={{
                        display: "flex",
                        alignItems: "center",
                        gap: 6,
                        padding: "4px 8px",
                        cursor: "pointer",
                        borderRadius: 4,
                        background: isFocused ? "#e6f7ff" : undefined,
                        borderRight: isFocused
                          ? "2px solid #1890ff"
                          : "2px solid transparent",
                      }}
                    >
                      <Checkbox
                        checked={checked}
                        indeterminate={indeterminate}
                        onChange={(e) => {
                          e.stopPropagation();
                          togglePackageParams(pkg, !checked);
                        }}
                      />
                      <span
                        style={{
                          flex: 1,
                          overflow: "hidden",
                          textOverflow: "ellipsis",
                          whiteSpace: "nowrap",
                        }}
                        onClick={() => handleViewPackage(pkg)}
                      >
                        {pkg.label}
                      </span>
                    </div>
                  );
                })}
                {filteredPackages.length === 0 && (
                  <Empty
                    description="暂无匹配包"
                    image={Empty.PRESENTED_IMAGE_SIMPLE}
                  />
                )}
              </div>
            </div>

            {/* 参数表 */}
            <div style={{ flex: 6, border: '1px solid #f0f0f0', borderRadius: 4, background: '#fff', display: 'flex', flexDirection: 'column', minWidth: 0 }}>
              <div style={{ padding: 8, borderBottom: '1px solid #f0f0f0' }}>
                <Input
                  size="small"
                  placeholder="请输入参数搜索"
                  prefix={<SearchOutlined />}
                  value={paramSearchText}
                  onChange={(e) => setParamSearchText(e.target.value)}
                  allowClear
                />
              </div>
              <div style={{ flex: 1, overflow: "auto" }}>
                {filteredParams.length === 0 ? (
                  <Empty
                    description={
                      focusedPkgCode ? "暂无参数" : "请先点击左侧包名"
                    }
                    image={Empty.PRESENTED_IMAGE_SIMPLE}
                    style={{ marginTop: 40 }}
                  />
                ) : (
                  <table
                    style={{
                      width: "100%",
                      borderCollapse: "collapse",
                      fontSize: 13,
                    }}
                  >
                    <thead>
                      <tr
                        style={{
                          background: "#fafafa",
                          position: "sticky",
                          top: 0,
                        }}
                      >
                        <th
                          style={{
                            width: 40,
                            padding: "6px 8px",
                            textAlign: "center",
                            borderBottom: "1px solid #f0f0f0",
                          }}
                        ></th>
                        <th
                          style={{
                            padding: "6px 8px",
                            textAlign: "left",
                            borderBottom: "1px solid #f0f0f0",
                          }}
                        >
                          参数编码
                        </th>
                        <th
                          style={{
                            padding: "6px 8px",
                            textAlign: "left",
                            borderBottom: "1px solid #f0f0f0",
                          }}
                        >
                          参数名称
                        </th>
                      </tr>
                    </thead>
                    <tbody>
                      {filteredParams.map((param) => {
                        const paramKey = `${activeTab}-${focusedPkgCode}-${param.pc}`;
                        const isChecked = checkedKeys
                          .map(String)
                          .includes(paramKey);
                        return (
                          <tr
                            key={paramKey}
                            style={{ cursor: "pointer" }}
                            onClick={() =>
                              handleParamCheck(paramKey, !isChecked)
                            }
                          >
                            <td
                              style={{
                                textAlign: "center",
                                padding: "4px 8px",
                                borderBottom: "1px solid #f0f0f0",
                              }}
                            >
                              <Checkbox checked={isChecked} />
                            </td>
                            <td
                              style={{
                                padding: "4px 8px",
                                borderBottom: "1px solid #f0f0f0",
                              }}
                            >
                              {param.pc}
                            </td>
                            <td
                              style={{
                                padding: "4px 8px",
                                borderBottom: "1px solid #f0f0f0",
                              }}
                            >
                              {param.pn}
                            </td>
                          </tr>
                        );
                      })}
                    </tbody>
                  </table>
                )}
              </div>
            </div>
          </div>
          )}
        </div>

        {/* 右栏：当前选择的参数 */}
        <div style={{ width: 450, display: 'flex', flexDirection: 'column', border: '1px solid #f0f0f0', borderRadius: 6, padding: 8, background: '#fafafa' }}>
          <div style={{ fontWeight: 600, marginBottom: 2, display: 'flex', alignItems: 'center', gap: 8 }}>
            <span>已选参数</span>
            {selectedParamCount > 0 && <Tag color="blue">{selectedParamCount}</Tag>}
          </div>
          <div style={{ fontSize: 12, color: '#8c8c8c', marginBottom: 8 }}>按卫星与遥测包自动归类展示</div>
          <div style={{ display: 'flex', gap: 8, marginBottom: 8 }}>
            <Input
              size="small"
              placeholder="请输入分组名称"
              value={newGroupName}
              onChange={(e) => setNewGroupName(e.target.value)}
              maxLength={30}
              showCount
            />
            <Button
              size="small"
              type="primary"
              icon={<SaveOutlined />}
              disabled={!canSaveGroup}
              onClick={saveGroup}
            >
              新增参数配置
            </Button>
          </div>
          <div style={{ flex: 1, overflow: 'auto', border: '1px solid #f0f0f0', borderRadius: 4, background: '#fff', padding: 4 }}>
            {selectedTreeData.length === 0 ? (
              <Empty
                description="暂无选择"
                image={Empty.PRESENTED_IMAGE_SIMPLE}
                style={{ marginTop: 40 }}
              />
            ) : (
              <Tree
                treeData={selectedTreeData}
                defaultExpandAll
                selectable={false}
              />
            )}
          </div>
          <div style={{ borderTop: '1px solid #f0f0f0', paddingTop: 8, marginTop: 8, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
            <span style={{ fontSize: 12, color: '#8c8c8c' }}>
              {selectedParamCount} 个参数，{selectedSatelliteLeafIds.length} 颗卫星
            </span>
            <Button size="small" type="link" danger onClick={removeSelectedParams}>清空</Button>
          </div>
        </div>
      </div>
    </Modal>

      <Drawer
        title={
          <span>已有分组 <Tag>{savedGroups.length}</Tag></span>
        }
        open={groupDrawerVisible}
        onClose={() => setGroupDrawerVisible(false)}
        width={420}
        styles={{ body: { padding: 12 } }}
      >
        <div style={{ display: 'flex', flexDirection: 'column', height: '100%' }}>
          <div style={{ display: 'flex', justifyContent: 'flex-end', marginBottom: 8 }}>
            <Space size={4}>
              {selectedGroupIds.length > 0 && (
                <Button size="small" onClick={batchExportGroups}>批量导出</Button>
              )}
              <Button size="small" icon={<ImportOutlined />} onClick={importGroups}>导入分组</Button>
            </Space>
          </div>
          <Input
            size="small"
            placeholder="请输入分组名称搜索"
            prefix={<SearchOutlined />}
            value={groupSearchText}
            onChange={(e) => setGroupSearchText(e.target.value)}
            allowClear
            style={{ marginBottom: 8 }}
          />
          <div style={{ flex: 1, overflow: 'auto' }}>
            {filteredGroups.length === 0 ? (
              <Empty description="暂无分组" image={Empty.PRESENTED_IMAGE_SIMPLE} />
            ) : (
              <List
                size="small"
                dataSource={filteredGroups}
                renderItem={(group) => {
                  const paramCount = new Set(
                    Object.values(group.paramIdMap || {}).flatMap((m) => Object.keys(m || {})),
                  ).size;
                  const isSelected = selectedGroupIds.includes(group.id);
                  return (
                    <List.Item
                      style={{
                        cursor: 'pointer',
                        background: isSelected ? '#e6f7ff' : undefined,
                        padding: '6px 8px',
                        borderRadius: 4,
                      }}
                      onClick={() => {
                        setSelectedGroupIds((prev) =>
                          prev.includes(group.id)
                            ? prev.filter((id) => id !== group.id)
                            : [...prev, group.id],
                        );
                      }}
                      actions={[
                        <Button key="load" size="small" type="link" onClick={(e) => { e.stopPropagation(); loadGroup(group); }}>加载</Button>,
                        <Button key="export" size="small" type="link" icon={<ExportOutlined />} onClick={(e) => { e.stopPropagation(); exportGroup(group); }} />,
                        <Popconfirm key="del" title="确认删除该分组吗？" onConfirm={() => deleteGroup(group.id)}>
                          <Button size="small" type="link" danger icon={<DeleteOutlined />} onClick={(e) => e.stopPropagation()} />
                        </Popconfirm>,
                      ]}
                    >
                      <List.Item.Meta
                        title={<span style={{ fontSize: 13 }}>{group.name}</span>}
                        description={<span style={{ fontSize: 12, color: '#999' }}>卫星 {group.satelliteIds.length} / 参数 {paramCount}</span>}
                      />
                    </List.Item>
                  );
                }}
              />
            )}
          </div>
          {selectedGroupIds.length > 0 && (
            <div style={{ borderTop: '1px solid #f0f0f0', paddingTop: 8, marginTop: 8, textAlign: 'right' }}>
              <Popconfirm title={`确认删除 ${selectedGroupIds.length} 个分组?`} onConfirm={batchDeleteGroups}>
                <Button size="small" danger>批量删除 ({selectedGroupIds.length})</Button>
              </Popconfirm>
            </div>
          )}
        </div>
      </Drawer>
    </>
  );
};

export default ParamSelectDialog;
