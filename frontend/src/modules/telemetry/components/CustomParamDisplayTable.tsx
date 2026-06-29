import { useMemo, useState, useEffect, useRef } from 'react';
import { ProTable } from '@ant-design/pro-components';
import type { ProColumns } from '@ant-design/pro-components';
import type { CustomParamRow } from '../types';

interface CustomParamDisplayTableProps {
  rows: CustomParamRow[];
  height?: number;
}

// 值单元格，更新时闪烁高亮
const FlashCell: React.FC<{ value: string }> = ({ value }) => {
  const [flash, setFlash] = useState(false);
  const prevRef = useRef(value);

  useEffect(() => {
    if (prevRef.current !== value && value) {
      setFlash(true);
      const timer = setTimeout(() => setFlash(false), 1000);
      prevRef.current = value;
      return () => clearTimeout(timer);
    }
    prevRef.current = value;
  }, [value]);

  return (
    <span
      style={{
        display: 'inline-block',
        padding: '2px 6px',
        borderRadius: 4,
        background: flash ? '#fff7e6' : undefined,
        color: flash ? '#fa8c16' : undefined,
        fontWeight: flash ? 600 : undefined,
        transition: 'all 0.3s',
      }}
    >
      {value || '-'}
    </span>
  );
};

const CustomParamDisplayTable: React.FC<CustomParamDisplayTableProps> = ({
  rows,
  height = 500,
}) => {
  const columns = useMemo<ProColumns<CustomParamRow>[]>(() => [
    { title: '卫星', dataIndex: 'satelliteName', key: 'satelliteName', width: 120 },
    { title: '型号', dataIndex: 'modelName', key: 'modelName', width: 100, hideInTable: true },
    { title: '来源', dataIndex: 'sourceLabel', key: 'sourceLabel', width: 150 },
    { title: '参数名称', dataIndex: 'paramName', key: 'paramName', width: 150 },
    { title: '参数编码', dataIndex: 'paramCode', key: 'paramCode', width: 150 },
    {
      title: '当前值',
      dataIndex: 'currentValue',
      key: 'currentValue',
      width: 120,
      render: (_, record) => <FlashCell value={record.currentValue} />,
    },
    { title: '源码值', dataIndex: 'rawValue', key: 'rawValue', width: 120 },
    { title: '单位', dataIndex: 'unit', key: 'unit', width: 80 },
    { title: '更新时间', dataIndex: 'updateTime', key: 'updateTime', width: 180 },
  ], []);

  return (
    <ProTable<CustomParamRow>
      columns={columns}
      dataSource={rows}
      rowKey={(r) => `${r.satelliteId}-${r.paramId}`}
      search={false}
      options={false}
      pagination={false}
      size="small"
      scroll={{ y: height }}
      headerTitle="自定义参数监视"
    />
  );
};

export default CustomParamDisplayTable;
