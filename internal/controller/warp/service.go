// SPDX-License-Identifier: GPL-3.0-only
// The parameter mapping is adapted 2026-10-21 from MHSanaei/3x-ui
// 2730e4d071ae7d05225d44930463fccfa89b630e,
// frontend/src/pages/xray/overrides/WarpModal.tsx:53-66,128-158.
// Changes: same-response completeness checks and existing XUI typed arm;
// no fixed tag, final JSON serializer or global settings. See LICENSE.3x-ui.
package warp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
)

type Service struct{ client *http.Client }

// NewService constructs the single direct client; it performs no network I/O.
func NewService() *Service {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	return &Service{client: &http.Client{
		Timeout: 15 * time.Second, Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// PrepareWARPParameters performs one explicit register or account GET. It has
// no database, SSH, compilation, application or remote account cleanup side effect.
func (s *Service) PrepareWARPParameters(ctx context.Context, input Input) (WARPParameters, error) {
	switch input.Source {
	case Generate:
		pair, err := security.GenerateRealityKeyPair()
		if err != nil {
			return WARPParameters{}, err
		}
		private, err := base64.RawURLEncoding.DecodeString(pair.PrivateKey)
		if err != nil {
			return WARPParameters{}, err
		}
		public, err := base64.RawURLEncoding.DecodeString(pair.PublicKey)
		if err != nil {
			return WARPParameters{}, err
		}
		return s.register(ctx, base64.StdEncoding.EncodeToString(private), base64.StdEncoding.EncodeToString(public))
	case Import:
		if strings.TrimSpace(input.DeviceID) == "" || strings.TrimSpace(input.AccessToken) == "" || strings.TrimSpace(input.PrivateKey) == "" {
			return WARPParameters{}, derr.New(derr.CodeInvalid, "device_id, access_token and private_key are required")
		}
		return s.getConfig(ctx, input)
	default:
		return WARPParameters{}, derr.New(derr.CodeInvalid, "WARP source is invalid")
	}
}

func parameters(source Source, account Account, response map[string]any) (WARPParameters, error) {
	// Decode only this response's config. No global account/config cache or
	// cross-response client_id fallback participates in the mapping.
	var config struct {
		ClientID  string `json:"client_id"`
		Interface struct {
			Addresses struct{ V4, V6 string } `json:"addresses"`
		} `json:"interface"`
		Peers []struct {
			PublicKey string                `json:"public_key"`
			Endpoint  struct{ Host string } `json:"endpoint"`
		} `json:"peers"`
	}
	raw, err := json.Marshal(response["config"])
	if err != nil {
		return WARPParameters{}, unavailable(source, "config", 0, err)
	}
	if err := json.Unmarshal(raw, &config); err != nil {
		return WARPParameters{}, unavailable(source, "config", 0, err)
	}
	if len(config.Peers) == 0 || strings.TrimSpace(config.Peers[0].PublicKey) == "" || strings.TrimSpace(config.Peers[0].Endpoint.Host) == "" {
		return WARPParameters{}, unavailable(source, "incomplete config", 0, nil)
	}
	var addresses []string
	if config.Interface.Addresses.V4 != "" {
		addresses = append(addresses, config.Interface.Addresses.V4+"/32")
	}
	if config.Interface.Addresses.V6 != "" {
		addresses = append(addresses, config.Interface.Addresses.V6+"/128")
	}
	reserved, err := base64.StdEncoding.DecodeString(config.ClientID)
	if len(addresses) == 0 || err != nil || len(reserved) != 3 {
		return WARPParameters{}, unavailable(source, "incomplete config", 0, err)
	}
	account.ClientID = config.ClientID
	return WARPParameters{Account: account, WireGuard: outbound.WireGuardConfig{
		PrivateKey: account.PrivateKey, Addresses: addresses,
		Peers:    []outbound.WireGuardPeerConfig{{PublicKey: config.Peers[0].PublicKey, Endpoint: config.Peers[0].Endpoint.Host}},
		Reserved: reserved, MTU: 1420, NoKernelTun: true, DomainStrategy: "ForceIPv4v6",
	}}, nil
}
