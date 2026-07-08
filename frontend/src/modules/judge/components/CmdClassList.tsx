import { Spin, Input, Tabs, Empty } from 'antd';
import { SearchOutlined } from '@ant-design/icons';
import { useEffect, useState, useMemo } from 'react';
import { fetchCmdClasses } from '../api';
import type { CmdClassGroup, CmdClassDTO } from '../types';

interface CmdClassListProps {
  styleCode: string;
  selectedCmdClassGUID: string;
  onSelect: (guid: string) => void;
  headerExtra?: React.ReactNode;
}

const CmdClassList: React.FC<CmdClassListProps> = ({
  styleCode,
  selectedCmdClassGUID,
  onSelect,
  headerExtra,
}) => {
  const [loading, setLoading] = useState(false);
  const [search, setSearch] = useState('');
  const [groups, setGroups] = useState<CmdClassGroup[]>([]);

  useEffect(() => {
    if (!styleCode) {
      setGroups([]);
      return;
    }
    setLoading(true);
    fetchCmdClasses(styleCode)
      .then((data) => setGroups(data || []))
      .catch(() => setGroups([]))
      .finally(() => setLoading(false));
  }, [styleCode]);

  const filteredGroups = useMemo(() => {
    if (!search) return groups;
    return groups
      .map((g) => ({
        ...g,
        children: g.children.filter((c) =>
          `${c.className}_${c.otherName}`.toLowerCase().includes(search.toLowerCase()),
        ),
      }))
      .filter((g) => g.children.length > 0);
  }, [groups, search]);

  const tabItems = useMemo(() => {
    return filteredGroups.map((group) => ({
      key: group.sysClassGUID,
      label: group.sysClassCode,
      children: (
        <div style={{ maxHeight: 400, overflow: 'auto' }}>
          {group.children.map((pkg: CmdClassDTO) => {
            const isSelected = selectedCmdClassGUID === pkg.cmdClassGUID;
            return (
              <div
                key={pkg.cmdClassGUID}
                onClick={() => onSelect(isSelected ? '' : pkg.cmdClassGUID)}
                style={{
                  padding: '8px 12px',
                  cursor: 'pointer',
                  borderRight: isSelected ? '2px solid #1890ff' : '2px solid transparent',
                  color: isSelected ? '#1890ff' : '#333',
                  backgroundColor: isSelected ? '#e6f7ff' : 'transparent',
                  transition: 'all 0.2s',
                  overflow: 'hidden',
                  textOverflow: 'ellipsis',
                  whiteSpace: 'nowrap',
                }}
                title={`${pkg.className}_${pkg.otherName}`}
              >
                {pkg.className}_{pkg.otherName}
              </div>
            );
          })}
        </div>
      ),
    }));
  }, [filteredGroups, selectedCmdClassGUID, onSelect]);

  if (!styleCode) {
    return <Empty description="请选择型号" image={Empty.PRESENTED_IMAGE_SIMPLE} />;
  }

  return (
    <Spin spinning={loading}>
      <div style={{ display: 'flex', flexDirection: 'column', height: '100%' }}>
        <Input
          placeholder="搜索指令分类"
          prefix={<SearchOutlined />}
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          allowClear
          style={{ marginBottom: 8 }}
        />
        {headerExtra && <div style={{ marginBottom: 8 }}>{headerExtra}</div>}
        {groups.length === 0 && !loading ? (
          <Empty description="暂无指令分类" image={Empty.PRESENTED_IMAGE_SIMPLE} />
        ) : (
          <Tabs
            items={tabItems}
            size="small"
            style={{ flex: 1, overflow: 'hidden' }}
            tabBarStyle={{ marginBottom: 0 }}
          />
        )}
      </div>
    </Spin>
  );
};

export default CmdClassList;