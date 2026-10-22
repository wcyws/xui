package coreversions

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

type Asset struct {
	URL           string `json:"url"`
	ArchiveSHA256 string `json:"archive_sha256"`
	BinarySHA256  string `json:"binary_sha256"`
}
type Plan struct {
	NodeID       string           `json:"node_id"`
	Version      string           `json:"version"`
	ReleaseID    int64            `json:"release_id"`
	SourceCommit string           `json:"source_commit"`
	PlanID       string           `json:"plan_id"`
	Assets       map[string]Asset `json:"assets"`
}

func BuildPlan(node, version string) (Plan, error) {
	v, err := NormalizeVersion(version)
	if err != nil {
		return Plan{}, err
	}
	p := Plan{NodeID: node, Version: v, Assets: map[string]Asset{}}
	for _, r := range GetVersions().Versions {
		if r.Version == v {
			p.ReleaseID = r.ReleaseID
			p.SourceCommit = r.SourceCommit
		}
	}
	if v == "26.7.28" {
		p.Assets["amd64"] = Asset{"", "8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40", "64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d"}
		p.Assets["arm64"] = Asset{"", "f5698bb218ada3b4022db26fafc39601c5f53b46b19eb76c9616325985807501", "4b8af237444801bf17b3dc10a1c5c24581fbe3d433eba3d78c6c3a0da1df56fc"}
	} else {
		p.Assets["amd64"] = Asset{"", "1eb9175d0f0a8f8149c9230a7fc5ae66ce332ed20a53155ce61fe62e3f58b7df", "c4ae6798c38e0e5343b192406746333cd0ba7ff3eb984f8c4b9939dcb68c3f8a"}
		p.Assets["arm64"] = Asset{"", "3e38d72dfc5eb65c91df0e5583e9b6676c32232041da47de6ae73946b526d66c", "c1defe42b6db958a97c5e049a02a00a4baaedaca7b51c1c229f0830e288acef5"}
	}
	for arch, asset := range p.Assets {
		name := "Xray-linux-64.zip"
		if arch == "arm64" {
			name = "Xray-linux-arm64-v8a.zip"
		}
		asset.URL = "https://github.com/XTLS/Xray-core/releases/download/v" + v + "/" + name
		p.Assets[arch] = asset
	}
	raw, err := json.Marshal(p)
	if err != nil {
		return Plan{}, err
	}
	sum := sha256.Sum256(raw)
	p.PlanID = hex.EncodeToString(sum[:])
	return p, nil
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
