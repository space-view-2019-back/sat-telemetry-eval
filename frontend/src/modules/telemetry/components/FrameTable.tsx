import { useMemo } from 'react';
import { ProTable } from '@ant-design/pro-components';
import type { ProColumns } from '@ant-design/pro-components';
import type { FrameData, ShowType } from '../types';

interface FrameTableProps {
  data: FrameData[];
  showType: ShowType;
  rowLength: number;
  height?: number;
}

const FrameTable: React.FC<FrameTableProps> = ({
  data,
  showType,
  rowLength,
  height = 400,
}) => {
  const columns = useMemo<ProColumns<FrameData>[]>(() => {
    const cols: ProColumns<FrameData>[] = [
      { title: '帧号', dataIndex: 'frameNum', key: 'frameNum', width: 100, fixed: 'left' },
      { title: '卫星', dataIndex: 'satelliteName', key: 'satelliteName', width: 120, fixed: 'left' },
      { title: '帧长', dataIndex: 'frameLength', key: 'frameLength', width: 80 },
      { title: '时间', dataIndex: 'frameTime', key: 'frameTime', width: 180 },
    ];

    // 根据 rowLength 生成字节列
    const byteCount = Math.min(rowLength, 64);
    for (let i = 0; i < byteCount; i++) {
      const byteIndex = i;
      cols.push({
        title: `${i}`,
        key: `byte_${i}`,
        width: 50,
        render: (_, record) => {
          const hex = record.frameData || '';
          const start = byteIndex * 2;
          return hex.substring(start, start + 2) || '-';
        },
      });
    }

    return cols;
  }, [rowLength]);

  return (
    <ProTable<FrameData>
      columns={columns}
      dataSource={data}
      rowKey={(r) => `${r.satelliteId}-${r.frameNum}`}
      search={false}
      options={false}
      pagination={false}
      size="small"
      scroll={{ x: 'max-content', y: height }}
      headerTitle="遥测帧数据"
    />
  );
};

export default FrameTable;
