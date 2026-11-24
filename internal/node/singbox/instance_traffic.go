package singbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const InstanceTrafficSource = "sing-box.clash.connections"

// InstanceTraffic contains the absolute totals from one successful Clash API sample.
type InstanceTraffic struct {
	NodeID        string    `json:"node_id"`
	Source        string    `json:"source"`
	CoreVersion   string    `json:"core_version"`
	BootID        string    `json:"boot_id"`
	ObservedAt    time.Time `json:"observed_at"`
	UploadBytes   int64     `json:"upload_bytes"`
	DownloadBytes int64     `json:"download_bytes"`
}

// CollectInstanceTraffic uses the configured API and the verified Runtime from
// this snapshot. The post-read check only re-reads the process identity.
func CollectInstanceTraffic(ctx context.Context, nodeID string, runtime Runtime) (*InstanceTraffic, error) {
	return collectInstanceTraffic(ctx, nodeID, runtime, time.Now)
}

func collectInstanceTraffic(ctx context.Context, nodeID string, runtime Runtime, now func() time.Time) (*InstanceTraffic, error) {
	ctx, cancel := context.WithTimeout(ctx, managementReadTimeout)
	defer cancel()
	response, err := getManagement(ctx, runtime.APIAddress, "/connections")
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("sing-box connections API returned HTTP %d", response.StatusCode)
	}
	const maxResponse = 8 << 20
	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponse+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxResponse {
		return nil, errors.New("sing-box connections response exceeds the sample limit")
	}
	var totals struct {
		Upload   *int64 `json:"uploadTotal"`
		Download *int64 `json:"downloadTotal"`
	}
	if err := json.Unmarshal(body, &totals); err != nil || totals.Upload == nil || totals.Download == nil || *totals.Upload < 0 || *totals.Download < 0 {
		return nil, errors.New("invalid sing-box connections totals")
	}
	observedAt := now().UTC()
	pid, err := activePID(ctx)
	if err != nil {
		return nil, err
	}
	bootID, err := processBootID(pid)
	if err != nil {
		return nil, err
	}
	if bootID != runtime.BootID {
		return nil, errors.New("sing-box process changed during traffic sampling")
	}
	return &InstanceTraffic{
		NodeID: nodeID, Source: InstanceTrafficSource, CoreVersion: runtime.Version, BootID: bootID,
		ObservedAt: observedAt, UploadBytes: *totals.Upload, DownloadBytes: *totals.Download,
	}, nil
}
