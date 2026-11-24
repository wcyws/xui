//go:build linux

package telemetry

import (
	"encoding/json"
	"strings"
	"time"

	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
	"github.com/wcyws/xui/internal/node/singbox"
)

const singBoxInstanceTrafficSection = "sing_box_instance_traffic"

type instanceTrafficWire struct {
	NodeID        string `json:"node_id"`
	Source        string `json:"source"`
	CoreVersion   string `json:"core_version"`
	BootID        string `json:"boot_id"`
	ObservedAt    string `json:"observed_at"`
	UploadBytes   *int64 `json:"upload_bytes"`
	DownloadBytes *int64 `json:"download_bytes"`
}

func parseSingBoxInstanceTraffic(fields map[string]json.RawMessage) *NodeObservationSection[*singbox.InstanceTraffic] {
	section, err := decodeObservationSection[*instanceTrafficWire](fields, singBoxInstanceTrafficSection)
	result := &NodeObservationSection[*singbox.InstanceTraffic]{DurationNS: section.DurationNS}
	invalid := "sing_box_instance_traffic.invalid"
	if err != nil || section.DurationNS < 0 {
		result.DurationNS = 0
		result.Error = &invalid
		return result
	}
	if section.Error != nil {
		code := "sing_box_instance_traffic.read_failed"
		result.Error = &code
		return result
	}
	v := section.Value
	if v == nil || strings.TrimSpace(v.NodeID) == "" || strings.TrimSpace(v.BootID) == "" || v.Source != singbox.InstanceTrafficSource ||
		v.UploadBytes == nil || v.DownloadBytes == nil || *v.UploadBytes < 0 || *v.DownloadBytes < 0 {
		result.Error = &invalid
		return result
	}
	_, supported := catalog.Lookup(catalog.SingBox, v.CoreVersion)
	at, err := time.Parse(time.RFC3339Nano, v.ObservedAt)
	if !supported || err != nil || at.IsZero() || v.ObservedAt != at.UTC().Format(time.RFC3339Nano) {
		result.Error = &invalid
		return result
	}
	result.Value = &singbox.InstanceTraffic{
		NodeID: v.NodeID, Source: v.Source, CoreVersion: v.CoreVersion, BootID: v.BootID,
		ObservedAt: at, UploadBytes: *v.UploadBytes, DownloadBytes: *v.DownloadBytes,
	}
	return result
}
