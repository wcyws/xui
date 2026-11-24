package coreversions

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"maps"
)

// XrayInstallPlan is the existing private Xray install wire shared by the
// Controller, Node CLI and Agent. Field order is part of the plan ID.
type XrayInstallPlan struct {
	NodeID       string           `json:"node_id"`
	Version      string           `json:"version"`
	ReleaseID    int64            `json:"release_id"`
	SourceCommit string           `json:"source_commit"`
	PlanID       string           `json:"plan_id"`
	Assets       map[string]Asset `json:"assets"`
}

func BuildXrayInstallPlan(nodeID, version string) (XrayInstallPlan, error) {
	entry, ok := lookup(Xray, version)
	if !ok {
		return XrayInstallPlan{}, errors.New("unsupported exact Core target")
	}
	plan := XrayInstallPlan{
		NodeID:       nodeID,
		Version:      entry.Version,
		ReleaseID:    entry.ReleaseID,
		SourceCommit: entry.SourceCommit,
		Assets:       maps.Clone(entry.Assets),
	}
	raw, err := json.Marshal(plan)
	if err != nil {
		return XrayInstallPlan{}, err
	}
	sum := sha256.Sum256(raw)
	plan.PlanID = hex.EncodeToString(sum[:])
	return plan, nil
}
