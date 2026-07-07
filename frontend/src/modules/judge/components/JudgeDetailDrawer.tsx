import React, { useEffect, useState } from 'react';
import { Drawer, Descriptions, Table, Tag, message, Spin, Empty } from 'antd';
import { fetchCommandJudgeDetail } from '../api';
import type { CommandJudgeDetailData, JudgeDetailItem, JudgeItemDetail } from '../types';

interface JudgeDetailDrawerProps {
  open: boolean;
  onClose: () => void;
  styleCode: string;
  cmdGUID: string | null;
}

/** 判读项参数值列（VALUE01~VALUE20 中非空值展示） */
const valueColumns = Array.from({ length: 20 }, (_, i) => {
  const key = `VALUE${String(i + 1).padStart(2, '0')}`;
  return {
    title: key,
    dataIndex: key,
    key,
    width: 100,
    render: (text: string) => text || '-',
  };
});

const JudgeDetailDrawer: React.FC<JudgeDetailDrawerProps> = ({
  open,
  onClose,
  styleCode,
  cmdGUID,
}) => {
  const [loading, setLoading] = useState(false);
  const [detail, setDetail] = useState<CommandJudgeDetailData | null>(null);
  const [selectedJudge, setSelectedJudge] = useState<JudgeDetailItem | null>(null);

  useEffect(() => {
    if (!open || !cmdGUID || !styleCode) {
      setDetail(null);
      setSelectedJudge(null);
      return;
    }

    setLoading(true);
    fetchCommandJudgeDetail(styleCode, cmdGUID)
      .then((data) => {
        setDetail(data);
        setSelectedJudge(null);
      })
      .catch((err) => message.error(`加载详情失败: ${err.message}`))
      .finally(() => setLoading(false));
  }, [open, cmdGUID, styleCode]);

  // 判据列表列定义
  const judgeColumns = [
    {
      title: '判据号',
      dataIndex: 'judgeCode',
      key: 'judgeCode',
      width: 160,
    },
    {
      title: '判读表达式',
      dataIndex: 'expText',
      key: 'expText',
      width: 250,
      ellipsis: true,
      render: (text: string) => text || '-',
    },
    {
      title: '超时时间',
      dataIndex: 'timeOut',
      key: 'timeOut',
      width: 100,
      render: (text: string) => (text ? <Tag color="orange">{text}</Tag> : '-'),
    },
    {
      title: '前后判标志',
      dataIndex: 'prenexFlag',
      key: 'prenexFlag',
      width: 100,
      render: (text: string) => {
        const flag = Number(text);
        if (flag === 0) return <Tag color="blue">前判</Tag>;
        if (flag === 1) return <Tag color="orange">后判</Tag>;
        return <Tag>-</Tag>;
      },
    },
    {
      title: '影响序列',
      dataIndex: 'isEftSeq',
      key: 'isEftSeq',
      width: 90,
      render: (text: string) => {
        const val = Number(text);
        if (val === 1) return <Tag color="green">是</Tag>;
        return <Tag>否</Tag>;
      },
    },
    {
      title: '判读项数',
      dataIndex: 'items',
      key: 'itemCount',
      width: 90,
      render: (items: JudgeItemDetail[]) => (
        <Tag color="blue">{items?.length || 0}</Tag>
      ),
    },
  ];

  // 判读项列表（选中判据后展示）
  const selectedItems = selectedJudge?.items || [];
  const itemTableData = selectedItems.map((item) => {
    const row: Record<string, unknown> = {
      key: item.guid,
      algorithmName: item.algorithmName,
      itemDesc: item.itemDesc,
      orderBy: item.orderBy,
      inheritType: item.inheritType,
    };
    for (let i = 1; i <= 20; i++) {
      const key = `VALUE${String(i).padStart(2, '0')}`;
      row[key] = item.values[key] || '';
    }
    return row;
  });

  const activeValueCols = valueColumns.filter((col) =>
    itemTableData.some((row) => row[col.dataIndex] !== ''),
  );

  const itemColumns = [
    { title: '序号', dataIndex: 'orderBy', key: 'orderBy', width: 60 },
    { title: '算法名称', dataIndex: 'algorithmName', key: 'algorithmName', width: 150 },
    { title: '项描述', dataIndex: 'itemDesc', key: 'itemDesc', width: 200 },
    {
      title: '继承类型',
      dataIndex: 'inheritType',
      key: 'inheritType',
      width: 90,
      render: (text: string) => {
        const val = Number(text);
        if (val === 2000) return <Tag color="green">共有</Tag>;
        if (val === 2001) return <Tag color="red">私有</Tag>;
        return <Tag>-</Tag>;
      },
    },
    ...activeValueCols,
  ];

  return (
    <Drawer
      title="指令关联判读详情"
      open={open}
      onClose={onClose}
      width={960}
      destroyOnClose
    >
      <Spin spinning={loading}>
        {detail ? (
          <>
            <Descriptions bordered size="small" column={2} style={{ marginBottom: 16 }}>
              <Descriptions.Item label="指令编码">
                <Tag color="blue">{detail.cmdCode}</Tag>
              </Descriptions.Item>
              <Descriptions.Item label="指令名称">
                {detail.cmdName || '-'}
              </Descriptions.Item>
            </Descriptions>

            {/* 判据列表 */}
            <h4 style={{ margin: '12px 0 8px' }}>
              判据列表
              <Tag color="blue" style={{ marginLeft: 8 }}>{detail.judges?.length || 0} 条</Tag>
            </h4>
            <Table<JudgeDetailItem>
              columns={judgeColumns}
              dataSource={detail.judges || []}
              rowKey="judgeGUID"
              size="small"
              pagination={false}
              scroll={{ y: 240 }}
              rowSelection={{
                type: 'radio',
                selectedRowKeys: selectedJudge ? [selectedJudge.judgeGUID] : [],
                onChange: (keys) => {
                  const found = (detail.judges || []).find((j) => j.judgeGUID === keys[0]);
                  setSelectedJudge(found || null);
                },
              }}
              onRow={(record) => ({
                onClick: () => setSelectedJudge(record),
                style: {
                  cursor: 'pointer',
                  background:
                    selectedJudge?.judgeGUID === record.judgeGUID ? '#e6f7ff' : undefined,
                },
              })}
            />

            {/* 判读项列表 */}
            <h4 style={{ margin: '16px 0 8px' }}>
              判读项列表
              {selectedJudge && (
                <>
                  <Tag color="blue" style={{ marginLeft: 8 }}>{selectedJudge.judgeCode}</Tag>
                  <Tag color="blue">{selectedItems.length} 项</Tag>
                </>
              )}
            </h4>
            {selectedJudge ? (
              <Table<Record<string, unknown>>
                columns={itemColumns}
                dataSource={itemTableData}
                pagination={false}
                size="small"
                scroll={{ x: 'max-content', y: 300 }}
              />
            ) : (
              <Empty description="请在上方选择一个判据" image={Empty.PRESENTED_IMAGE_SIMPLE} />
            )}
          </>
        ) : (
          !loading && <Empty description="暂无数据" />
        )}
      </Spin>
    </Drawer>
  );
};

export default JudgeDetailDrawer;