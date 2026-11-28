// Package coreversions provides the fixed official releases used by XUI.
package coreversions

import (
	_ "embed"
	"encoding/json"
	"slices"
	"strings"
)

const (
	Xray          = "xray"
	SingBox       = "sing-box"
	ProxyClient   = "proxy_client"
	ConfigChecker = "config_checker"

	LegacyManagementUpdateNodeRelease = "management-v0.1.7-pm07.17"
)

type ManagementUpdatePair struct {
	NodeRelease          string
	SourceNodeRelease    string
	SourceCommit         string
	SourceReleaseID      int64
	SourceMetadataCommit string
	CoreVersion          string
}

// Management updates start from installed components. Bootstrap eligibility
// and historical Bootstrap retry pairs are independent of this list.
var managementUpdatePairs = [...]ManagementUpdatePair{
	{
		NodeRelease:       LegacyManagementUpdateNodeRelease,
		SourceNodeRelease: "v0.1.7-pm07.16",
		SourceCommit:      "ce104e1782d2ab81ccac18d5369db28c8efb179f",
		CoreVersion:       "1.14.5",
	},
	{
		NodeRelease:          "management-v0.1.7-pm07.18",
		SourceNodeRelease:    "v0.1.7-pm07.7",
		SourceCommit:         "c71dec65709e8374673db64ee56186e75e7e12c4",
		SourceReleaseID:      457629666,
		SourceMetadataCommit: "beceffcb5ef9c1bfdb498abf738de8a25eedda73",
		CoreVersion:          "1.14.4",
	},
	{
		NodeRelease:          "management-v0.1.7-pm07.19",
		SourceNodeRelease:    "management-v0.1.7-pm07.18",
		SourceCommit:         "5e505bc68809416f8d63204a0bce38b0ea1ba022",
		SourceReleaseID:      461271357,
		SourceMetadataCommit: "c5ae31e7a103e1053c00887bf9e7211e7732bdfa",
		CoreVersion:          "1.14.4",
	},
	{
		NodeRelease:          "management-v0.1.7-pm07.21",
		SourceNodeRelease:    "bootstrap-v0.1.7-pm07.20",
		SourceCommit:         "ca4e5fc40c7703805c24603a623bdac514e82f0c",
		SourceReleaseID:      461308046,
		SourceMetadataCommit: "b038188e56f89d871e8b54c51644329ce252fdea",
		CoreVersion:          "1.14.6",
	},
	{
		NodeRelease:          "management-v0.1.7-pm07.22",
		SourceNodeRelease:    "management-v0.1.7-pm07.21",
		SourceCommit:         "0cc95a5f223ea3c34d7e426cde01c72293a5456f",
		SourceReleaseID:      461320277,
		SourceMetadataCommit: "4cea550f3eb7aa2904511e74319dec1cfafa7e84",
		CoreVersion:          "1.14.6",
	},
	{
		NodeRelease:          "management-v0.1.7-pm07.23",
		SourceNodeRelease:    "management-v0.1.7-pm07.18",
		SourceCommit:         "5e505bc68809416f8d63204a0bce38b0ea1ba022",
		SourceReleaseID:      461271357,
		SourceMetadataCommit: "c5ae31e7a103e1053c00887bf9e7211e7732bdfa",
		CoreVersion:          "1.14.4",
	},
}

func ManagementUpdatePairs() []ManagementUpdatePair {
	return slices.Clone(managementUpdatePairs[:])
}

func LookupManagementUpdate(tag string) (ManagementUpdatePair, bool) {
	for _, pair := range managementUpdatePairs {
		if pair.NodeRelease == tag {
			return pair, true
		}
	}
	return ManagementUpdatePair{}, false
}

type Release struct {
	Version      string `json:"version"`
	SourceCommit string `json:"source_commit"`
	Prerelease   bool   `json:"prerelease"`
	ReleaseID    int64  `json:"release_id"`
}

func (r Release) Tag() string { return "v" + r.Version }

type Asset struct {
	URL           string `json:"url"`
	ArchiveSHA256 string `json:"archive_sha256"`
	BinarySHA256  string `json:"binary_sha256"`
}

type release struct {
	Release
	Bootstrap           *bootstrapSelection `json:"bootstrap,omitempty"`
	ManagedRuntime      bool                `json:"managed_runtime,omitempty"`
	DeploymentCandidate bool                `json:"deployment_candidate,omitempty"`
	Assets              map[string]Asset    `json:"assets"`
}

type bootstrapSelection struct {
	NodeRelease       string   `json:"node_release"`
	RetryNodeReleases []string `json:"retry_node_releases"`
}

type core struct {
	Repository string                         `json:"repository"`
	Controller map[string]controllerSelection `json:"controller"`
	Releases   []release                      `json:"releases"`
}

