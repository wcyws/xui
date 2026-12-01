package coreversions

import (
	"encoding/json"

	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

type Asset = catalog.Asset
type Plan = catalog.InstallPlan

func BuildPlan(node, coreType, version string) (Plan, error) {
	v, err := NormalizeVersion(coreType, version)
	if err != nil {
		return Plan{}, err
	}
	return catalog.BuildInstallPlan(node, coreType, v)
}
func ParseVersion(raw []byte, coreType string) (string, error) {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || len(fields) != 1 {
		return "", derrors.New(derrors.CodeInvalid, "request must contain only version")
	}
	var v string
	if json.Unmarshal(fields["version"], &v) != nil {
		return "", derrors.New(derrors.CodeInvalid, "version must be a string")
	}
	return NormalizeVersion(coreType, v)
}

type Result = catalog.InstallReceipt

func resultFor(p Plan) Result {
	return Result{NodeID: p.NodeID, CoreType: p.TargetCore(), Version: p.Version, ReleaseID: p.ReleaseID, SourceCommit: p.SourceCommit, PlanID: p.PlanID, Phase: "probe", Outcome: "queued"}
}
