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
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Version struct {
	Version      string `json:"version"`
	Tag          string `json:"tag"`
	SourceCommit string `json:"source_commit"`
	Prerelease   bool   `json:"prerelease"`
	ReleaseID    int64  `json:"release_id"`
}
type Versions struct {
	Versions []Version `json:"versions"`
	ReadAt   time.Time `json:"read_at"`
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
	return Versions{Versions: []Version{
		{"26.7.28", "v26.7.28", "5ca6f4b7d4dc20a881d4330e498892697627ec0c", true, 360920780},
		{"26.9.9", "v26.9.9", "52a412d9e2f5c2a5142b1b4e2ab3771dacb8b120", true, 385102732},
	}, ReadAt: time.Now().UTC()}
}
func NormalizeVersion(v string) (string, error) {
	switch v {
	case "26.7.28", "v26.7.28":
		return "26.7.28", nil
	case "26.9.9", "v26.9.9":
		return "26.9.9", nil
	default:
		return "", derrors.New(derrors.CodeInvalid, "unsupported exact Xray target version")
	}
}
func GetOfficialVersions(ctx context.Context, client *http.Client) (out OfficialVersions, err error) {
	defer func() {
		if err != nil {
			err = derrors.New(derrors.CodeUnavailable, "official Xray releases could not be read").WithWrap(err)
		}
	}()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/repos/XTLS/Xray-core/releases", nil)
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
	out = OfficialVersions{Repository: "XTLS/Xray-core", Versions: []OfficialVersion{}, ReadAt: time.Now().UTC()}
	for _, r := range releases {
		parts := strings.Split(strings.TrimPrefix(r.TagName, "v"), ".")
		if len(parts) != 3 {
			continue
		}
		_, e1 := strconv.Atoi(parts[0])
		_, e2 := strconv.Atoi(parts[1])
		_, e3 := strconv.Atoi(parts[2])
		if e1 != nil || e2 != nil || e3 != nil {
			continue
		}
		_, supported := NormalizeVersion(r.TagName)
		out.Versions = append(out.Versions, OfficialVersion{r.TagName, r.Prerel, r.Published, supported == nil})
	}
	return out, nil
}
