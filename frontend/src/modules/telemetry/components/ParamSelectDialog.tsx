import {
  Modal,
  Tree,
  Input,
  Button,
  Space,
  List,
  Tag,
  Empty,
  message,
  Select,
  Tabs,
  Checkbox,
  Popconfirm,
} from "antd";
import {
  SaveOutlined,
  ExportOutlined,
  ImportOutlined,
  DeleteOutlined,
  SearchOutlined,
} from "@ant-design/icons";
import {
  useState,
  useEffect,
  useCallback,
  useMemo,
  useRef,
  type Key,
} from "react";
import type { DataNode } from "antd/es/tree";
import { fetchParamGroups } from "../api";
import type {
  ParamGroupRes,
  SavedParamGroup,
  CustomParamRow,
  PackageParamGroup,
} from "../types";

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
}) => {
  const [paramGroups, setParamGroups] = useState<ParamGroupRes[]>([]);
  const [loading, setLoading] = useState(false);
  const [checkedKeys, setCheckedKeys] = useState<Key[]>([]);
  const [savedGroups, setSavedGroups] = useState<SavedParamGroup[]>([]);
  const [newGroupName, setNewGroupName] = useState("");
  const [searchText, setSearchText] = useState("");
  const [groupSearchText, setGroupSearchText] = useState("");
  const [activeTab, setActiveTab] = useState("");
  const [focusedPkgCode, setFocusedPkgCode] = useState("");
  const [pkgSearchText, setPkgSearchText] = useState("");
  const [paramSearchText, setParamSearchText] = useState("");
  const [selectedGroupIds, setSelectedGroupIds] = useState<string[]>([]);
  const importInputRef = useRef<HTMLInputElement>(null);

  // 加载保存的分组
  useEffect(() => {
    try {
      const stored = localStorage.getItem(STORAGE_KEY);
      if (stored) setSavedGroups(JSON.parse(stored));
    } catch {}
  }, []);

  // 加载参数包
  useEffect(() => {
    if (!open || satelliteIds.length === 0) return;
    const load = async () => {
      setLoading(true);
      try {
        const data = await fetchParamGroups(satelliteIds, true);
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
  }, [open, satelliteIds]);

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

  // 构建卫星树形数据
  const satelliteTreeData = useMemo((): DataNode[] => {
    // 使用 satelliteIdNameMap 构建简单列表
    return satelliteIds.map((satId) => ({
      title: satelliteIdNameMap[satId]?.cnName || satId,
      key: `sat_${satId}`,
    }));
  }, [satelliteIds, satelliteIdNameMap]);

  // 构建参数树形数据（用于左侧树视图）
  const treeData: DataNode[] = paramGroups.map((sysGroup) => ({
    title: sysGroup.sysCode,
    key: sysGroup.sysCode,
    children: sysGroup.packageGroups.map((pkg) => ({
      title: pkg.pkgCode,
      key: `${sysGroup.sysCode}-${pkg.pkgCode}`,
      children: pkg.paramList.map((param) => ({
        title: `${param.pc} (${param.pn})`,
        key: `${sysGroup.sysCode}-${pkg.pkgCode}-${param.pc}`,
      })),
    })),
  }));

  // 过滤树形数据
  const filteredTreeData = useMemo(() => {
    if (!searchText.trim()) return treeData;
    const kw = searchText.toLowerCase();
    return treeData
      .map((sys) => {
        const children = (sys.children as DataNode[])
          ?.map((pkg) => {
            const pkgChildren = (pkg.children as DataNode[])?.filter((p) =>
              String(p.title).toLowerCase().includes(kw),
            );
            return pkgChildren && pkgChildren.length > 0
              ? { ...pkg, children: pkgChildren }
              : null;
          })
          .filter(Boolean) as DataNode[];
        return children && children.length > 0 ? { ...sys, children } : null;
      })
      .filter(Boolean) as DataNode[];
  }, [treeData, searchText]);

  // 构建选中参数的行数据
  const buildRows = useCallback((): CustomParamRow[] => {
    const keySet = new Set(checkedKeys.map(String));
    const rows: CustomParamRow[] = [];

    for (const sysGroup of paramGroups) {
      for (const pkg of sysGroup.packageGroups) {
        const pkgKey = `${sysGroup.sysCode}-${pkg.pkgCode}`;
        for (const param of pkg.paramList) {
          const paramKey = `${sysGroup.sysCode}-${pkg.pkgCode}-${param.pc}`;
          if (
            keySet.has(sysGroup.sysCode) ||
            keySet.has(pkgKey) ||
            keySet.has(paramKey)
          ) {
            for (const satId of satelliteIds) {
              const satName = satelliteIdNameMap[satId]?.cnName || satId;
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
  }, [checkedKeys, paramGroups, satelliteIds, satelliteIdNameMap]);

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
          if (
            keySet.has(sysGroup.sysCode) ||
            keySet.has(pkgKey) ||
            keySet.has(paramKey)
          ) {
            for (const satId of satelliteIds) {
              if (!paramIdMap[satId]) paramIdMap[satId] = {};
              paramIdMap[satId][param.pn] =
                param.paramIdMap?.[satId] || `${satId}_${param.pc}`;
            }
          }
        }
      }
    }
    return paramIdMap;
  }, [checkedKeys, paramGroups, satelliteIds]);

  // 已选参数数量
  const selectedParamCount = useMemo(() => {
    return new Set(checkedKeys.filter((k) => String(k).split("-").length === 3))
      .size;
  }, [checkedKeys]);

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
    const group: SavedParamGroup = {
      id: Date.now().toString(),
      name: newGroupName.trim(),
      satelliteIds,
      packageValue:
        focusedPkgCode || paramGroups[0]?.packageGroups[0]?.pkgCode || "",
      paramIdMap,
      createdAt: new Date().toISOString(),
    };

    const updated = [...savedGroups, group];
    setSavedGroups(updated);
    localStorage.setItem(STORAGE_KEY, JSON.stringify(updated));
    setNewGroupName("");
    message.success("分组已保存");
  };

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
    setCheckedKeys(keys);
    message.success(`已加载分组 "${group.name}"`);
  };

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
      satelliteCount: satelliteIds.length,
      paramCount: paramIds.length,
    });
    onClose();
  };

  return (
    <Modal
      title="参数选择"
      open={open}
      onCancel={onClose}
      onOk={handleApply}
      okText="应用"
      cancelText="取消"
      width="90vw"
      style={{ top: 20 }}
      styles={{ body: { height: "calc(80vh - 120px)", padding: 12 } }}
    >
      <input
        ref={importInputRef}
        type="file"
        accept=".json"
        style={{ display: "none" }}
        onChange={handleImportFile}
      />
      <div style={{ display: "flex", height: "100%", gap: 8 }}>
        {/* 左栏：已保存分组 */}
        <div
          style={{
            width: 280,
            display: "flex",
            flexDirection: "column",
            border: "1px solid #f0f0f0",
            borderRadius: 6,
            padding: 8,
            background: "#fafafa",
          }}
        >
          <div
            style={{
              display: "flex",
              justifyContent: "space-between",
              alignItems: "center",
              marginBottom: 8,
            }}
          >
            <span style={{ fontWeight: 600 }}>
              已有分组 <Tag>{savedGroups.length}</Tag>
            </span>
            <Space size={4}>
              {selectedGroupIds.length > 0 && (
                <Button size="small" onClick={batchExportGroups}>
                  批量导出
                </Button>
              )}
              <Button
                size="small"
                icon={<ImportOutlined />}
                onClick={importGroups}
              >
                导入
              </Button>
            </Space>
          </div>
          <Input
            size="small"
            placeholder="搜索分组名称"
            prefix={<SearchOutlined />}
            value={groupSearchText}
            onChange={(e) => setGroupSearchText(e.target.value)}
            allowClear
            style={{ marginBottom: 8 }}
          />
          <div style={{ flex: 1, overflow: "auto" }}>
            {filteredGroups.length === 0 ? (
              <Empty
                description="暂无分组"
                image={Empty.PRESENTED_IMAGE_SIMPLE}
              />
            ) : (
              <List
                size="small"
                dataSource={filteredGroups}
                renderItem={(group) => {
                  const paramCount = new Set(
                    Object.values(group.paramIdMap || {}).flatMap((m) =>
                      Object.keys(m || {}),
                    ),
                  ).size;
                  const isSelected = selectedGroupIds.includes(group.id);
                  return (
                    <List.Item
                      style={{
                        cursor: "pointer",
                        background: isSelected ? "#e6f7ff" : undefined,
                        padding: "6px 8px",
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
                        <Button
                          key="load"
                          size="small"
                          type="link"
                          onClick={(e) => {
                            e.stopPropagation();
                            loadGroup(group);
                          }}
                        >
                          加载
                        </Button>,
                        <Button
                          key="export"
                          size="small"
                          type="link"
                          icon={<ExportOutlined />}
                          onClick={(e) => {
                            e.stopPropagation();
                            exportGroup(group);
                          }}
                        />,
                        <Popconfirm
                          key="del"
                          title="确认删除?"
                          onConfirm={() => deleteGroup(group.id)}
                        >
                          <Button
                            size="small"
                            type="link"
                            danger
                            icon={<DeleteOutlined />}
                            onClick={(e) => e.stopPropagation()}
                          />
                        </Popconfirm>,
                      ]}
                    >
                      <List.Item.Meta
                        title={
                          <span style={{ fontSize: 13 }}>{group.name}</span>
                        }
                        description={
                          <Space size={4}>
                            <Tag>卫星 {group.satelliteIds.length}</Tag>
                            <Tag>参数 {paramCount}</Tag>
                          </Space>
                        }
                      />
                    </List.Item>
                  );
                }}
              />
            )}
          </div>
          {selectedGroupIds.length > 0 && (
            <div
              style={{
                borderTop: "1px solid #f0f0f0",
                paddingTop: 8,
                marginTop: 8,
                textAlign: "right",
              }}
            >
              <Popconfirm
                title={`确认删除 ${selectedGroupIds.length} 个分组?`}
                onConfirm={batchDeleteGroups}
              >
                <Button size="small" danger>
                  批量删除 ({selectedGroupIds.length})
                </Button>
              </Popconfirm>
            </div>
          )}
        </div>

        {/* 中栏：参数选择 */}
        <div
          style={{
            flex: 1,
            display: "flex",
            flexDirection: "column",
            border: "1px solid #f0f0f0",
            borderRadius: 6,
            padding: 8,
            background: "#fafafa",
          }}
        >
          <div style={{ fontWeight: 600, marginBottom: 8 }}>参数选择</div>
          <div style={{ flex: 1, display: "flex", gap: 8, minHeight: 0 }}>
            {/* 卫星树 */}
            <div
              style={{
                width: 160,
                border: "1px solid #f0f0f0",
                borderRadius: 4,
                background: "#fff",
                display: "flex",
                flexDirection: "column",
              }}
            >
              <div style={{ padding: 8, borderBottom: "1px solid #f0f0f0" }}>
                <Input size="small" placeholder="搜索卫星" allowClear />
              </div>
              <div style={{ flex: 1, overflow: "auto", padding: 4 }}>
                <Tree
                  checkable
                  treeData={satelliteTreeData}
                  defaultExpandAll
                  height={300}
                />
              </div>
            </div>

            {/* 数据源包 */}
            <div
              style={{
                width: 200,
                border: "1px solid #f0f0f0",
                borderRadius: 4,
                background: "#fff",
                display: "flex",
                flexDirection: "column",
              }}
            >
              <div style={{ padding: 8, borderBottom: "1px solid #f0f0f0" }}>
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
                style={{ flex: 1, display: "flex", flexDirection: "column" }}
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
            <div
              style={{
                flex: 1,
                border: "1px solid #f0f0f0",
                borderRadius: 4,
                background: "#fff",
                display: "flex",
                flexDirection: "column",
              }}
            >
              <div style={{ padding: 8, borderBottom: "1px solid #f0f0f0" }}>
                <Input
                  size="small"
                  placeholder="搜索参数编码/名称"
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
        </div>

        {/* 右栏：当前选择 */}
        <div
          style={{
            width: 300,
            display: "flex",
            flexDirection: "column",
            border: "1px solid #f0f0f0",
            borderRadius: 6,
            padding: 8,
            background: "#fafafa",
          }}
        >
          <div style={{ fontWeight: 600, marginBottom: 8 }}>当前选择</div>
          <div style={{ display: "flex", gap: 8, marginBottom: 8 }}>
            <Input
              size="small"
              placeholder="分组名称"
              value={newGroupName}
              onChange={(e) => setNewGroupName(e.target.value)}
              maxLength={30}
              showCount
            />
            <Button
              size="small"
              type="primary"
              icon={<SaveOutlined />}
              onClick={saveGroup}
            >
              保存
            </Button>
          </div>
          <div style={{ display: "flex", gap: 8, marginBottom: 8 }}>
            <Tag>卫星: {satelliteIds.length}</Tag>
            <Tag>参数: {selectedParamCount}</Tag>
          </div>
          <div
            style={{
              flex: 1,
              overflow: "auto",
              border: "1px solid #f0f0f0",
              borderRadius: 4,
              background: "#fff",
              padding: 4,
            }}
          >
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
                height={300}
                selectable={false}
              />
            )}
          </div>
          <div
            style={{
              borderTop: "1px solid #f0f0f0",
              paddingTop: 8,
              marginTop: 8,
              display: "flex",
              justifyContent: "space-between",
            }}
          >
            <Button size="small" danger onClick={removeSelectedParams}>
              清空选择
            </Button>
            <Button
              size="small"
              onClick={() => {
                setSearchText("");
                setPkgSearchText("");
                setParamSearchText("");
              }}
            >
              重置搜索
            </Button>
          </div>
        </div>
      </div>
    </Modal>
  );
};

export default ParamSelectDialog;
