import { PageContainer } from '@ant-design/pro-components';
import { Card } from 'antd';
import { useLocation } from 'react-router-dom';
import { useSurveillance } from '../hooks/useSurveillance';
import { useTelemetryStore } from '../store';
import SurveillanceTable from '../components/SurveillanceTable';

const SurveillancePage: React.FC = () => {
  const location = useLocation();
  const satelliteIds = (location.state as Record<string, string[]>)?.satelliteIds || [];
  const { surveillanceData } = useTelemetryStore();

  useSurveillance(satelliteIds);

  return (
    <PageContainer title="监视信息">
      <Card>
        <SurveillanceTable data={surveillanceData} height={600} />
      </Card>
    </PageContainer>
  );
};

export default SurveillancePage;
