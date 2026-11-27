//go:build linux

package telemetry

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net"
	"strconv"
	"strings"

	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/node/singbox"
)

const singBoxRuntimeSection = "sing_box"

func parseSingBoxRuntime(fields map[string]json.RawMessage) *NodeObservationSection[*singbox.Runtime] {
	section, err := decodeObservationSection[json.RawMessage](fields, singBoxRuntimeSection)
	result := &NodeObservationSection[*singbox.Runtime]{DurationNS: section.DurationNS}
	invalid := "sing_box.invalid"
	if err != nil || section.DurationNS < 0 {
		result.DurationNS = 0
		result.Error = &invalid
		return result
	}
	if section.Error != nil {
		code := "sing_box.runtime_unavailable"
		result.Error = &code
		return result
	}
	var value *singbox.Runtime
	if err := json.Unmarshal(section.Value, &value); err != nil || !validSingBoxRuntime(value) {
		result.Error = &invalid
		return result
	}
	result.Value = value
	return result
}

func validSingBoxRuntime(value *singbox.Runtime) bool {
	if value == nil || value.PID <= 0 || !catalog.IsSingBoxManagedVersion(value.Version) {
		return false
	}
	pid, ticks, ok := strings.Cut(value.BootID, ":")
	start, err := strconv.ParseUint(ticks, 10, 64)
	if !ok || pid != strconv.Itoa(value.PID) || err != nil || start == 0 || ticks != strconv.FormatUint(start, 10) {
		return false
	}
	if len(value.ConfigSHA256) != sha256.Size*2 {
		return false
	}
	if _, err := hex.DecodeString(value.ConfigSHA256); err != nil || !validSingBoxLoopback(value.APIAddress) {
		return false
	}
	// Only the native Node assets can prove the managed runtime. The
	// Controller's musl checker is not a Node runtime source.
	for _, arch := range []string{"amd64", "arm64"} {
		if asset, ok := catalog.LookupAsset(catalog.SingBox, value.Version, arch); ok && value.BinarySHA256 == asset.BinarySHA256 {
			return true
		}
	}
	return false
}

// Match the Node Agent's explicit loopback host:port configuration contract.
func validSingBoxLoopback(address string) bool {
	host, portText, err := net.SplitHostPort(address)
	if err != nil || strings.TrimSpace(address) != address {
		return false
	}
	port, err := strconv.Atoi(portText)
	if err != nil || port < 1 || port > 65535 {
		return false
	}
	return strings.EqualFold(host, "localhost") || net.ParseIP(host).IsLoopback()
}

func projectSingBoxRuntime(target string, observation NodeObservation) *nodes.ObservationSection[*nodes.ObservedSingBoxRuntime] {
	runtime := observation.SingBoxRuntime
	if runtime == nil {
		return nil
	}
	section := safeSection[*nodes.ObservedSingBoxRuntime](nil, runtime.DurationNS, runtime.Error)
	if runtime.Error != nil {
		return &section
	}
	// The same snapshot's bound NodeID and configured Core survive a failed
	// health probe. Neither its clock nor its readiness establishes runtime.
	health := observation.ManagementHealth
	if health == nil || health.DurationNS < 0 ||
		(health.Error != nil && *health.Error != "management_health.probe_unavailable") ||
		health.Value.NodeID != target || health.Value.Health.CoreType != singbox.Type {
		code := "identity_unavailable"
		section.Error = &code
		return &section
	}
	value := runtime.Value
	if instance := observation.SingBoxInstanceTraffic; instance != nil && instance.Error == nil &&
		(instance.Value.CoreVersion != value.Version || instance.Value.BootID != value.BootID) {
		code := "generation_mismatch"
		section.Error = &code
		return &section
	}
	section.Value = &nodes.ObservedSingBoxRuntime{NodeID: target, Source: singBoxRuntimeSection, CoreVersion: value.Version}
	return &section
}
