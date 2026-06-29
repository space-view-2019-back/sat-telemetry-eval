package satellite

// SatelliteGroupNode 卫星分组节点（级联选择器数据结构）
type SatelliteGroupNode struct {
	Label    string               `json:"label"`
	Value    string               `json:"value"`
	Children []SatelliteGroupNode `json:"children,omitempty"`
}