type controllerSelection struct {
	Version            string   `json:"version"`
	AdditionalVersions []string `json:"additional_versions,omitempty"`
	AssetSuffix        string   `json:"asset_suffix,omitempty"`
}

//go:embed versions.json
var source []byte

var catalog = loadCatalog()

func loadCatalog() map[string]core {
	var cores map[string]core
	if err := json.Unmarshal(source, &cores); err != nil {
		panic(err)
	}
	return cores
}

func Repository(coreType string) string { return catalog[coreType].Repository }

func Releases(coreType string) []Release {
	entries := catalog[coreType].Releases
	out := make([]Release, 0, len(entries))
	for _, entry := range entries {
		out = append(out, entry.Release)
	}
	return out
}

func Lookup(coreType, version string) (Release, bool) {
	entry, ok := lookup(coreType, version)
	return entry.Release, ok
}

// BootstrapNodeRelease returns the exact Node tag required by an eligible
// Core release. An empty tag uses the legacy unpaired Node release rule.
func BootstrapNodeRelease(coreType, version string) (string, bool) {
	entry, _ := lookup(coreType, version)
	if entry.Bootstrap == nil {
		return "", false
	}
	return entry.Bootstrap.NodeRelease, true
}

// AllowsBootstrapNodeRelease also permits a retired tag for an explicit
// retry. The Controller still checks the original Task and frozen Plan ID.
func AllowsBootstrapNodeRelease(coreType, version, nodeRelease string, retry bool) bool {
	entry, _ := lookup(coreType, version)
	sel := entry.Bootstrap
	if sel == nil {
		return false
	}
	if sel.NodeRelease == "" {
		return AllowsUnpairedBootstrapNodeRelease(nodeRelease)
	}
	return sel.NodeRelease == nodeRelease || retry && slices.Contains(sel.RetryNodeReleases, nodeRelease)
}

// AllowsUnpairedBootstrapNodeRelease preserves legacy Xray and DD admission
// for exact trusted tags. The components reserved for 1.14.5 and 1.14.6
// require their explicit sing-box pair.
func AllowsUnpairedBootstrapNodeRelease(nodeRelease string) bool {
	for _, version := range []string{"1.14.5", "1.14.6"} {
		if tag, ok := BootstrapNodeRelease(SingBox, version); ok && nodeRelease == tag {
			return false
		}
	}
	return true
}

func LookupAsset(coreType, version, arch string) (Asset, bool) {
	entry, _ := lookup(coreType, version)
	asset, ok := entry.Assets[arch]
	return asset, ok
}

// IsSingBoxManagedVersion accepts bare releases qualified for Node runtime observation.
func IsSingBoxManagedVersion(version string) bool {
	entry, _ := lookup(SingBox, version)
	return entry.ManagedRuntime
}

// IsSingBoxDeploymentCandidateVersion accepts bare releases qualified to check a Node deployment candidate.
func IsSingBoxDeploymentCandidateVersion(version string) bool {
	entry, _ := lookup(SingBox, version)
	return entry.DeploymentCandidate
}

// ControllerAsset resolves the release pinned to a single Controller purpose.
func ControllerAsset(coreType, purpose, arch string) (Release, Asset, bool) {
	selection := catalog[coreType].Controller[purpose]
	entry, _ := lookup(coreType, selection.Version)
	asset, ok := entry.Assets[arch+selection.AssetSuffix]
	return entry.Release, asset, ok
}

// SingBoxDraftVersion accepts exact bare versions and their official v-tags
// for the sing-box releases qualified for Draft validation.
func SingBoxDraftVersion(value string) (string, bool) {
	version := strings.TrimPrefix(value, "v")
	selection := catalog[SingBox].Controller[ConfigChecker]
	if version != "" && (version == selection.Version || slices.Contains(selection.AdditionalVersions, version)) {
		return version, true
	}
	return "", false
}

// SingBoxCheckerAsset resolves the center checker for a qualified Draft target.
func SingBoxCheckerAsset(target, arch string) (Release, Asset, bool) {
	version, ok := SingBoxDraftVersion(target)
	if !ok {
		return Release{}, Asset{}, false
	}
	selection := catalog[SingBox].Controller[ConfigChecker]
	entry, _ := lookup(SingBox, version)
	asset, ok := entry.Assets[arch+selection.AssetSuffix]
	return entry.Release, asset, ok
}

func HasBinaryDigest(coreType, version, digest string) bool {
	entry, _ := lookup(coreType, version)
	for _, asset := range entry.Assets {
		if asset.BinarySHA256 == digest {
			return true
		}
	}
	return false
}

func lookup(coreType, version string) (release, bool) {
	for _, entry := range catalog[coreType].Releases {
		if entry.Version == version {
			return entry, true
		}
	}
	return release{}, false
}
