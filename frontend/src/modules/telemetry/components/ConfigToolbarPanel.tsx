import { Button, Input, List, Tag, Space, Empty, Popconfirm } from 'antd';
import { SettingOutlined, DeleteOutlined, SearchOutlined } from '@ant-design/icons';
import { useState, useMemo } from 'react';
import type { SavedParamGroup } from '../types';

interface ConfigToolbarPanelProps {
  savedGroups: SavedParamGroup[];
  activeGroupId?: string;
  onOpenConfig: () => void;
  onSelectGroup: (group: SavedParamGroup) => void;
  onDeleteGroup: (groupId: string) => void;
}

const ConfigToolbarPanel: React.FC<ConfigToolbarPanelProps> = ({
  savedGroups,
  activeGroupId,
  onOpenConfig,
  onSelectGroup,
  onDeleteGroup,
}) => {
  const [searchText, setSearchText] = useState('');

  const filteredGroups = useMemo(() => {
    if (!searchText) return savedGroups;
    const keyword = searchText.toLowerCase();
    return savedGroups.filter((g) => g.name.toLowerCase().includes(keyword));
  }, [savedGroups, searchText]);

  return (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', padding: 8 }}>
      <Button
        type="primary"
        icon={<SettingOutlined />}
        block
        onClick={onOpenConfig}
        style={{ marginBottom: 12 }}
      >
        参数配置
      </Button>

      <Input
        prefix={<SearchOutlined />}
        placeholder="搜索分组..."
        value={searchText}
        onChange={(e) => setSearchText(e.target.value)}
        allowClear
        size="small"
        style={{ marginBottom: 8 }}
      />

      <div style={{ flex: 1, overflow: 'auto' }}>
        {filteredGroups.length === 0 ? (
          <Empty
            description="暂无保存的分组"
            image={Empty.PRESENTED_IMAGE_SIMPLE}
            style={{ marginTop: 40 }}
          />
        ) : (
          <List
            size="small"
            dataSource={filteredGroups}
            renderItem={(group) => (
              <List.Item
                onClick={() => onSelectGroup(group)}
                style={{
                  cursor: 'pointer',
                  padding: '6px 8px',
                  background: activeGroupId === group.id ? '#e6f4ff' : 'transparent',
                  borderRadius: 4,
                }}
                actions={[
                  <Popconfirm
                    key="delete"
                    title="确定删除该分组？"
                    onConfirm={(e) => {
                      e?.stopPropagation();
                      onDeleteGroup(group.id);
                    }}
                    onCancel={(e) => e?.stopPropagation()}
                  >
                    <Button
                      type="text"
                      size="small"
                      danger
                      icon={<DeleteOutlined />}
                      onClick={(e) => e.stopPropagation()}
                    />
                  </Popconfirm>,
                ]}
              >
                <Space>
                  <span>{group.name}</span>
                  <Tag>{group.satelliteIds.length}星</Tag>
                </Space>
              </List.Item>
            )}
          />
        )}
      </div>
    </div>
  );
};

export default ConfigToolbarPanel;
