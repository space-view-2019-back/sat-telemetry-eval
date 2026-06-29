import { Input, Space } from 'antd';
import { SearchOutlined } from '@ant-design/icons';

interface PackageSearchProps {
  value: string;
  onChange: (val: string) => void;
  placeholder?: string;
}

const PackageSearch: React.FC<PackageSearchProps> = ({
  value,
  onChange,
  placeholder = '搜索参数...',
}) => {
  return (
    <Space style={{ padding: '8px 0' }}>
      <Input
        prefix={<SearchOutlined />}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        placeholder={placeholder}
        allowClear
        style={{ width: 300 }}
      />
    </Space>
  );
};

export default PackageSearch;
