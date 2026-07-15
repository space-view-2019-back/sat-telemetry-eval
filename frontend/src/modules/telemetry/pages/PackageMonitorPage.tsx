import { List, Splitter, Empty, Spin, Tabs, InputNumber, Select, Button, Space } from "antd";
import { useEffect, useState, useMemo } from "react";
import { pinyin } from "pinyin-pro";
import { useSatelliteStore } from "@/modules/satellite/store";
import SatelliteCascader from "@/modules/satellite/components/SatelliteCascader";
import PackageSearch from "../components/PackageSearch";
import SubpackageParamTable from "../components/SubpackageParamTable";
import { useSubpackageWebSocket } from "../hooks/useSubpackageWebSocket";
import { fetchParamGroups } from "../api";
import { splitPkgDataRows } from "../utils";
import type { ParamGroupRes, PackageGroup, SubpackageData, ShowType, FrameRow } from "../types";
import { useTelemetryStore } from "../store";
import styles from "./PackageMonitorPage.module.css";

/** 需要展示的元数据字段（按固定顺序） */
const METADATA_FIELDS: Array<{ key: string; label: string; fromHead?: boolean }> = [
  { key: 'starCode', label: '卫星编码' },
  { key: 'tmPkgId', label: '参数包ID' },
  { key: 'tmPkgCode', label: '参数包编码' },
  { key: 'tmPkgFlag', label: '包标识' },
  { key: 'gatherTime', label: '采集时间' },
  { key: 'version', label: '版本号', fromHead: true },
  { key: 'splitFlag', label: '分段标识', fromHead: true },
  { key: 'packageLength', label: '包长度', fromHead: true },
];

/** 从 rawObj 按固定顺序提取元数据 */
function extractMetadata(rawObj: Record<string, unknown>): Array<{ label: string; value: string }> {
  // 解析包头数据
  let headData: Record<string, unknown> = {};
  if (typeof rawObj.tmPkgHeadData === 'string') {
    try { headData = JSON.parse(rawObj.tmPkgHeadData); } catch { /* 忽略 */ }
  }

  return METADATA_FIELDS
    .map(({ key, label, fromHead }) => {
      const val = fromHead ? headData[key] : rawObj[key];
      if (val === undefined || val === null || String(val) === '') return null;
      return { label, value: String(val) };
    })
    .filter(Boolean) as Array<{ label: string; value: string }>;
}

