// Package warp prepares account-associated WireGuard parameters in memory.
package warp

import "github.com/wcyws/xui/internal/xraymodel/outbound"

type Source string

const (
	Generate Source = "generate"
	Import   Source = "import"
)

type Input struct {
	Source      Source
	DeviceID    string
	AccessToken string
	PrivateKey  string
}

// Account is sensitive: it is returned to the administrator, never persisted
// by this service. Only the derived WireGuard arm belongs in the Draft.
type Account struct {
	DeviceID    string `json:"device_id"`
	AccessToken string `json:"access_token"`
	PrivateKey  string `json:"private_key"`
	LicenseKey  string `json:"license_key"`
	ClientID    string `json:"client_id"`
}

type WARPParameters struct {
	Account   Account                  `json:"account"`
	WireGuard outbound.WireGuardConfig `json:"wireguard"`
}
