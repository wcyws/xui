package bootstrap

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
)

const productRepository = "wcyws/xui"

var releaseTagPattern = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+(?:[-.][A-Za-z0-9.-]+)?$`)

func validBootstrapReleaseTag(tag string) bool {
	if releaseTagPattern.MatchString(tag) {
		return true
	}
	// The distinct tag is outside the legacy Xray/DD release grammar, including on older centers.
	return catalog.AllowsBootstrapNodeRelease(catalog.SingBox, "1.14.6", tag, true)
}

var digestPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)
var commitPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)

type Asset struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}
type Release struct {
	Tag string `json:"tag"`
	// Commit is the source H declared by the trusted publisher.
	Commit         string           `json:"commit"`
	MetadataCommit string           `json:"metadata_commit"`
	ID             int64            `json:"id"`
	CLI            map[string]Asset `json:"cli"`
	Agent          map[string]Asset `json:"agent"`
}
type ReleaseResolver interface {
	Resolve(context.Context, string) (Release, error)
}
type GitHubResolver struct {
	client     *http.Client
	repository string
}

// ResolverForRecordedRelease keeps the immutable GitHub release and asset IDs
// of tasks created before the public repositories were combined.
func ResolverForRecordedRelease(resolver ReleaseResolver, tag string, id int64) ReleaseResolver {
	github, ok := resolver.(*GitHubResolver)
	if !ok || id == 0 || archivedReleaseIDs[tag] != id {
		return resolver
	}
	return &GitHubResolver{client: github.client, repository: "wcyws/xui-releases"}
}

var archivedReleaseIDs = map[string]int64{
	"bootstrap-v0.1.7-pm07.20":  461308046,
	"bootstrap-v0.1.7-pm07.24":  461711250,
	"management-v0.1.7-pm07.17": 461250774,
	"management-v0.1.7-pm07.18": 461271357,
	"management-v0.1.7-pm07.19": 461297988,
	"management-v0.1.7-pm07.21": 461320277,
	"management-v0.1.7-pm07.22": 461329753,
	"management-v0.1.7-pm07.23": 461427479,
	"v0.1.2":                    402421179,
	"v0.1.3":                    402432315,
	"v0.1.4":                    422529970,
	"v0.1.5":                    422555193,
	"v0.1.6":                    423980653,
	"v0.1.7-pm07.1":             456330935,
	"v0.1.7-pm07.10":            458867598,
	"v0.1.7-pm07.12":            460613739,
	"v0.1.7-pm07.13":            460655299,
	"v0.1.7-pm07.14":            460808092,
	"v0.1.7-pm07.15":            460861087,
	"v0.1.7-pm07.16":            461221102,
	"v0.1.7-pm07.2":             456920342,
	"v0.1.7-pm07.3":             457109976,
	"v0.1.7-pm07.4":             457185155,
	"v0.1.7-pm07.5":             457235091,
	"v0.1.7-pm07.6":             457615805,
	"v0.1.7-pm07.7":             457629666,
	"v0.1.7-pm07.8":             458785305,
	"v0.1.7-pm07.9":             458828426,
}

func NewGitHubResolver() *GitHubResolver {
	return &GitHubResolver{repository: productRepository, client: &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if r.URL.Scheme != "https" {
			return errors.New("release redirect is not HTTPS")
		}
		if len(via) >= 10 {
			return errors.New("too many release redirects")
		}
		return nil
	}}}
}

type releaseAsset struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	URL    string `json:"browser_download_url"`
	Digest string `json:"digest"`
	Size   int64  `json:"size"`
}
type releaseManifest struct {
	Version      string `json:"version"`
	SourceCommit string `json:"source_commit"`
	Assets       []struct {
		Name   string `json:"name"`
		SHA256 string `json:"sha256"`
	} `json:"assets"`
}

// Resolve accepts only the fixed product repository's explicit, public tag.
// API digests and a manifest bound to the resolved Git tag are all mandatory.
func (r *GitHubResolver) Resolve(ctx context.Context, tag string) (Release, error) {
	if !validBootstrapReleaseTag(tag) {
		return Release{}, errors.New("invalid exact release tag")
	}
	return r.resolve(ctx, tag)
}

func (r *GitHubResolver) ResolveManagementUpdate(ctx context.Context, tag string) (Release, error) {
	if _, ok := catalog.LookupManagementUpdate(tag); !ok {
		return Release{}, errors.New("invalid exact management update tag")
	}
	return r.resolve(ctx, tag)
}

func (r *GitHubResolver) resolve(ctx context.Context, tag string) (Release, error) {
	var out Release
	base := "https://api.github.com/repos/" + r.repository
	var release struct {
		ID     int64          `json:"id"`
		Tag    string         `json:"tag_name"`
		Draft  bool           `json:"draft"`
		Assets []releaseAsset `json:"assets"`
	}
	if err := r.getJSON(ctx, base+"/releases/tags/"+url.PathEscape(tag), &release); err != nil {
		return out, err
	}
	if release.Draft || release.ID <= 0 || release.Tag != tag {
		return out, errors.New("release is not the requested public tag")
	}
	var ref struct {
		Object struct {
			Type string `json:"type"`
			SHA  string `json:"sha"`
		} `json:"object"`
	}
	if err := r.getJSON(ctx, base+"/git/ref/tags/"+url.PathEscape(tag), &ref); err != nil {
		return out, err
	}
	if ref.Object.Type == "tag" {
		if !commitPattern.MatchString(ref.Object.SHA) {
			return out, errors.New("invalid annotated tag identity")
		}
		if err := r.getJSON(ctx, base+"/git/tags/"+ref.Object.SHA, &ref); err != nil {
			return out, err
		}
	}
	if ref.Object.Type != "commit" || !commitPattern.MatchString(ref.Object.SHA) {
		return out, errors.New("release tag does not resolve to a commit")
	}
	assets := map[string]Asset{}
	prefix := "https://github.com/" + r.repository + "/releases/download/" + tag + "/"
	for _, a := range release.Assets {
		// Irrelevant release notes are not executable inputs.
		wanted := a.Name == "manifest.json" || a.Name == "SHA256SUMS"
		for _, arch := range []string{"amd64", "arm64"} {
			wanted = wanted || a.Name == "xnode-"+tag+"-linux-"+arch || a.Name == "xnode-agent-"+tag+"-linux-"+arch
		}
		if !wanted {
			continue
		}
		hash := strings.TrimPrefix(a.Digest, "sha256:")
		if _, duplicate := assets[a.Name]; duplicate || a.ID <= 0 || a.Size <= 0 || a.URL != prefix+a.Name || !strings.HasPrefix(a.Digest, "sha256:") || !digestPattern.MatchString(hash) {
			return out, errors.New("invalid trusted release asset metadata")
		}
		assets[a.Name] = Asset{ID: a.ID, Name: a.Name, URL: a.URL, SHA256: hash, Size: a.Size}
	}
	manifestAsset, ok := assets["manifest.json"]
	if !ok {
		return out, errors.New("release manifest unavailable")
	}
	raw, err := r.get(ctx, manifestAsset.URL)
	if err != nil {
		return out, err
	}
	sum := sha256.Sum256(raw)
	if int64(len(raw)) != manifestAsset.Size || hex.EncodeToString(sum[:]) != manifestAsset.SHA256 {
		return out, errors.New("release manifest digest mismatch")
	}
	var manifest releaseManifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return out, err
	}
	if manifest.Version != tag || !commitPattern.MatchString(manifest.SourceCommit) || len(manifest.Assets) != 4 {
		return out, errors.New("release manifest source/version mismatch")
	}
	// Public tag binds metadata R; source H is the publisher's declaration.
	// Read the immutable metadata commit R so later source changes cannot alter this release.
	var metadata struct {
		Encoding string `json:"encoding"`
		Content  string `json:"content"`
	}
	if err := r.getJSON(ctx, base+"/contents/releases/"+url.PathEscape(tag)+".json?ref="+ref.Object.SHA, &metadata); err != nil {
		return out, err
	}
	content, err := base64.StdEncoding.DecodeString(metadata.Content)
	if err != nil || metadata.Encoding != "base64" || !bytes.Equal(content, raw) {
		return out, errors.New("release metadata/manifest bytes mismatch")
	}
	declared := map[string]string{}
	for _, a := range manifest.Assets {
		if _, ok := declared[a.Name]; ok {
			return out, errors.New("duplicate manifest asset")
		}
		declared[a.Name] = a.SHA256
	}
	out = Release{Tag: tag, Commit: manifest.SourceCommit, MetadataCommit: ref.Object.SHA, ID: release.ID, CLI: map[string]Asset{}, Agent: map[string]Asset{}}
	for _, arch := range []string{"amd64", "arm64"} {
		for _, binary := range []string{"xnode", "xnode-agent"} {
			name := binary + "-" + tag + "-linux-" + arch
			a, ok := assets[name]
			if !ok || declared[name] != a.SHA256 {
				return Release{}, errors.New("release asset/manifest mismatch")
			}
			if binary == "xnode" {
				out.CLI[arch] = a
			} else {
				out.Agent[arch] = a
			}
		}
	}
	return out, nil
}
func (r *GitHubResolver) getJSON(ctx context.Context, u string, dst any) error {
	raw, err := r.get(ctx, u)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, dst)
}
func (r *GitHubResolver) get(ctx context.Context, u string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	response, err := r.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("trusted release source returned HTTP %d", response.StatusCode)
	}
	return io.ReadAll(io.LimitReader(response.Body, 2<<20))
}
