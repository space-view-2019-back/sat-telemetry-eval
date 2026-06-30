import React, { useEffect, useState } from 'react';
import { ProTable, ProColumns } from '@ant-design/pro-components';
import { Button, Tag, Space, message, Modal, Spin } from 'antd';
import { SyncOutlined, ApartmentOutlined } from '@ant-design/icons';
import { getDepartments, triggerSync, getSyncStatus, Department, SyncStatus } from '../api';

const DepartmentListPage: React.FC = () => {
  const [loading, setLoading] = useState(false);
  const [departments, setDepartments] = useState<Department[]>([]);
  const [syncStatus, setSyncStatus] = useState<SyncStatus | null>(null);
  const [syncing, setSyncing] = useState(false);

  const fetchDepartments = async () => {
    setLoading(true);
    try {
      const result = await getDepartments();
      setDepartments(result || []);
    } catch (error) {
      message.error('获取部门列表失败');
    } finally {
      setLoading(false);
    }
  };

  const fetchSyncStatus = async () => {
    try {
      const result = await getSyncStatus();
      setSyncStatus(result);
    } catch (error) {
      console.error('获取同步状态失败', error);
    }
  };

  useEffect(() => {
    fetchDepartments();
    fetchSyncStatus();
  }, []);

  const handleTriggerSync = async () => {
    Modal.confirm({
      title: '确认同步',
      content: '确定要手动触发组织架构同步吗？这将从钉钉同步最新的部门和用户数据。',
      okText: '确认',
      cancelText: '取消',
      onOk: async () => {
        setSyncing(true);
        try {
          const result = await triggerSync();
          message.success(`同步完成！部门: ${result.synced_departments}/${result.total_departments}, 用户: ${result.synced_users}/${result.total_users}`);
          fetchDepartments();
          fetchSyncStatus();
        } catch (error: any) {
          message.error(error?.message || '同步失败');
        } finally {
          setSyncing(false);
        }
      },
    });
  };

  const statusColors: Record<number, string> = {
    1: 'green',
    0: 'red',
  };

  const statusTexts: Record<number, string> = {
    1: '正常',
    0: '停用',
  };

  const columns: ProColumns<Department>[] = [
    {
      title: 'ID',
      dataIndex: 'id',
      width: 80,
      search: false,
    },
    {
      title: '钉钉部门ID',
      dataIndex: 'ding_dept_id',
      width: 120,
      search: false,
    },
    {
      title: '部门名称',
      dataIndex: 'name',
      width: 200,
      search: false,
    },
    {
      title: '层级',
      dataIndex: 'level',
      width: 80,
      search: false,
    },
    {
      title: '排序',
      dataIndex: 'order_num',
      width: 80,
      search: false,
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 100,
      search: false,
      render: (_, record) => (
        <Tag color={statusColors[record.status]}>
          {statusTexts[record.status]}
        </Tag>
      ),
    },
    {
      title: '创建时间',
      dataIndex: 'created_at',
      width: 180,
      search: false,
      render: (createdAt: number) => new Date(createdAt * 1000).toLocaleString(),
    },
    {
      title: '更新时间',
      dataIndex: 'updated_at',
      width: 180,
      search: false,
      render: (updatedAt: number) => new Date(updatedAt * 1000).toLocaleString(),
    },
  ];

  // 构建树形结构
  const buildTree = (data: Department[], parentId?: number): Department[] => {
    return data
      .filter(item => {
        // 处理根部门：parent_id 为 null 或 undefined
        if (parentId === undefined || parentId === null) {
          return item.parent_id === null || item.parent_id === undefined;
        }
        return item.parent_id === parentId;
      })
      .sort((a, b) => a.order_num - b.order_num)
      .map(item => ({
        ...item,
        children: buildTree(data, item.id),
      }));
  };

  const treeData = buildTree(departments);

  return (
    <>
      <ProTable<Department>
        headerTitle={
          <Space>
            <ApartmentOutlined />
            部门列表
          </Space>
        }
        rowKey="id"
        columns={columns}
        dataSource={treeData}
        loading={loading}
        search={false}
        pagination={false}
        expandable={{ defaultExpandAllRows: true }}
        toolBarRender={() => [
          syncStatus && (
            <Space key="sync-status">
              {syncStatus.is_running ? (
                <Tag icon={<Spin size="small" />} color="processing">
                  同步中...
                </Tag>
              ) : (
                <Tag color="default">
                  最后同步: {syncStatus.last_sync_at ? new Date(syncStatus.last_sync_at * 1000).toLocaleString() : '未同步'}
                </Tag>
              )}
            </Space>
          ),
          <Button
            key="sync"
            type="primary"
            icon={<SyncOutlined />}
            loading={syncing}
            onClick={handleTriggerSync}
          >
            同步组织架构
          </Button>,
        ]}
      />
    </>
  );
};

export default DepartmentListPage;
