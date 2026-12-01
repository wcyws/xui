package bootstrap

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"path"
	"strings"

	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/node/install"
	"github.com/wcyws/xui/internal/node/singbox"
	"github.com/wcyws/xui/internal/node/xray"
)

type CoreOptions struct {
	Type       string `json:"type"`
	Version    string `json:"version"`
	APIAddress string `json:"api_address"`
}
type Options struct {
	NodeRelease string      `json:"node_release"`
	Core        CoreOptions `json:"core"`
	RetryOf     string      `json:"retry_of,omitempty"`
}
type Plan struct {
	NodeID      string
	Options     Options
	Release     Release
	CoreAssets  map[string]Asset
	CoreConfig  json.RawMessage
	AgentConfig []byte
	ID          string
	RetryRoot   string
}

func BuildBootstrapPlan(ctx context.Context, nodeID string, options Options, resolver ReleaseResolver) (Plan, error) {
	if !validBootstrapReleaseTag(options.NodeRelease) ||
		!catalog.AllowsBootstrapNodeRelease(options.Core.Type, options.Core.Version, options.NodeRelease, options.RetryOf != "") {
		return Plan{}, derrors.New(derrors.CodeInvalid, "unsupported Core/version or invalid exact Node release")
	}
	return buildManagementPlan(ctx, nodeID, options, resolver)
}

// BuildReinstallPlan is the DD domain's internal management plan. Public
// Bootstrap uses the catalog eligibility and its original retry contract.
func BuildReinstallPlan(ctx context.Context, nodeID string, options Options, resolver ReleaseResolver) (Plan, error) {
	if options.RetryOf != "" || options.Core.Type != catalog.Xray {
		return Plan{}, derrors.New(derrors.CodeInvalid, "unsupported DD management input")
	}
	if options.Core.Version == "26.11.9" {
		return BuildBootstrapPlan(ctx, nodeID, options, resolver)
	}
	if (options.Core.Version != "26.7.28" && options.Core.Version != "26.9.9") ||
		!releaseTagPattern.MatchString(options.NodeRelease) || !catalog.AllowsUnpairedBootstrapNodeRelease(options.NodeRelease) {
		return Plan{}, derrors.New(derrors.CodeInvalid, "unsupported DD management input")
	}
	return buildManagementPlan(ctx, nodeID, options, resolver)
}

func buildManagementPlan(ctx context.Context, nodeID string, options Options, resolver ReleaseResolver) (Plan, error) {
	config, err := initialManagementConfig(nodeID, options.Core)
	if err != nil {
		return Plan{}, derrors.New(derrors.CodeInvalid, "invalid initial management input").WithWrap(err)
	}
	agentConfig, err := install.MarshalAgentConfig(install.AgentConfigInput{CoreType: options.Core.Type, APIAddress: options.Core.APIAddress})
	if err != nil {
		return Plan{}, derrors.New(derrors.CodeInvalid, "invalid Agent installation input").WithWrap(err)
	}
	if resolver == nil {
		return Plan{}, errors.New("release resolver unavailable")
	}
	release, err := resolver.Resolve(ctx, options.NodeRelease)
	if err != nil {
		return Plan{}, derrors.New(derrors.CodeUnavailable, "trusted Node release unavailable").WithWrap(err)
	}
	plan := Plan{NodeID: nodeID, Options: options, Release: release, CoreConfig: config, AgentConfig: agentConfig, CoreAssets: map[string]Asset{}}
	if options.Core.Type == singbox.Type {
		for _, arch := range []string{"amd64", "arm64"} {
			asset, ok := singbox.OfficialAsset(options.Core.Version, arch)
			if !ok {
				return Plan{}, errors.New("official sing-box bootstrap archive unavailable for " + arch)
			}
			plan.CoreAssets[arch] = Asset{Name: asset.Name, URL: asset.URL, SHA256: asset.ArchiveSHA256}
		}
	} else {
		core, err := xray.BuildCoreInstallPlan(nodeID, options.Core.Version)
		if err != nil {
			return Plan{}, err
		}
		for arch, asset := range core.Assets {
			plan.CoreAssets[arch] = Asset{Name: path.Base(asset.URL), URL: asset.URL, SHA256: asset.ArchiveSHA256}
		}
	}
	identity := plan
	identity.Options.RetryOf = ""
	raw, err := json.Marshal(identity)
	if err != nil {
		return Plan{}, err
	}
	plan.ID = digest(raw)
	return plan, nil
}
func digest(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

// ParseOptions preserves the exact public contract including duplicate/null
// rejection; no architecture, URL, checksum or runtime override is accepted.
func ParseOptions(raw []byte) (Options, error) {
	invalid := derrors.New(derrors.CodeInvalid, "invalid Bootstrap request")
	fields, err := optionObject(raw)
	if err != nil {
		return Options{}, invalid.WithWrap(err)
	}
	if len(fields) != 2 && len(fields) != 3 {
		return Options{}, invalid
	}
	var out Options
	for key, value := range fields {
		switch key {
		case "node_release":
			if string(value) == "null" || json.Unmarshal(value, &out.NodeRelease) != nil || out.NodeRelease == "" {
				return Options{}, invalid
			}
		case "retry_of":
			if string(value) == "null" || json.Unmarshal(value, &out.RetryOf) != nil || strings.TrimSpace(out.RetryOf) == "" {
				return Options{}, invalid
			}
		case "core":
			core, err := optionObject(value)
			if err != nil || len(core) != 3 {
				return Options{}, invalid
			}
			for k, v := range core {
				var text string
				if string(v) == "null" || json.Unmarshal(v, &text) != nil || text == "" {
					return Options{}, invalid
				}
				switch k {
				case "type":
					out.Core.Type = text
				case "version":
					out.Core.Version = text
				case "api_address":
					out.Core.APIAddress = text
				default:
					return Options{}, invalid
				}
			}
		default:
			return Options{}, invalid
		}
	}
	if out.NodeRelease == "" || out.Core.Type == "" || out.Core.Version == "" || out.Core.APIAddress == "" {
		return Options{}, invalid
	}
	return out, nil
}
func optionObject(raw []byte) (map[string]json.RawMessage, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	token, err := decoder.Token()
	if err != nil || token != json.Delim('{') {
		return nil, errors.New("object required")
	}
	fields := map[string]json.RawMessage{}
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		name, ok := key.(string)
		if !ok {
			return nil, errors.New("invalid key")
		}
		if _, exists := fields[name]; exists {
			return nil, errors.New("duplicate field")
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return nil, err
		}
		fields[name] = value
	}
	if _, err := decoder.Token(); err != nil {
		return nil, err
	}
	var tail any
	if err := decoder.Decode(&tail); err != io.EOF {
		return nil, errors.New("extra JSON value")
	}
	return fields, nil
}
