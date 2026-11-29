package coreversions

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
)

// InstallPlan is shared by the Controller, Node CLI and Agent. The legacy
// Xray wire has no core_type; its field order and plan ID remain unchanged.
type InstallPlan struct {
	NodeID       string           `json:"node_id"`
	Version      string           `json:"version"`
	ReleaseID    int64            `json:"release_id"`
	SourceCommit string           `json:"source_commit"`
	PlanID       string           `json:"plan_id"`
	Assets       map[string]Asset `json:"assets"`
	CoreType     string           `json:"core_type,omitempty"`
}

// TargetCore interprets the original Xray plan and the explicitly selected Core.
func (p InstallPlan) TargetCore() string {
	if p.CoreType == "" {
		return Xray
	}
	return p.CoreType
}

type XrayInstallPlan = InstallPlan

func BuildXrayInstallPlan(nodeID, version string) (XrayInstallPlan, error) {
	return BuildInstallPlan(nodeID, Xray, version)
}

func BuildInstallPlan(nodeID, coreType, version string) (InstallPlan, error) {
	entry, ok := lookup(coreType, version)
	if !ok {
		return InstallPlan{}, errors.New("unsupported exact Core target")
	}
	plan := InstallPlan{
		NodeID:       nodeID,
		Version:      entry.Version,
		ReleaseID:    entry.ReleaseID,
		SourceCommit: entry.SourceCommit,
		Assets:       make(map[string]Asset, 2),
	}
	// Native Node archives are distinct from Controller-only musl assets.
	for _, arch := range []string{"amd64", "arm64"} {
		asset, ok := entry.Assets[arch]
		if !ok {
			return InstallPlan{}, errors.New("missing native Core asset")
		}
		plan.Assets[arch] = asset
	}
	if coreType != Xray {
		plan.CoreType = coreType
	}
	raw, err := json.Marshal(plan)
	if err != nil {
		return InstallPlan{}, err
	}
	sum := sha256.Sum256(raw)
	plan.PlanID = hex.EncodeToString(sum[:])
	return plan, nil
}

// InstallReceipt preserves the existing Task/CLI/Agent wire for either Core.
type InstallReceipt struct {
	NodeID        string  `json:"node_id"`
	CoreType      string  `json:"core_type"`
	Version       string  `json:"version"`
	ReleaseID     int64   `json:"release_id"`
	SourceCommit  string  `json:"source_commit"`
	PlanID        string  `json:"plan_id"`
	Phase         string  `json:"phase"`
	Outcome       string  `json:"outcome"`
	Architecture  *string `json:"architecture"`
	ArchiveSHA256 *string `json:"archive_sha256"`
	BinaryPath    *string `json:"binary_path"`
	BinarySHA256  *string `json:"binary_sha256"`
	ActualVersion *string `json:"actual_version"`
	Installed     *bool   `json:"installed"`
	SSHExitCode   *int    `json:"ssh_exit_code"`
	ErrorCode     *string `json:"error_code"`
}
