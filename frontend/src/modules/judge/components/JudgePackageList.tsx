import { Spin, Input, Tabs, Empty } from 'antd';
import { SearchOutlined } from '@ant-design/icons';
import { useEffect, useState, useMemo, useRef } from 'react';
import { fetchParaClasses } from '../api';
import type { ParaClassGroup, ParaClassDTO } from '../types';

interface JudgePackageListProps {
  styleCode: string;
  selectedParaClassGUID: string;
  onSelect: (guid: string) => void;
  headerExtra?: React.ReactNode;
  /** 加载完成后若尚无选中，自动选中默认参数包（弹窗默认按包过滤用） */
  autoSelectFirst?: boolean;
  /** autoSelectFirst 优先的系统分类代号（如"星上"）；缺省或无匹配时取第一个非空分类 */
  defaultSysClassCode?: string;
  /** 参数包加载结束（成功或失败）回调，供调用方解除"等待默认包"等挂起状态 */
  onLoaded?: () => void;
}

const JudgePackageList: React.FC<JudgePackageListProps> = ({
  styleCode,
  selectedParaClassGUID,
  onSelect,
  headerExtra,
  autoSelectFirst = false,
  defaultSysClassCode,
  onLoaded,
}) => {
  const [loading, setLoading] = useState(false);
  const [search, setSearch] = useState('');
  const [groups, setGroups] = useState<ParaClassGroup[]>([]);
  // 受控激活 tab：加载后按"优先分类 > 第一个分类"定位，用户可自由切换
  const [activeKey, setActiveKey] = useState('');

  // 最新选中值（异步加载完成时判断用，避免闭包过期；加载期间用户无从操作，不会误覆盖）
  const selectedGuidRef = useRef(selectedParaClassGUID);
  useEffect(() => {
    selectedGuidRef.current = selectedParaClassGUID;
  }, [selectedParaClassGUID]);

  useEffect(() => {
    if (!styleCode) {
      setGroups([]);
      setActiveKey('');
      return;
    }
    setLoading(true);
    setActiveKey('');
    fetchParaClasses(styleCode)
      .then((data) => {
        const list = data || [];
        setGroups(list);
        // 默认定位：优先 defaultSysClassCode 指定的系统分类（如"星上"），否则第一个分类
        const preferred = list.find(
          (g) => g.sysClassCode === defaultSysClassCode && g.children.length > 0,
        );
        setActiveKey((prev) => prev || preferred?.sysClassGUID || list[0]?.sysClassGUID || '');
        // 默认选中该分类下的第一个参数包（仅当前无选中时生效）
        if (autoSelectFirst && !selectedGuidRef.current) {
          const group = preferred || list.find((g) => g.children.length > 0);
          const first = group?.children[0];
          if (first) onSelect(first.paraClassGUID);
        }
      })
      .catch(() => setGroups([]))
      .finally(() => {
        setLoading(false);
        onLoaded?.();
      });
    // onSelect/onLoaded/autoSelectFirst/defaultSysClassCode 由调用方保证稳定或常量，不纳入依赖避免重复拉取
    // eslint-disable-next-line react-hooks/exhaustive-deps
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
            activeKey={activeKey || undefined}
            onChange={setActiveKey}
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