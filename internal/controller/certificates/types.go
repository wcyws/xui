package certificates

import (
	"time"

	"github.com/wcyws/xui/internal/controller/drafts"
)

type HostnameBindingInput struct {
	HostnameID       string `json:"hostname_id"`
	ProfileID        string `json:"profile_id"`
	CertificateIndex *int   `json:"certificate_index"`
}

type CFXHTTPPresetInput struct {
	HostnameID        string   `json:"hostname_id"`
	ProfileID         string   `json:"profile_id"`
	InboundID         string   `json:"inbound_id"`
	Tag               string   `json:"tag"`
	Listen            string   `json:"listen"`
	Port              int      `json:"port"`
	DefaultOutboundID string   `json:"default_outbound_id"`
	Decryption        string   `json:"decryption"`
	Flow              string   `json:"flow"`
	Path              string   `json:"path"`
	Mode              string   `json:"mode"`
	ALPN              []string `json:"alpn"`
	MinVersion        string   `json:"min_version"`
	MaxVersion        string   `json:"max_version"`
}

type CFXHTTPPreset struct {
	NodeID     string               `json:"node_id"`
	HostnameID string               `json:"hostname_id"`
	ProfileID  string               `json:"profile_id"`
	FQDN       string               `json:"fqdn"`
	Inbound    drafts.InboundConfig `json:"inbound"`
}

// Provider is internal persistence data; HTTP uses ProviderView exclusively.
type Provider struct {
	ID, Name, ZoneID     string
	EncryptedToken       []byte
	CreatedAt, UpdatedAt time.Time
}
type ProviderView struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	ZoneID    string    `json:"zone_id"`
	HasToken  bool      `json:"has_token"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
type Hostname struct {
	ID         string    `json:"id"`
	NodeID     string    `json:"node_id"`
	ProviderID string    `json:"provider_id"`
	FQDN       string    `json:"fqdn"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
type HostnameFilter struct{ NodeID, ProviderID string }
type Profile struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	HostnameID      string    `json:"hostname_id"`
	NodeID          string    `json:"node_id"`
	CADirectory     string    `json:"ca_directory"`
	AccountEmail    *string   `json:"account_email"`
	CertificatePath string    `json:"certificate_path"`
	PrivateKeyPath  string    `json:"private_key_path"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
type CreateProviderInput struct {
	Name   string `json:"name"`
	ZoneID string `json:"zone_id"`
	Token  string `json:"token"`
}
type CreateHostnameInput struct {
	NodeID     string `json:"node_id"`
	ProviderID string `json:"provider_id"`
	FQDN       string `json:"fqdn"`
}
type CreateProfileInput struct {
	Name            string  `json:"name"`
	HostnameID      string  `json:"hostname_id"`
	CADirectory     string  `json:"ca_directory"`
	AccountEmail    *string `json:"account_email"`
	CertificatePath string  `json:"certificate_path"`
	PrivateKeyPath  string  `json:"private_key_path"`
}
