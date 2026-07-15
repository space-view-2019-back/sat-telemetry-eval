import { useMemo, useCallback } from 'react';
import { Table, Tag } from 'antd';
import { useTelemetryStore } from '../store';
import { useSatelliteStore } from '@/modules/satellite/store';
import type { ParamValue, PackageData } from '../types';

interface RealtimeWindowProps {
  packageId: string;
  satelliteId: string;
  pkgCode?: string;
}

interface ParamRow {
  key: string;
  index: number;
  paramCode: string;
  paramName: string;
  paramIdMap: Record<string, string>;
}

const RealtimeWindow: React.FC<RealtimeWindowProps> = ({ packageId, satelliteId, pkgCode }) => {
  const realtimeData = useTelemetryStore((s) => s.realtimeData);
  const showType = useTelemetryStore((s) => s.showType);
  const selectedSatelliteIds = useSatelliteStore((s) => s.selectedSatelliteIds);
  const satelliteGroups = useSatelliteStore((s) => s.satelliteGroups);

  // 当前选中的卫星ID列表
  const satelliteIds = useMemo(
    () => selectedSatelliteIds.map((ids) => ids[ids.length - 1] || '').filter(Boolean),
    [selectedSatelliteIds],
  );

  // 卫星ID到名称映射
  const satelliteNameMap = useMemo(() => {
    const map: Record<string, string> = {};
    const walk = (nodes: any[]) => {
      for (const node of nodes) {
        if (node.value) map[String(node.value)] = node.label;
        if (node.children) walk(node.children);
      }
    };
    walk(satelliteGroups);
    return map;
  }, [satelliteGroups]);

  // 构建 dataMap: paramId -> { paramValue, rawValue }
  const dataMap = useMemo(() => {
    const map: Record<string, { paramValue: string; rawValue: string }> = {};
    // 遍历所有卫星的实时数据
    for (const satId of satelliteIds) {
      const satPkgId = `${satId}_${pkgCode || packageId.split('_').pop()}`;
      const pkgDataList = realtimeData[satPkgId];
      if (pkgDataList && pkgDataList.length > 0) {
        const latest = pkgDataList[0];
        for (const param of latest.paramDataList) {
          map[`${satId}_${pkgCode || packageId.split('_').pop()}_${param.paramId}`] = {
            paramValue: param.paramValue,
            rawValue: param.rawValue,
          };
        }
      }
    }
    return map;
  }, [realtimeData, satelliteIds, pkgCode, packageId]);

  // 卫星时间映射
  const satelliteTimeMap = useMemo(() => {
    const map: Record<string, string> = {};
    for (const satId of satelliteIds) {
      const satPkgId = `${satId}_${pkgCode || packageId.split('_').pop()}`;
      const pkgDataList = realtimeData[satPkgId];
      if (pkgDataList && pkgDataList.length > 0) {
        map[satId] = pkgDataList[0].satelliteTime || '-';
      }
    }
    return map;
  }, [realtimeData, satelliteIds, pkgCode, packageId]);

  // 从选中的包中获取参数列表（使用第一个卫星的数据作为行定义）
  const paramRows = useMemo((): ParamRow[] => {
    const firstSatId = satelliteIds[0] || satelliteId;
    const satPkgId = `${firstSatId}_${pkgCode || packageId.split('_').pop()}`;
    const pkgDataList = realtimeData[satPkgId];
    if (!pkgDataList || pkgDataList.length === 0) return [];
    const latest = pkgDataList[0];
    return latest.paramDataList.map((param, index) => {
      // 从 paramId 中提取 paramCode: {starCode}_{pkgKey}_{paramCode}
      const parts = param.paramId.split('_');
      const paramCode = parts.length >= 3 ? parts[2] : param.paramId;
      return {
        key: param.paramId,
        index: index + 1,
        paramCode,
        paramName: paramCode,
        paramIdMap: { [firstSatId]: param.paramId },
      };
    });
  }, [realtimeData, satelliteIds, satelliteId, pkgCode, packageId]);

  const columns = useMemo(() => {
    const cols: any[] = [
      {
        title: '序号',
        dataIndex: 'index',
        key: 'index',
        width: 60,
        fixed: 'left' as const,
        align: 'center' as const,
      },
      {
        title: '参数代号',
        dataIndex: 'paramCode',
        key: 'paramCode',
        width: 120,
        fixed: 'left' as const,
      },
      {
        title: '参数名',
        dataIndex: 'paramName',
        key: 'paramName',
        width: 120,
        fixed: 'left' as const,
      },
    ];

    // 为每个卫星生成动态列
    for (const satId of satelliteIds) {
      const satName = satelliteNameMap[satId] || satId;
      const satTime = satelliteTimeMap[satId] || '-';
      cols.push({
        title: (
          <div style={{ textAlign: 'center' }}>
            <div style={{ fontWeight: 500 }}>{satName}</div>
            <div style={{ fontSize: 12, color: '#52c41a' }}>{satTime}</div>
          </div>
        ),
        key: `sat_${satId}`,
        width: 160,
        align: 'center' as const,
        render: (_: any, row: ParamRow) => {
          const paramId = row.paramIdMap[satId];
          const data = paramId ? dataMap[paramId] : undefined;
          if (!data) return '-';
          if (showType === 'paramValue') return data.paramValue || '-';
          if (showType === 'rawValue') return data.rawValue || '-';
          return `${data.paramValue || '-'} (${data.rawValue || '-'})`;
        },
      });
    }

    return cols;
  }, [satelliteIds, satelliteNameMap, satelliteTimeMap, dataMap, showType]);

  return (
    <Table
      columns={columns}
      dataSource={paramRows}
      rowKey="key"
      pagination={false}
      size="small"
      scroll={{ y: 300, x: 'max-content' }}
      bordered
    />
  );
};

export default RealtimeWindow;
