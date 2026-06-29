import { PageContainer } from '@ant-design/pro-components';
import { Card, Collapse, Splitter } from 'antd';
import { useState, useMemo } from 'react';
import { useSatelliteStore } from '@/modules/satellite/store';
import FrameSearchPanel from '../components/FrameSearchPanel';
import FrameTable from '../components/FrameTable';
import FrameChart from '../components/FrameChart';
import { useFrameMonitorWebSocket } from '../hooks/useFrameMonitorWebSocket';
import type { ShowType } from '../types';

const CHART_LENGTH_KEY = 'ait-telemetry-frame-monitor-chart-length';

const FrameMonitorPage: React.FC = () => {
  const [rowLength, setRowLength] = useState(16);
  const [showType, setShowType] = useState<ShowType>('paramValue');
  const [chartLength, setChartLength] = useState(() => {
    const stored = localStorage.getItem(CHART_LENGTH_KEY);
    const parsed = stored ? parseInt(stored, 10) : 0;
    return parsed > 0 ? parsed : 100;
  });
  const selectedSatelliteIds = useSatelliteStore((s) => s.selectedSatelliteIds);
  const setSelectedSatelliteIds = useSatelliteStore((s) => s.setSelectedSatelliteIds);

  // 将级联选择的二维数组展平为卫星ID列表
  const satelliteIds = useMemo(() => selectedSatelliteIds.map((ids) => ids[ids.length - 1] || ''), [selectedSatelliteIds]);

  const { frameData } = useFrameMonitorWebSocket(satelliteIds);

  return (
    <PageContainer title="遥测帧监视">
      <div style={{ display: 'flex', flexDirection: 'column', gap: 8, height: 'calc(100vh - 180px)' }}>
        <Card size="small" bordered={false}>
          <FrameSearchPanel
            rowLength={rowLength}
            onRowLengthChange={setRowLength}
            showType={showType}
            onShowTypeChange={setShowType}
            chartLength={chartLength}
            onChartLengthChange={setChartLength}
            satelliteIds={selectedSatelliteIds}
            onSatelliteIdsChange={setSelectedSatelliteIds}
          />
        </Card>

        <Card size="small" bordered={false} style={{ flex: 1, overflow: 'hidden' }}>
          <FrameTable
            data={frameData}
            showType={showType}
            rowLength={rowLength}
            height={400}
          />
        </Card>

        <Collapse
          defaultActiveKey={['chart']}
          size="small"
          items={[
            {
              key: 'chart',
              label: '帧数据图表',
              children: <FrameChart data={frameData} height={200} maxPoints={chartLength} />,
            },
          ]}
        />
      </div>
    </PageContainer>
  );
};

export default FrameMonitorPage;
