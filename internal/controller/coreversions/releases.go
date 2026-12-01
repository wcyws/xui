// GetOfficialVersions ports GetXrayVersions' request, JSON buffer and release
// loop from 3x-ui 2730e4d071ae7d05225d44930463fccfa89b630e,
// internal/web/service/server.go (GPL-3.0; see LICENSE.3x-ui).
// Modified 2026-10-21: caller context, direct HTTP, safe errors, observed page
// metadata and exact supported intersection; no numeric minimum or cache.
package coreversions

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

type Version struct {
	Version      string `json:"version"`
	Tag          string `json:"tag"`
	SourceCommit string `json:"source_commit"`
	Prerelease   bool   `json:"prerelease"`
	ReleaseID    int64  `json:"release_id"`
}
type Versions struct {
	Versions          []Version                   `json:"versions"`
	ReadAt            time.Time                   `json:"read_at"`
	Bootstrap         map[string]BootstrapVersion `json:"bootstrap,omitempty"`
	ManagementUpdate  *ManagementUpdateVersion    `json:"management_update,omitempty"`
	ManagementUpdates []ManagementUpdateVersion   `json:"management_updates,omitempty"`
}
type ManagementUpdateVersion struct {
	NodeRelease       string `json:"node_release"`
	SourceNodeRelease string `json:"source_node_release"`
	CoreVersion       string `json:"core_version,omitempty"`
}
type BootstrapVersion struct {
	NodeRelease string `json:"node_release"`
	Available   bool   `json:"available"`
}
type OfficialVersion struct {
	Tag         string    `json:"tag"`
	Prerelease  bool      `json:"prerelease"`
	PublishedAt time.Time `json:"published_at"`
	Supported   bool      `json:"supported"`
}
type OfficialVersions struct {
	Repository string            `json:"repository"`
	Versions   []OfficialVersion `json:"versions"`
	ReadAt     time.Time         `json:"read_at"`
}

func GetVersions() Versions {
	return listVersions(catalog.Xray)
}

func listVersions(coreType string) Versions {
	releases := catalog.Releases(coreType)
	versions := make([]Version, 0, len(releases))
	for _, r := range releases {
		versions = append(versions, Version{
			Version:      r.Version,
			Tag:          r.Tag(),
			SourceCommit: r.SourceCommit,
			Prerelease:   r.Prerelease,
			ReleaseID:    r.ReleaseID,
		})
	}
	result := Versions{Versions: versions, ReadAt: time.Now().UTC()}
	if coreType == catalog.SingBox {
		for _, pair := range catalog.ManagementUpdatePairs() {
			option := ManagementUpdateVersion{NodeRelease: pair.NodeRelease, SourceNodeRelease: pair.SourceNodeRelease}
			if pair.NodeRelease == catalog.LegacyManagementUpdateNodeRelease {
				legacy := option
				result.ManagementUpdate = &legacy
			}
			option.CoreVersion = pair.CoreVersion
			result.ManagementUpdates = append(result.ManagementUpdates, option)
		}
	}
	return result
}

func NormalizeVersion(coreType, v string) (string, error) {
	version := strings.TrimPrefix(v, "v")
	if _, ok := catalog.Lookup(coreType, version); ok {
		return version, nil
	}
	if coreType == catalog.Xray {
		return "", derrors.New(derrors.CodeInvalid, "unsupported exact Xray target version")
	}
	return "", derrors.New(derrors.CodeInvalid, "unsupported exact Core target version")
}

func GetOfficialVersions(ctx context.Context, client *http.Client) (OfficialVersions, error) {
	return readOfficialVersions(ctx, client, catalog.Xray)
}

var releaseTag = regexp.MustCompile(`^v?[0-9]+\.[0-9]+\.[0-9]+(?:-[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$`)

func readOfficialVersions(ctx context.Context, client *http.Client, coreType string) (out OfficialVersions, err error) {
	repository := catalog.Repository(coreType)
	defer func() {
		if err != nil {
			name := coreType
			if coreType == catalog.Xray {
				name = "Xray"
			}
			err = derrors.New(derrors.CodeUnavailable, "official "+name+" releases could not be read").WithWrap(err)
		}
	}()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/repos/"+repository+"/releases", nil)
	if err != nil {
		return out, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return out, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return out, fmt.Errorf("GitHub API returned HTTP %d", resp.StatusCode)
	}
	buffer := bytes.NewBuffer(make([]byte, 8192))
	buffer.Reset()
	if _, err = buffer.ReadFrom(resp.Body); err != nil {
		return out, err
	}
	var releases []struct {
		TagName   string    `json:"tag_name"`
		Prerel    bool      `json:"prerelease"`
		Published time.Time `json:"published_at"`
	}
	if err = json.Unmarshal(buffer.Bytes(), &releases); err != nil {
		return out, err
	}
	out = OfficialVersions{Repository: repository, Versions: []OfficialVersion{}, ReadAt: time.Now().UTC()}
	for _, r := range releases {
		if !releaseTag.MatchString(r.TagName) {
			continue
		}
		_, supported := catalog.Lookup(coreType, strings.TrimPrefix(r.TagName, "v"))
		out.Versions = append(out.Versions, OfficialVersion{r.TagName, r.Prerel, r.Published, supported})
	}
	return out, nil
}
