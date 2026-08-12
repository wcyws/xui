package clients

import "time"

// Client 是 PM04 全局客户端持久化实体。repository 拥有 CreatedAt/UpdatedAt；
// caller 提供 opaque ID 与 VLESS UUID 协议身份。
type Client struct {
	ID        string
	VLESSID   string // VLESS UUID，全局唯一协议身份
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ClientFilter 是 PM04 client 列表过滤 seam；当前无字段，待 filter contract 冻结。
type ClientFilter struct{}

// Binding 是 PM04 节点-客户端绑定。repository 拥有 CreatedAt/UpdatedAt；
// caller 提供 NodeID/ClientID 与 enabled。Inbound 关联待 PM08 inbound contract 冻结后扩展。
type Binding struct {
	NodeID    string
	ClientID  string
	Enabled   bool
	CreatedAt time.Time
	UpdatedAt time.Time
}
