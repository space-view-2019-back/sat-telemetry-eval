import { useMemo } from 'react';
import { ProTable } from '@ant-design/pro-components';
import type { ProColumns } from '@ant-design/pro-components';
import type { FrameInterruptData } from '../types';

interface FrameInterruptAlarmTableProps {
  data: FrameInterruptData[];
  height?: number;
}

const FrameInterruptAlarmTable: React.FC<FrameInterruptAlarmTableProps> = ({
  data,
  height = 400,
}) => {
  const columns = useMemo<ProColumns<FrameInterruptData>[]>(() => [
    { title: '卫星编码', dataIndex: 'starCode', key: 'starCode', width: 120 },
    { title: '卫星名称', dataIndex: 'starName', key: 'starName', width: 120 },
    { title: '报警内容', dataIndex: 'alertContent', key: 'alertContent', width: 300 },
    { title: '帧号', dataIndex: 'frameNum', key: 'frameNum', width: 100 },
    { title: '报警时间', dataIndex: 'alertTime', key: 'alertTime', width: 180 },
  ], []);

  return (
    <ProTable<FrameInterruptData>
      columns={columns}
      dataSource={data}
      rowKey={(r) => `${r.starCode}-${r.frameNum}-${r.alertTime}`}
      search={false}
      options={false}
      pagination={{ pageSize: 50 }}
      size="small"
      scroll={{ y: height }}
      headerTitle="帧中断报警"
    />
  );
};

export default FrameInterruptAlarmTable;
