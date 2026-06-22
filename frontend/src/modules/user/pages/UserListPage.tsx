import React, { useEffect, useState, useRef } from 'react';
import { ProTable, ProColumns, ActionType } from '@ant-design/pro-table';
import { Button, Space, Tag, Popconfirm, Switch, message } from 'antd';
import { PlusOutlined } from '@ant-design/icons';
import { queryUsers, deleteUser, toggleUserStatus, UserResponse, UserListRequest } from '../api';
import { UserStatus } from '../types';
import CreateUserModal from '../components/CreateUserModal';
import ResetPasswordModal from '../components/ResetPasswordModal';

const UserListPage: React.FC = () => {
  const actionRef = useRef<ActionType>();
  const [loading, setLoading] = useState(false);
  const [dataSource, setDataSource] = useState<UserResponse[]>([]);
  const [total, setTotal] = useState(0);
  const [params, setParams] = useState<UserListRequest>({ page: 1, page_size: 20 });
  const [createModalVisible, setCreateModalVisible] = useState(false);
  const [resetPasswordModalVisible, setResetPasswordModalVisible] = useState(false);
  const [currentUserId, setCurrentUserId] = useState<number | undefined>();

  const fetchUsers = async () => {
    setLoading(true);
    try {
      const result = await queryUsers(params);
      setDataSource(result.list);
      setTotal(result.total);
    } catch (error) {
      message.error('获取用户列表失败');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchUsers();
  }, [params]);

  const handleDelete = async (id: number) => {
    try {
      await deleteUser(id);
      message.success('删除成功');
      fetchUsers();
    } catch (error) {
      message.error('删除失败');
    }
  };

  const handleToggleStatus = async (record: UserResponse) => {
    const newStatus = record.status === UserStatus.Active ? UserStatus.Inactive : UserStatus.Active;
    const actionText = newStatus === UserStatus.Active ? '启用' : '禁用';
    try {
      await toggleUserStatus(record.id, newStatus);
      message.success(`已${actionText}用户 ${record.username}`);
      if (newStatus === UserStatus.Inactive) {
        message.info(`用户 ${record.username} 的所有会话已被注销`);
      }
      fetchUsers();
    } catch (error) {
      message.error(`${actionText}失败`);
    }
  };

  const columns: ProColumns<UserResponse>[] = [
    {
      title: 'ID',
      dataIndex: 'id',
      width: 80,
      search: false,
    },
    {
      title: '用户名',
      dataIndex: 'username',
      width: 120,
    },
    {
      title: '姓名',
      dataIndex: 'real_name',
      width: 120,
    },
    {
      title: '邮箱',
      dataIndex: 'email',
      width: 200,
      search: false,
    },
    {
      title: '手机号',
      dataIndex: 'phone',
      width: 120,
      search: false,
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 120,
      valueType: 'select',
      valueEnum: {
        1: { text: '正常', status: 'Success' },
        0: { text: '禁用', status: 'Error' },
      },
      render: (_, record) => (
        <Switch
          checked={record.status === UserStatus.Active}
          checkedChildren="正常"
          unCheckedChildren="禁用"
          onChange={() => handleToggleStatus(record)}
        />
      ),
    },
    {
      title: '最后登录',
      dataIndex: 'last_login_at',
      width: 180,
      search: false,
      render: (lastLoginAt: number) => (
        lastLoginAt ? new Date(lastLoginAt * 1000).toLocaleString() : '-'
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
      title: '操作',
      width: 200,
      search: false,
      render: (_, record) => (
        <Space>
          <a onClick={() => { setCurrentUserId(record.id); setResetPasswordModalVisible(true); }}>重置密码</a>
          <Popconfirm title="确定删除？" onConfirm={() => handleDelete(record.id)}>
            <a style={{ color: '#ff4d4f' }}>删除</a>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <>
      <ProTable<UserResponse>
        headerTitle="用户列表"
        rowKey="id"
        columns={columns}
        dataSource={dataSource}
        loading={loading}
        actionRef={actionRef}
        search={{
          labelWidth: 'auto',
          defaultCollapsed: false,
        }}
        pagination={{
          total,
          current: params.page,
          pageSize: params.page_size,
          showSizeChanger: true,
          showTotal: (total) => `共 ${total} 条`,
          onChange: (page, pageSize) => setParams({ ...params, page, page_size: pageSize }),
        }}
        request={async (searchParams) => {
          // ProTable 的 request 回调用于搜索
          const { username, real_name, status, current, pageSize } = searchParams;
          setParams({
            page: current || 1,
            page_size: pageSize || 20,
            username: username as string,
            real_name: real_name as string,
            status: status !== undefined ? Number(status) : undefined,
          });
          return { success: true };
        }}
        toolBarRender={() => [
          <Button type="primary" key="create" onClick={() => setCreateModalVisible(true)}>
            <PlusOutlined /> 新建
          </Button>,
        ]}
      />
      <CreateUserModal
        visible={createModalVisible}
        onCancel={() => setCreateModalVisible(false)}
        onSuccess={() => { setCreateModalVisible(false); fetchUsers(); }}
      />
      <ResetPasswordModal
        visible={resetPasswordModalVisible}
        userId={currentUserId}
        onCancel={() => setResetPasswordModalVisible(false)}
        onSuccess={() => { setResetPasswordModalVisible(false); }}
      />
    </>
  );
};

export default UserListPage;
