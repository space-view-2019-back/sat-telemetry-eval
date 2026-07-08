import { useMemo, useRef, useState, useEffect } from 'react';
import { Table } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import type { FrameRow } from '../types';
import styles from '../pages/PackageMonitorPage.module.css';

interface SubpackageParamTableProps {
  /** 字节行数据（已按 rowLength 切分） */
  dataRows: FrameRow[];
  rowLength: number;
  height?: number | string;
}

const SubpackageParamTable: React.FC<SubpackageParamTableProps> = ({
  dataRows,
  rowLength,
  height = '100%',
}) => {
  const tableWrapRef = useRef<HTMLDivElement>(null);
  const [tableHeight, setTableHeight] = useState(300);

  // 监听容器尺寸变化，动态计算表格高度
  useEffect(() => {
    const el = tableWrapRef.current;
    if (!el) return;

    const updateHeight = () => {
      const headerEl = el.querySelector('.ant-table-header');
      const headerHeight = headerEl ? headerEl.clientHeight : 0;
      setTableHeight(Math.max(120, el.clientHeight - headerHeight));
    };

    updateHeight();

    const observer = new ResizeObserver(updateHeight);
    observer.observe(el);
    return () => observer.disconnect();
  }, [dataRows.length]);

  // 根据行长度生成列：序号 + W0..W{rowLength-1}
  const columns = useMemo<ColumnsType<FrameRow>>(() => {
    const cols: ColumnsType<FrameRow> = [
      {
        title: '序号',
        key: 'seq',
        width: 60,
        fixed: 'left',
        align: 'center',
        render: (_: unknown, __: unknown, index: number) => index + 1,
      },
    ];

    for (let i = 0; i < rowLength; i++) {
      cols.push({
        title: `W${i}`,
        dataIndex: `W${i}`,
        key: `W${i}`,
        width: Math.max(50, String(i).length * 8 + 40),
        align: 'center',
        render: (val: unknown) =>
          val === '' || val == null ? '-' : String(val),
      });
    }

    return cols;
  }, [rowLength]);

  return (
    <div className={styles.pkgTableContainer}>
      <div ref={tableWrapRef} className={styles.pkgTableWrap} style={{ height }}>
        <Table<FrameRow>
          columns={columns}
          dataSource={dataRows}
          rowKey={(r) => r._key}
          pagination={false}
          size="small"
          sticky={true}
          scroll={{ x: 'max-content', y: tableHeight }}
          bordered={false}
        />
      </div>
    </div>
  );
};

export default SubpackageParamTable;
