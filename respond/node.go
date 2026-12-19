package respond

type AddedNodeInfo struct {
	AddedNode string            `json:"addednode"`
	Connected *bool             `json:"connected,omitempty"` // 仅当 dns=true（默认）时返回
	Addresses []NodeAddressInfo `json:"addresses,omitempty"` // 仅当 connected=true 时返回
}

type NodeAddressInfo struct {
	Address   string `json:"address"`
	Connected string `json:"connected"` // 取值为 "inbound" 或 "outbound"
}
