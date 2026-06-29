import { PageContainer } from '@ant-design/pro-components';
import { Card, List, Tag, Splitter, Empty, Spin } from 'antd';
import { useEffect, useState, useMemo } from 'react';
import { useSatelliteStore } from '@/modules/satellite/store';
import SatelliteCascader from '@/modules/satellite/components/SatelliteCascader';
import PackageSearch from '../components/PackageSearch';
import SubpackageParamTable from '../components/SubpackageParamTable';
import { useSubpackageWebSocket } from '../hooks/useSubpackageWebSocket';
import { fetchParamGroups } from '../api';
import type { ParamGroupRes, PackageGroup, SubpackageParam } from '../types';
import { useTelemetryStore } from '../store';

const PackageMonitorPage: React.FC = () => {
  const [loading, setLoading] = useState(false);
  const [paramGroups, setParamGroups] = useState<ParamGroupRes[]>([]);
  const [selectedPkg, setSelectedPkg] = useState<PackageGroup | null>(null);
  const [searchText, setSearchText] = useState('');
  const selectedSatelliteIds = useSatelliteStore((s) => s.selectedSatelliteIds);
  const setSelectedSatelliteIds = useSatelliteStore((s) => s.setSelectedSatelliteIds);

  const satelliteIds = useMemo(() => selectedSatelliteIds.map((ids) => ids[ids.length - 1] || ''), [selectedSatelliteIds]);
  const activeSatId = satelliteIds[0] || '';

  // 加载参数包
  useEffect(() => {
    if (satelliteIds.length === 0) return;
    const load = async () => {
      setLoading(true);
      try {
        const data = await fetchParamGroups(satelliteIds, true);
        setParamGroups(data);
        // 自动选中第一个包
        if (data.length > 0 && data[0].packageGroups.length > 0) {
          setSelectedPkg(data[0].packageGroups[0]);
        }
      } catch (err) {
        console.error('[PackageMonitor] 加载参数包失败:', err);
      } finally {
        setLoading(false);
      }
    };
    load();
  }, [satelliteIds]);

  const { subpackageData } = useSubpackageWebSocket(satelliteIds);

  // 获取当前选中包的参数数据
  const currentParams = useMemo<SubpackageParam[]>(() => {
    if (!selectedPkg) return [];
    const pkgId = selectedPkg.pkgId?.[activeSatId] || `${activeSatId}_${selectedPkg.pkgCode}`;
    const pkgData = subpackageData[pkgId];
    if (!pkgData?.params) return [];
    return pkgData.params;
  }, [selectedPkg, subpackageData, activeSatId]);

  return (
    <PageContainer
      title="遥测包监视"
      extra={<SatelliteCascader value={selectedSatelliteIds} onChange={setSelectedSatelliteIds} />}
    >
      <Splitter style={{ height: 'calc(100vh - 220px)', background: '#fff', borderRadius: 8 }}>
        <Splitter.Panel defaultSize={280} min={200} collapsible>
          <Card title="参数包" size="small" bordered={false} style={{ height: '100%', overflow: 'auto' }}>
            <Spin spinning={loading}>
              {paramGroups.length === 0 ? (
                <Empty description="请选择卫星" image={Empty.PRESENTED_IMAGE_SIMPLE} />
              ) : (
                paramGroups.map((sysGroup) => (
                  <div key={sysGroup.sysCode} style={{ marginBottom: 12 }}>
                    <Tag color="blue" style={{ marginBottom: 4 }}>{sysGroup.sysCode}</Tag>
                    <List
                      size="small"
                      dataSource={sysGroup.packageGroups}
                      renderItem={(pkg) => (
                        <List.Item
                          onClick={() => setSelectedPkg(pkg)}
                          style={{
                            cursor: 'pointer',
                            padding: '4px 8px',
                            background: selectedPkg?.pkgCode === pkg.pkgCode ? '#e6f4ff' : 'transparent',
                            borderRadius: 4,
                          }}
                        >
                          <span style={{ fontSize: 13 }}>{pkg.pkgCode}</span>
                        </List.Item>
                      )}
                    />
                  </div>
                ))
              )}
            </Spin>
          </Card>
        </Splitter.Panel>
        <Splitter.Panel>
          <div style={{ padding: '0 8px', height: '100%', display: 'flex', flexDirection: 'column' }}>
            <PackageSearch value={searchText} onChange={setSearchText} />
            <div style={{ flex: 1, overflow: 'auto' }}>
              {selectedPkg ? (
                <SubpackageParamTable
                  data={currentParams}
                  searchText={searchText}
                  height={500}
                />
              ) : (
                <Empty description="请在左侧选择参数包" style={{ marginTop: 80 }} />
              )}
            </div>
          </div>
        </Splitter.Panel>
      </Splitter>
    </PageContainer>
  );
};

export default PackageMonitorPage;
