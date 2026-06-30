import React, { useEffect, useState, useRef } from 'react';
import { ProTable, ProColumns, ActionType } from '@ant-design/pro-components';
import type { ProFormInstance } from '@ant-design/pro-form';
import { Button, Space, Tag, Popconfirm, Switch, Avatar, message, Modal } from 'antd';
import { PlusOutlined, UserOutlined, SyncOutlined, EditOutlined, ApartmentOutlined } from '@ant-design/icons';
import { queryUsers, deleteUser, toggleUserStatus, syncDingInfo, UserResponse, UserListRequest } from '../api';
import { UserStatus } from '../types';
import CreateUserModal from '../components/CreateUserModal';
import ResetPasswordModal from '../components/ResetPasswordModal';
import UpdatePhoneModal from '../components/UpdatePhoneModal';
import { triggerSync } from '../../dingtalk-sync/api';

const UserListPage: React.FC = () => {
  const actionRef = useRef<ActionType>();
  const formRef = useRef<ProFormInstance>();
  const [loading, setLoading] = useState(false);
  const [dataSource, setDataSource] = useState<UserResponse[]>([]);
  const [total, setTotal] = useState(0);
  const [params, setParams] = useState<UserListRequest>({ page: 1, page_size: 20 });
  const [createModalVisible, setCreateModalVisible] = useState(false);
  const [resetPasswordModalVisible, setResetPasswordModalVisible] = useState(false);
  const [updatePhoneModalVisible, setUpdatePhoneModalVisible] = useState(false);
  const [currentUserId, setCurrentUserId] = useState<number | undefined>();
  const [currentPhone, setCurrentPhone] = useState<string | undefined>();
  const [syncing, setSyncing] = useState(false);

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
    const newStatus = Number(record.status) === UserStatus.Active ? UserStatus.Inactive : UserStatus.Active;
    const actionText = newStatus === UserStatus.Active ? '启用' : '禁用';
    try {
      await toggleUserStatus(record.id, Number(newStatus));
      message.success(`已${actionText}用户 ${record.username}`);
      if (newStatus === UserStatus.Inactive) {
        message.info(`用户 ${record.username} 的所有会话已被注销`);
      }
      fetchUsers();
    } catch (error: any) {
      message.error(error?.message || `${actionText}失败`);
    }
  };

  const handleSyncDingInfo = async (record: UserResponse) => {
    try {
      await syncDingInfo(record.id);
      message.success(`同步用户 ${record.username} 的钉钉信息成功`);
      fetchUsers();
    } catch (error: any) {
      message.error(error?.message || '同步钉钉信息失败');
    }
  };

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
          fetchUsers();
        } catch (error: any) {
          message.error(error?.message || '同步失败');
        } finally {
          setSyncing(false);
        }
      },
    });
  };

  const columns: ProColumns<UserResponse>[] = [
    {
      title: 'ID',
      dataIndex: 'id',
      width: 80,
      search: false,
    },
    {
      title: '用户名/姓名/手机号',
      dataIndex: 'keyword',
      width: 200,
      fieldProps: {
        placeholder: '请输入用户名、姓名或手机号',
      },
      search: {
        transform: (value) => ({ keyword: value }),
      },
      hideInTable: true,
    },
    {
      title: '用户名',
      dataIndex: 'username',
      width: 120,
      search: false,
    },
    {
      title: '姓名',
      dataIndex: 'real_name',
      width: 120,
      search: false,
    },
    // {
    //   title: '邮箱',
    //   dataIndex: 'email',
    //   width: 200,
    //   search: false,
    // },
    {
      title: '手机号',
      dataIndex: 'phone',
      width: 120,
      search: false,
    },
    {
      title: '头像',
      dataIndex: 'avatar',
      width: 80,
      search: false,
      render: (_, record) => (
        <Avatar
          src={record.avatar}
          icon={<UserOutlined />}
          size="small"
        />
      ),
    },
    {
      title: '钉钉ID',
      dataIndex: 'ding_id',
      width: 180,
      search: false,
      render: (dingId: string) => dingId || '-',
    },
    {
      title: '所属部门',
      dataIndex: 'departments',
      width: 300,
      search: false,
      ellipsis: true,
      render: (_, record) => {
        if (record.departments && record.departments.length > 0) {
          return (
            <Space size={[0, 4]} wrap>
              {record.departments.map((dept, index) => (
                <Tag key={index} icon={<ApartmentOutlined />} color="blue">
                  {dept}
                </Tag>
              ))}
            </Space>
          );
        }
        return '-';
      },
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
      width: 320,
      search: false,
      render: (_, record) => (
        <Space>
          <a onClick={() => { setCurrentUserId(record.id); setCurrentPhone(record.phone); setUpdatePhoneModalVisible(true); }}>
            <EditOutlined /> 修改手机号
          </a>
          <a onClick={() => { setCurrentUserId(record.id); setResetPasswordModalVisible(true); }}>重置密码</a>
          {record.phone && (
            <a onClick={() => handleSyncDingInfo(record)}>
              <SyncOutlined /> 同步钉钉
            </a>
          )}
          <Popconfirm title="确定删除？" onConfirm={() => handleDelete(record.id)}>
            <a style={{ color: '#ff4d4f' }}>删除</a>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  // 处理表单值变化，触发查询
  const handleFormValuesChange = (changedValues: any, allValues: any) => {
    const { keyword, status } = allValues;
    setParams({
      ...params,
      page: 1,
      keyword: keyword || undefined,
      status: status !== undefined ? Number(status) : undefined,
    });
  };

  return (
    <>
      <ProTable<UserResponse>
        headerTitle="用户列表"
        rowKey="id"
        columns={columns}
        dataSource={dataSource}
        loading={loading}
        actionRef={actionRef}
        formRef={formRef}
        search={{
          labelWidth: 'auto',
          defaultCollapsed: false,
          submitText: '查询',
          resetText: '重置',
        }}
        form={{
          onValuesChange: handleFormValuesChange,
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
          const { keyword, status, current, pageSize } = searchParams;
          setParams({
            page: current || 1,
            page_size: pageSize || 20,
            keyword: keyword as string,
            status: status !== undefined ? Number(status) : undefined,
          });
          return { success: true };
        }}
        toolBarRender={() => [
          <Button key="sync" icon={<SyncOutlined />} loading={syncing} onClick={handleTriggerSync}>
            同步组织架构
          </Button>,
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
      <UpdatePhoneModal
        visible={updatePhoneModalVisible}
        userId={currentUserId}
        currentPhone={currentPhone}
        onCancel={() => setUpdatePhoneModalVisible(false)}
        onSuccess={() => { setUpdatePhoneModalVisible(false); fetchUsers(); }}
      />
    </>
  );
};

export default UserListPage;
