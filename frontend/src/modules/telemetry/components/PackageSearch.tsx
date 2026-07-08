import { Input } from "antd";
import { SearchOutlined } from "@ant-design/icons";

interface PackageSearchProps {
  value: string;
  onChange: (val: string) => void;
  placeholder?: string;
}

const PackageSearch: React.FC<PackageSearchProps> = ({
  value,
  onChange,
  placeholder = "搜索包...",
}) => {
  return (
    <Input
      prefix={<SearchOutlined />}
      value={value}
      onChange={(e) => onChange(e.target.value)}
      placeholder={placeholder}
      allowClear
    />
  );
};

export default PackageSearch;
