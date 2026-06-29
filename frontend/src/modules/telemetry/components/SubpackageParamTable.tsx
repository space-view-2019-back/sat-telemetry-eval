import { useMemo } from 'react';
import { ProTable } from '@ant-design/pro-components';
import type { ProColumns } from '@ant-design/pro-components';
import type { SubpackageParam } from '../types';

interface SubpackageParamTableProps {
  data: SubpackageParam[];
  searchText?: string;
  height?: number;
}

const SubpackageParamTable: React.FC<SubpackageParamTableProps> = ({
  data,
  searchText = '',
  height = 500,
}) => {
  const filteredData = useMemo(() => {
    if (!searchText) return data;
    const keyword = searchText.toLowerCase();
    return data.filter(
      (p) =>
        p.paramName.toLowerCase().includes(keyword) ||
        p.paramCode.toLowerCase().includes(keyword) ||
        p.paramId.toLowerCase().includes(keyword),
    );
  }, [data, searchText]);

  const columns = useMemo<ProColumns<SubpackageParam>[]>(() => [
    { title: '参数编码', dataIndex: 'paramCode', key: 'paramCode', width: 150 },
    { title: '参数名称', dataIndex: 'paramName', key: 'paramName', width: 200 },
    { title: '工程值', dataIndex: 'paramValue', key: 'paramValue', width: 120 },
    { title: '源码值', dataIndex: 'rawValue', key: 'rawValue', width: 120 },
    { title: '单位', dataIndex: 'unit', key: 'unit', width: 80 },
    { title: '更新时间', dataIndex: 'updateTime', key: 'updateTime', width: 180 },
  ], []);

  return (
    <ProTable<SubpackageParam>
      columns={columns}
      dataSource={filteredData}
      rowKey="paramId"
      search={false}
      options={false}
      pagination={false}
      size="small"
      scroll={{ y: height }}
      headerTitle="分包参数"
    />
  );
};

export default SubpackageParamTable;
