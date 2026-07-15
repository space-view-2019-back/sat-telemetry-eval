import { PageContainer } from '@ant-design/pro-components';
import { Splitter, message } from 'antd';
import { useState, useCallback, useRef, useEffect } from 'react';
import { useSatelliteStore } from '@/modules/satellite/store';
import ConfigToolbarPanel from '../components/ConfigToolbarPanel';
import CustomParamDisplayTable from '../components/CustomParamDisplayTable';
import ParamSelectDialog from '../components/ParamSelectDialog';
import { useCustomParamWebSocket, type CustomParamUpdate } from '../hooks/useCustomParamWebSocket';
import type { CustomParamRow, SavedParamGroup } from '../types';

const STORAGE_KEY = 'custom_param_groups';

const CustomParamMonitorPage: React.FC = () => {
  const [configDialogVisible, setConfigDialogVisible] = useState(false);
  const [displayRows, setDisplayRows] = useState<CustomParamRow[]>([]);
  const [activeGroupId, setActiveGroupId] = useState<string>();
  const selectedSatelliteIds = useSatelliteStore((s) => s.selectedSatelliteIds);
  const satelliteGroups = useSatelliteStore((s) => s.satelliteGroups);
  const fetchSatelliteGroups = useSatelliteStore((s) => s.fetchSatelliteGroups);

  const satelliteIds = selectedSatelliteIds.map((ids) => ids[ids.length - 1] || '');

  // 页面加载时获取卫星数据
  useEffect(() => {
    fetchSatelliteGroups();
  }, [fetchSatelliteGroups]);

  // 构建卫星ID到名称的映射
  const satelliteIdNameMap: Record<string, { cnName?: string }> = {};
  const buildNameMap = (nodes: any[]) => {
    for (const node of nodes) {
      if (node.value) {
        satelliteIdNameMap[String(node.value)] = { cnName: node.label };
      }
      if (node.children) buildNameMap(node.children);
    }
  };
  buildNameMap(satelliteGroups);

  // 处理 WebSocket 推送的自定义参数数据
  const handleCustomParamData = useCallback((update: CustomParamUpdate) => {
    setDisplayRows((prev) => {
      const idx = prev.findIndex((r) => r.paramId === update.paramId);
      if (idx === -1) return prev;
      const next = [...prev];
      next[idx] = {
        ...next[idx],
        currentValue: update.paramValue,
        rawValue: update.rawValue,
        updateTime: update.satelliteTime || new Date().toLocaleString(),
      };
      return next;
    });
  }, []);

  const { subscribeParams } = useCustomParamWebSocket(handleCustomParamData);

  const handleApply = useCallback(
    (payload: { rows: CustomParamRow[]; satelliteCount: number; paramCount: number }) => {
      setDisplayRows(payload.rows);
      // 订阅选中的参数
      const paramIds = [...new Set(payload.rows.map((r) => r.paramId))];
      subscribeParams(paramIds);
      message.success(`已订阅 ${payload.paramCount} 个参数`);
    },
    [subscribeParams],
  );

  const handleSelectGroup = useCallback(
    (group: SavedParamGroup) => {
      setActiveGroupId(group.id);
      // 从保存的分组恢复行数据
      const rows: CustomParamRow[] = [];
      for (const satId of group.satelliteIds) {
        const satName = satelliteIdNameMap[satId]?.cnName || satId;
        for (const [paramName, paramId] of Object.entries(group.paramIdMap?.[satId] || {})) {
          rows.push({
            satelliteName: satName,
            satelliteId: satId,
            modelName: '',
            sourceLabel: group.packageValue || '',
            paramName,
            paramCode: '',
            paramId: String(paramId),
            currentValue: '',
            rawValue: '',
            unit: '',
            updateTime: '',
          });
        }
      }
      handleApply({
        rows,
        satelliteCount: group.satelliteIds.length,
        paramCount: rows.length,
      });
    },
    [satelliteIdNameMap, handleApply],
  );

  const handleDeleteGroup = useCallback((groupId: string) => {
    try {
      const stored = localStorage.getItem(STORAGE_KEY);
      if (stored) {
        const groups = JSON.parse(stored) as SavedParamGroup[];
        const updated = groups.filter((g) => g.id !== groupId);
        localStorage.setItem(STORAGE_KEY, JSON.stringify(updated));
        message.success('分组已删除');
      }
    } catch {
      // ignore
    }
  }, []);

  return (
    <PageContainer title="自定义参数监视">
      <Splitter style={{ height: 'calc(100vh - 220px)', background: '#fff', borderRadius: 8 }}>
        <Splitter.Panel defaultSize={240} min={200} collapsible>
          <ConfigToolbarPanel
            savedGroups={(() => {
              try {
                const stored = localStorage.getItem(STORAGE_KEY);
                return stored ? JSON.parse(stored) : [];
              } catch {
                return [];
              }
            })()}
            activeGroupId={activeGroupId}
            onOpenConfig={() => setConfigDialogVisible(true)}
            onSelectGroup={handleSelectGroup}
            onDeleteGroup={handleDeleteGroup}
          />
        </Splitter.Panel>
        <Splitter.Panel>
          <div style={{ padding: '0 8px', height: '100%', overflow: 'auto' }}>
            <CustomParamDisplayTable rows={displayRows} height={500} />
          </div>
        </Splitter.Panel>
      </Splitter>

      <ParamSelectDialog
        open={configDialogVisible}
        onClose={() => setConfigDialogVisible(false)}
        onApply={handleApply}
        satelliteIds={satelliteIds}
        satelliteIdNameMap={satelliteIdNameMap}
        satelliteGroups={satelliteGroups}
      />
    </PageContainer>
  );
};

export default CustomParamMonitorPage;
