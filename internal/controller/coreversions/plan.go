package coreversions

import (
	"encoding/json"

	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

type Asset = catalog.Asset
type Plan = catalog.XrayInstallPlan

func BuildPlan(node, version string) (Plan, error) {
	v, err := NormalizeVersion(version)
	if err != nil {
		return Plan{}, err
	}
	return catalog.BuildXrayInstallPlan(node, v)
}
func ParseVersion(raw []byte) (string, error) {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || len(fields) != 1 {
		return "", derrors.New(derrors.CodeInvalid, "request must contain only version")
	}
	var v string
	if json.Unmarshal(fields["version"], &v) != nil {
		return "", derrors.New(derrors.CodeInvalid, "version must be a string")
	}
	return NormalizeVersion(v)
}

type Result struct {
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

func resultFor(p Plan) Result {
	return Result{NodeID: p.NodeID, CoreType: "xray", Version: p.Version, ReleaseID: p.ReleaseID, SourceCommit: p.SourceCommit, PlanID: p.PlanID, Phase: "probe", Outcome: "queued"}
}
