// SPDX-License-Identifier: GPL-3.0-only
// Adapted 2026-10-21 from MHSanaei/3x-ui commit
// 2730e4d071ae7d05225d44930463fccfa89b630e,
// internal/web/service/integration/warp.go:41-135,269-304.
// Changes: caller context, explicit account, direct client, safe errors and
// typed return; upstream global SetWarp/Plus/rotation are not transplanted.
// The original license is preserved in LICENSE.3x-ui.
package warp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"

	derr "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	warpAPIBase     = "https://api.cloudflareclient.com/v0a4005"
	warpClientVer   = "a-6.30-3596"
	maxResponseSize = 10 << 20
)

func (s *Service) register(ctx context.Context, secretKey, publicKey string) (WARPParameters, error) {
	hostName, _ := os.Hostname()
	reqBody, err := json.Marshal(map[string]any{
		"key":  publicKey,
		"tos":  time.Now().UTC().Format("2006-01-02T15:04:05.000Z"),
		"type": "PC", "model": "x-ui", "name": hostName,
	})
	if err != nil {
		return WARPParameters{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, warpAPIBase+"/reg", bytes.NewReader(reqBody))
	if err != nil {
		return WARPParameters{}, unavailable(Generate, "request", 0, err)
	}
	req.Header.Set("CF-Client-Version", warpClientVer)
	req.Header.Set("Content-Type", "application/json")
	body, err := s.doWarpRequest(req, Generate)
	if err != nil {
		return WARPParameters{}, err
	}
	var rsp map[string]any
	if err := json.Unmarshal(body, &rsp); err != nil {
		return WARPParameters{}, unavailable(Generate, "json", 0, err)
	}
	deviceID, ok := rsp["id"].(string)
	if !ok || deviceID == "" {
		return WARPParameters{}, unavailable(Generate, "incomplete account", 0, nil)
	}
	token, ok := rsp["token"].(string)
	if !ok || token == "" {
		return WARPParameters{}, unavailable(Generate, "incomplete account", 0, nil)
	}
	account, ok := rsp["account"].(map[string]any)
	if !ok {
		return WARPParameters{}, unavailable(Generate, "incomplete account", 0, nil)
	}
	license, ok := account["license"].(string)
	if !ok {
		return WARPParameters{}, unavailable(Generate, "incomplete account", 0, nil)
	}
	return parameters(Generate, Account{DeviceID: deviceID, AccessToken: token, PrivateKey: secretKey, LicenseKey: license}, rsp)
}

func (s *Service) getConfig(ctx context.Context, input Input) (WARPParameters, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, warpAPIBase+"/reg/"+url.PathEscape(input.DeviceID), nil)
	if err != nil {
		return WARPParameters{}, unavailable(Import, "request", 0, err)
	}
	req.Header.Set("Authorization", "Bearer "+input.AccessToken)
	body, err := s.doWarpRequest(req, Import)
	if err != nil {
		return WARPParameters{}, err
	}
	var rsp map[string]any
	if err := json.Unmarshal(body, &rsp); err != nil {
		return WARPParameters{}, unavailable(Import, "json", 0, err)
	}
	account := Account{DeviceID: input.DeviceID, AccessToken: input.AccessToken, PrivateKey: input.PrivateKey}
	if source, ok := rsp["account"].(map[string]any); ok {
		account.LicenseKey, _ = source["license"].(string)
	}
	return parameters(Import, account, rsp)
}

func (s *Service) doWarpRequest(req *http.Request, source Source) ([]byte, error) {
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, unavailable(source, "transport", 0, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseSize))
	if err != nil {
		return nil, unavailable(source, "read", resp.StatusCode, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, unavailable(source, "http", resp.StatusCode, nil)
	}
	return body, nil
}

// safeCause retains errors.Is/As without formatting URL, credentials or raw
// upstream errors when the enclosing DomainError is logged.
type safeCause struct{ cause error }

func (e safeCause) Error() string { return "upstream cause retained" }
func (e safeCause) Unwrap() error { return e.cause }

func unavailable(source Source, category string, status int, cause error) error {
	message := "WARP " + string(source) + ": " + category
	if status != 0 {
		message += fmt.Sprintf(" (HTTP %d)", status)
	}
	err := derr.New(derr.CodeUnavailable, message)
	if cause != nil {
		err = err.WithWrap(safeCause{cause})
	}
	return err
}
