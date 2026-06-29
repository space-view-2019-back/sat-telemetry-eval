// 卫星级联选择器节点
export interface SatelliteGroupNode {
  label: string;
  value: string;
  children?: SatelliteGroupNode[];
}

// 卫星信息
export interface Satellite {
  id: string;
  name: string;
  code: string;
  serialNum: number;
  dbName: string;
}
