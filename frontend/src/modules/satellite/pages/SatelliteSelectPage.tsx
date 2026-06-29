import { PageContainer } from '@ant-design/pro-components';
import { Card, Button } from 'antd';
import { useNavigate } from 'react-router-dom';
import { useSatelliteStore } from '../store';
import SatelliteCascader from '../components/SatelliteCascader';

const SatelliteSelectPage: React.FC = () => {
  const navigate = useNavigate();
  const { selectedSatelliteIds, setSelectedSatelliteIds } = useSatelliteStore();

  const handleConfirm = () => {
    if (selectedSatelliteIds.length === 0) return;
    // 提取每条路径的叶子节点 ID（Cascader 返回 string[][]，后端期望 string[]）
    const flatIds = selectedSatelliteIds.map((path) => path[path.length - 1]);
    navigate('/ait-monitor', {
      state: { satelliteIds: flatIds },
    });
  };

  return (
    <PageContainer title="卫星选择">
      <Card>
        <SatelliteCascader
          value={selectedSatelliteIds}
          onChange={setSelectedSatelliteIds}
        />
        <Button
          type="primary"
          onClick={handleConfirm}
          disabled={selectedSatelliteIds.length === 0}
          style={{ marginTop: 16 }}
        >
          确认选择
        </Button>
      </Card>
    </PageContainer>
  );
};

export default SatelliteSelectPage;
