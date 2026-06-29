import { useMemo } from 'react';
import { ProTable } from '@ant-design/pro-components';
import type { ProColumns } from '@ant-design/pro-components';
import type { InstructionData } from '../types';

interface SurveillanceTableProps {
  data: InstructionData[];
  height?: number;
}

const SurveillanceTable: React.FC<SurveillanceTableProps> = ({ data, height = 400 }) => {
  const columns = useMemo<ProColumns<InstructionData>[]>(() => [
    { title: '卫星名称', dataIndex: 'starName', key: 'starName', width: 120 },
    { title: '卫星编码', dataIndex: 'starCode', key: 'starCode', width: 120 },
    { title: '命令代码', dataIndex: 'commandCode', key: 'commandCode', width: 150 },
    { title: '发送类型', dataIndex: 'sendType', key: 'sendType', width: 100 },
    { title: '返回描述', dataIndex: 'cackDesc', key: 'cackDesc', width: 200 },
    { title: '发送时间', dataIndex: 'sendCommandTime', key: 'sendCommandTime', width: 180 },
    { title: '返回时间', dataIndex: 'cackCommandTime', key: 'cackCommandTime', width: 180 },
    {
      title: '前判',
      key: 'preJudge',
      width: 150,
      render: (_, record) => record.judgeLogs?.['48']?.judgeResultDesc || '-',
    },
    {
      title: '后判',
      key: 'postJudge',
      width: 150,
      render: (_, record) => record.judgeLogs?.['49']?.judgeResultDesc || '-',
    },
  ], []);

  return (
    <ProTable<InstructionData>
      columns={columns}
      dataSource={data}
      rowKey="waterId"
      search={false}
      options={false}
      pagination={{ pageSize: 50 }}
      size="small"
      scroll={{ y: height }}
      headerTitle="监视信息"
    />
  );
};

export default SurveillanceTable;
