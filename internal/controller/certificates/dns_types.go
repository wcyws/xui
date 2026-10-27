package certificates

import "time"

type DNSRecord struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	Content   string `json:"content"`
	TTL       int64  `json:"ttl"`
	Proxied   bool   `json:"proxied"`
	Proxiable bool   `json:"proxiable"`
}
type DNSRecords struct {
	NodeID     string      `json:"node_id"`
	ProviderID string      `json:"provider_id"`
	HostnameID string      `json:"hostname_id"`
	FQDN       string      `json:"fqdn"`
	ZoneID     string      `json:"zone_id"`
	ZoneName   string      `json:"zone_name"`
	Records    []DNSRecord `json:"records"`
	ReadAt     time.Time   `json:"read_at"`
}
type DNSUpsertInput struct {
	RecordID string `json:"record_id,omitempty"`
	Type     string `json:"type"`
	Content  string `json:"content"`
	TTL      *int64 `json:"ttl"`
	Proxied  *bool  `json:"proxied"`
}
type DNSProxyInput struct {
	Proxied *bool `json:"proxied"`
}
type DNSRequested struct {
	RecordID string `json:"record_id,omitempty"`
	Type     string `json:"type,omitempty"`
	Content  string `json:"content,omitempty"`
	TTL      *int64 `json:"ttl,omitempty"`
	Proxied  bool   `json:"proxied"`
}
type DNSTaskResult struct {
	NodeID       string       `json:"node_id"`
	ProviderID   string       `json:"provider_id"`
	HostnameID   string       `json:"hostname_id"`
	FQDN         string       `json:"fqdn"`
	ZoneID       string       `json:"zone_id"`
	ZoneName     string       `json:"zone_name"`
	Operation    string       `json:"operation"`
	Requested    DNSRequested `json:"requested"`
	Before       *DNSRecord   `json:"before"`
	Mutation     *DNSRecord   `json:"mutation"`
	Observed     *DNSRecord   `json:"observed"`
	ReadAt       *time.Time   `json:"read_at"`
	Outcome      string       `json:"outcome"`
	Phase        string       `json:"phase"`
	ErrorCode    string       `json:"error_code,omitempty"`
	CFErrorCodes []int64      `json:"cf_error_codes"`
	HTTPStatus   *int         `json:"http_status"`
}
