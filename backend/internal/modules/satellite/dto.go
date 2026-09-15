package satellite

// SatelliteGroupNode 卫星分组节点（级联选择器数据结构）
type SatelliteGroupNode struct {
	Label    string               `json:"label"`
	Value    string               `json:"value"`
	// SatGUID 仅卫星叶节点：G_SATELITE.SATELITE_GUID（日报/判读规则用；value 仍为 SERIALNUM 供遥测订阅）
	SatGUID  string               `json:"satGUID,omitempty"`
	Children []SatelliteGroupNode `json:"children,omitempty"`
}
