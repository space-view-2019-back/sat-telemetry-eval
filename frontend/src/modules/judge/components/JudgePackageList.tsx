import { Spin, Input, Tabs, Empty } from 'antd';
import { SearchOutlined } from '@ant-design/icons';
import { useEffect, useState, useMemo } from 'react';
import { fetchParaClasses } from '../api';
import type { ParaClassGroup, ParaClassDTO } from '../types';

interface JudgePackageListProps {
  styleCode: string;
  selectedParaClassGUID: string;
  onSelect: (guid: string) => void;
  headerExtra?: React.ReactNode;
}

const JudgePackageList: React.FC<JudgePackageListProps> = ({
  styleCode,
  selectedParaClassGUID,
  onSelect,
  headerExtra,
}) => {
  const [loading, setLoading] = useState(false);
  const [search, setSearch] = useState('');
  const [groups, setGroups] = useState<ParaClassGroup[]>([]);

  useEffect(() => {
    if (!styleCode) {
      setGroups([]);
      return;
    }
    setLoading(true);
    fetchParaClasses(styleCode)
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
          c.className.toLowerCase().includes(search.toLowerCase()),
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
          {group.children.map((pkg: ParaClassDTO) => {
            const isSelected = selectedParaClassGUID === pkg.paraClassGUID;
            return (
              <div
                key={pkg.paraClassGUID}
                onClick={() => onSelect(isSelected ? '' : pkg.paraClassGUID)}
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
                title={`${pkg.className}_${pkg.modifyDesc}`}
              >
                {pkg.className}_{pkg.modifyDesc}
              </div>
            );
          })}
        </div>
      ),
    }));
  }, [filteredGroups, selectedParaClassGUID, onSelect]);

  if (!styleCode) {
    return <Empty description="请选择型号" image={Empty.PRESENTED_IMAGE_SIMPLE} />;
  }

  return (
    <Spin spinning={loading}>
      <div style={{ display: 'flex', flexDirection: 'column', height: '100%' }}>
        <Input
          placeholder="搜索参数包"
          prefix={<SearchOutlined />}
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          allowClear
          style={{ marginBottom: 8 }}
        />
        {headerExtra && <div style={{ marginBottom: 8 }}>{headerExtra}</div>}
        {groups.length === 0 && !loading ? (
          <Empty description="暂无参数包" image={Empty.PRESENTED_IMAGE_SIMPLE} />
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

export default JudgePackageList;