const PackageMonitorPage: React.FC = () => {
  const [loading, setLoading] = useState(false);
  const [paramGroups, setParamGroups] = useState<ParamGroupRes[]>([]);
  const [selectedPkg, setSelectedPkg] = useState<PackageGroup | null>(null);
  const [searchText, setSearchText] = useState("");
  const [activeTab, setActiveTab] = useState<string>("");
  const [rowLength, setRowLength] = useState<number>(16);
  const [showType] = useState<ShowType>("rawValue");
  const selectedSatelliteIds = useSatelliteStore((s) => s.selectedSatelliteIds);
  const setSelectedSatelliteIds = useSatelliteStore(
    (s) => s.setSelectedSatelliteIds,
  );

  const satelliteIds = useMemo(
    () => selectedSatelliteIds.map((ids) => ids[ids.length - 1] || ""),
    [selectedSatelliteIds],
  );
  const activeSatId = satelliteIds[0] || "";

  // 加载参数包
  useEffect(() => {
    if (satelliteIds.length === 0) return;
    const load = async () => {
      setLoading(true);
      try {
        const data = await fetchParamGroups(satelliteIds, true);
        setParamGroups(data);
        // 自动选中第一个 tab 和第一个包
        if (data.length > 0) {
          setActiveTab(data[0].sysCode);
          if (data[0].packageGroups.length > 0) {
            setSelectedPkg(data[0].packageGroups[0]);
          }
        }
      } catch (err) {
        console.error("[PackageMonitor] 加载参数包失败:", err);
      } finally {
        setLoading(false);
      }
    };
    load();
  }, [satelliteIds]);

  // Tab 切换时自动选中第一个包
  const handleTabChange = (key: string) => {
    setActiveTab(key);
    const group = filteredParamGroups.find((g) => g.sysCode === key);
    if (group && group.packageGroups.length > 0) {
      setSelectedPkg(group.packageGroups[0]);
    }
  };

  // 计算当前选中包的编码列表（用于精确订阅）
  const selectedPkgCodes = useMemo(() => {
    if (!selectedPkg) return [];
    const pkgId = selectedPkg.pkgId?.[activeSatId] || `${activeSatId}_${selectedPkg.pkgCode}`;
    return [pkgId];
  }, [selectedPkg, activeSatId]);

  const { subpackageData, subscriptionState } = useSubpackageWebSocket(selectedPkgCodes);

  // 获取当前选中包的完整数据
  const currentPkgData = useMemo<SubpackageData | null>(() => {
    if (!selectedPkg) return null;
    const pkgId =
      selectedPkg.pkgId?.[activeSatId] ||
      `${activeSatId}_${selectedPkg.pkgCode}`;
    return subpackageData[pkgId] || null;
  }, [selectedPkg, subpackageData, activeSatId]);

  // 提取元数据
  const metadata = useMemo(() => {
    if (!currentPkgData?.rawObj) return [];
    return extractMetadata(currentPkgData.rawObj);
  }, [currentPkgData]);

  // 将 tmPkgData 字节数组按行长度切分为表格行
  const dataRows = useMemo<FrameRow[]>(() => {
    const bytes = currentPkgData?.tmPkgDataBytes || [];
    if (bytes.length === 0) return [];
    return splitPkgDataRows(bytes, rowLength);
  }, [currentPkgData, rowLength]);

  // 模糊 + 拼音搜索过滤参数包
  const filteredParamGroups = useMemo(() => {
    const keyword = searchText.trim().toLowerCase();
    if (!keyword) return paramGroups;
    return paramGroups
      .map((sysGroup) => ({
        ...sysGroup,
        packageGroups: sysGroup.packageGroups.filter((pkg) => {
          const code = pkg.pkgCode.toLowerCase();
          // 直接文本匹配
          if (code.includes(keyword)) return true;
          // 拼音匹配（全拼 + 首字母）
          const fullPinyin = pinyin(pkg.pkgCode, { toneType: "none" }).toLowerCase();
          const initialPinyin = pinyin(pkg.pkgCode, { pattern: "first", toneType: "none" }).toLowerCase();
          return fullPinyin.includes(keyword) || initialPinyin.includes(keyword);
        }),
      }))
      .filter((g) => g.packageGroups.length > 0);
  }, [paramGroups, searchText]);

  return (
    <div className={styles.packageMonitorPage}>
      {/* 顶部操作栏 */}
      <div className={styles.header}>
        <SatelliteCascader
          value={selectedSatelliteIds}
          onChange={setSelectedSatelliteIds}
          style={{ padding: 0 }}
        />
        {selectedPkg && (
          <>
            <div className={styles.headerControl}>
              <Space.Compact style={{ width: '100%' }}>
                <Button disabled style={{ backgroundColor: '#fafafa', color: 'rgba(0,0,0,0.88)' }}>
                  行长度
                </Button>
                <InputNumber
                  value={rowLength}
                  onChange={(v) => v && setRowLength(v)}
                  min={8}
                  max={64}
                  style={{ flex: 1 }}
                />
              </Space.Compact>
            </div>
            <div className={styles.headerControl}>
              <Select<ShowType>
                value={showType}
                disabled
                options={[
                  { label: '源码值', value: 'rawValue' },
                ]}
                style={{ width: '100%' }}
                placeholder="显示类型"
              />
            </div>
          </>
        )}
      </div>

      {/* 内容区域 - 水平分割 */}
      <Splitter className={styles.contentArea}>
        <Splitter.Panel defaultSize={280} min={0} collapsible>
          <div className={styles.leftPanel}>
            <div className={styles.leftPanelHeader}>参数包</div>
            <div className={styles.leftPanelSearch}>
              <PackageSearch
                value={searchText}
                onChange={setSearchText}
              />
            </div>
            <div className={styles.leftPanelBody}>
              <Spin spinning={loading}>
                {filteredParamGroups.length === 0 ? (
                  <Empty
                    description={searchText ? "无匹配参数包" : "请选择卫星"}
                    image={Empty.PRESENTED_IMAGE_SIMPLE}
                  />
                ) : (
                  <Tabs
                    activeKey={activeTab || filteredParamGroups[0]?.sysCode}
                    onChange={handleTabChange}
                    size="small"
                    className={styles.pkgTabs}
                    items={filteredParamGroups.map((sysGroup) => ({
                      key: sysGroup.sysCode,
                      label: sysGroup.sysCode,
                      children: (
                        <List
                          size="small"
                          dataSource={sysGroup.packageGroups}
                          renderItem={(pkg) => (
                            <List.Item
                              onClick={() => setSelectedPkg(pkg)}
                              className={`${styles.pkgItem} ${selectedPkg?.pkgCode === pkg.pkgCode ? styles.pkgItemActive : ""}`}
                              style={{ border: "none" }}
                            >
                              <span className={styles.pkgItemText}>
                                {pkg.pkgCode}
                              </span>
                            </List.Item>
                          )}
                        />
                      ),
                    }))}
                  />
                )}
              </Spin>
            </div>
          </div>
        </Splitter.Panel>
        <Splitter.Panel>
          <div className={styles.rightPanel}>

            {/* 元数据展示区 */}
            {metadata.length > 0 && (
              <div className={styles.metaCollapseWrap}>
                <div className={styles.packetMetaInfo}>
                  {metadata.map((item, idx) => (
                    <div key={idx} className={styles.metaItem}>
                      <span className={styles.metaLabel}>{item.label}</span>
                      <span className={styles.metaValue}>{item.value || '--'}</span>
                    </div>
                  ))}
                </div>
              </div>
            )}

            <div className={styles.rightPanelContent}>
              {selectedPkg ? (
                dataRows.length > 0 ? (
                  <SubpackageParamTable
                    dataRows={dataRows}
                    rowLength={rowLength}
                  />
                ) : (
                  <div className={styles.emptyState}>
                    <Empty
                      image={
                        subscriptionState === 'subscribing' ? (
                          <Spin size="default" />
                        ) : (
                          Empty.PRESENTED_IMAGE_SIMPLE
                        )
                      }
                      description={
                        subscriptionState === 'subscribing'
                          ? `正在订阅 ${selectedPkgCodes.join(', ')}，等待数据推送…`
                          : subscriptionState === 'subscribed'
                          ? `已订阅 ${selectedPkgCodes.join(', ')}，等待新的数据推送…`
                          : '暂无包数据，等待数据推送…'
                      }
                    />
                  </div>
                )
              ) : (
                <div className={styles.emptyState}>
                  <Empty description="请在左侧选择参数包" />
                </div>
              )}
            </div>
          </div>
        </Splitter.Panel>
      </Splitter>
    </div>
  );
};

export default PackageMonitorPage;
