package bootstrap

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type releaseTransport func(*http.Request) (*http.Response, error)

func (f releaseTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestTrustedReleasePlan(t *testing.T) {
	const tag = "v0.1.0-proof"
	commit := strings.Repeat("a", 40)
	metadataCommit := strings.Repeat("b", 40)
	for _, fault := range []string{"", "draft", "source", "digest", "missing-agent", "url", "metadata-bytes", "metadata-missing", "wrong-repository"} {
		t.Run(fault, func(t *testing.T) {
			manifest := releaseManifest{Version: tag, SourceCommit: commit}
			var assets []releaseAsset
			for _, arch := range []string{"amd64", "arm64"} {
				for _, binary := range []string{"xnode", "xnode-agent"} {
					name := binary + "-" + tag + "-linux-" + arch
					hash := digest([]byte(name))
					manifest.Assets = append(manifest.Assets, struct {
						Name   string `json:"name"`
						SHA256 string `json:"sha256"`
					}{name, hash})
					assets = append(assets, releaseAsset{ID: int64(len(assets) + 1), Name: name, URL: "https://github.com/wcyws/xui/releases/download/" + tag + "/" + name, Digest: "sha256:" + hash, Size: 100})
				}
			}
			if fault == "source" {
				manifest.SourceCommit = "not-a-commit"
			}
			raw, _ := json.Marshal(manifest)
			assets = append(assets, releaseAsset{ID: 5, Name: "manifest.json", URL: "https://github.com/wcyws/xui/releases/download/" + tag + "/manifest.json", Digest: "sha256:" + digest(raw), Size: int64(len(raw))})
			if fault == "digest" {
				assets[0].Digest = "sha256:" + strings.Repeat("0", 64)
			}
			if fault == "missing-agent" {
				assets = assets[1:]
			}
			if fault == "wrong-repository" {
				assets[0].URL = strings.Replace(assets[0].URL, "/wcyws/xui/", "/wcyws/another-repo/", 1)
			}
			if fault == "url" {
				assets[0].URL = "https://example.org/untrusted"
			}
			release, _ := json.Marshal(map[string]any{"id": 42, "tag_name": tag, "draft": fault == "draft", "target_commitish": "untrusted-branch", "assets": assets})
			resolver := NewGitHubResolver()
			resolver.client.Transport = releaseTransport(func(r *http.Request) (*http.Response, error) {
				var body []byte
				status := 200
				if r.Header.Get("Authorization") != "" {
					t.Fatal("resolver sent authentication")
				}
				switch r.URL.String() {
				case "https://api.github.com/repos/wcyws/xui/releases/tags/" + tag:
					body = release
				case "https://api.github.com/repos/wcyws/xui/git/ref/tags/" + tag:
					body = []byte(`{"object":{"type":"commit","sha":"` + metadataCommit + `"}}`)
				case "https://github.com/wcyws/xui/releases/download/" + tag + "/manifest.json":
					body = raw
				case "https://api.github.com/repos/wcyws/xui/contents/releases/" + tag + ".json?ref=" + metadataCommit:
					content := raw
					if fault == "metadata-bytes" {
						content = append(append([]byte{}, raw...), '\n')
					}
					if fault == "metadata-missing" {
						status = 404
					}
					body, _ = json.Marshal(map[string]string{"encoding": "base64", "content": base64.StdEncoding.EncodeToString(content)})
				default:
					t.Fatalf("unexpected trust source %s", r.URL)
				}
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(string(body))), Header: make(http.Header)}, nil
			})
			options := Options{NodeRelease: tag, Core: CoreOptions{Type: "xray", Version: "26.7.28", APIAddress: "127.0.0.1:19813"}}
			plan, err := BuildBootstrapPlan(context.Background(), "node-proof", options, resolver)
			if fault != "" {
				if err == nil {
					t.Fatal("untrusted release accepted")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if plan.Release.Commit != commit || plan.Release.MetadataCommit != metadataCommit || len(plan.Release.Agent) != 2 {
				t.Fatalf("release %#v", plan.Release)
			}
			result := resultForPlan(plan, "queued")
			if result.SourceCommit != commit || result.MetadataCommit != metadataCommit {
				t.Fatalf("lost H/R in Task result: %#v", result)
			}
			var cfg struct {
				Inbounds []struct {
					Tag string `json:"tag"`
				}
				Outbounds []any
			}
			if err := json.Unmarshal(plan.CoreConfig, &cfg); err != nil {
				t.Fatal(err)
			}
			if len(cfg.Inbounds) != 1 || cfg.Inbounds[0].Tag != "xui-api" || len(cfg.Outbounds) != 0 {
				t.Fatalf("not empty management config: %s", plan.CoreConfig)
			}
			options.RetryOf = "old-task"
			retry, err := BuildBootstrapPlan(context.Background(), "node-proof", options, resolver)
			if err != nil || retry.ID != plan.ID {
				t.Fatalf("retry changed frozen identity: %v", err)
			}
		})
	}
}

func TestParseBootstrapExactInput(t *testing.T) {
	valid := `{"node_release":"v0.1.0-proof","core":{"type":"xray","version":"26.7.28","api_address":"127.0.0.1:19813"}}`
	if _, err := ParseOptions([]byte(valid)); err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{valid + `{}`, strings.Replace(valid, `"node_release":`, `"arch":"amd64","node_release":`, 1), strings.Replace(valid, `"type":"xray"`, `"type":"xray","type":"xray"`, 1), strings.Replace(valid, `"26.7.28"`, `null`, 1), strings.Replace(valid, `"26.7.28"`, `26`, 1), strings.Replace(valid, `"core":`, `"retry_of":null,"core":`, 1)} {
		if _, err := ParseOptions([]byte(raw)); err == nil {
			t.Fatalf("accepted %s", raw)
		}
	}
}

func TestDDManagementPlanPreservesPublicVersionBoundary(t *testing.T) {
	for _, version := range []string{"26.7.28", "26.9.9"} {
		options := Options{NodeRelease: "v0.1.4", Core: CoreOptions{Type: "xray", Version: version, APIAddress: "127.0.0.1:19815"}}
		plan, err := BuildReinstallPlan(context.Background(), "dd-node", options, downloadRelease{})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(plan.CoreAssets["amd64"].URL, "/v"+version+"/") || len(plan.CoreConfig) == 0 || len(plan.AgentConfig) == 0 {
			t.Fatalf("management source differs: %#v", plan)
		}
		public, err := BuildBootstrapPlan(context.Background(), "dd-node", options, downloadRelease{})
		if version == "26.9.9" {
			if err == nil {
				t.Fatal("public Bootstrap accepted the DD-only version")
			}
		} else if err != nil || public.ID != plan.ID {
			t.Fatalf("old public plan identity changed: %v", err)
		}
		options.RetryOf = "old-bootstrap-task"
		if _, err := BuildReinstallPlan(context.Background(), "dd-node", options, downloadRelease{}); err == nil {
			t.Fatal("DD accepted public Bootstrap retry input")
		}
	}
}

func TestManagement23CannotBootstrapOrReinstall(t *testing.T) {
	options := Options{
		NodeRelease: "management-v0.1.7-pm07.23",
		Core:        CoreOptions{Type: "sing-box", Version: "1.14.4", APIAddress: "127.0.0.1:19813"},
	}
	for _, retryOf := range []string{"", "old-bootstrap-task"} {
		options.RetryOf = retryOf
		if _, err := BuildBootstrapPlan(t.Context(), "cold-node", options, downloadRelease{}); err == nil {
			t.Fatalf("accepted management-only release for Bootstrap with retry_of %q", retryOf)
		}
	}
	options.RetryOf = ""
	options.Core.Type, options.Core.Version = "xray", "26.9.9"
	if _, err := BuildReinstallPlan(t.Context(), "dd-node", options, downloadRelease{}); err == nil {
		t.Fatal("DD accepted a management-only release")
	}
}

func TestPublicBootstrapUsesExactReleaseForXray26119(t *testing.T) {
	const tag = "v0.1.7-pm07.3"
	ctx := context.Background()
	options := Options{NodeRelease: tag, Core: CoreOptions{Type: "xray", Version: "26.11.9", APIAddress: "127.0.0.1:19813"}}
	plan, err := BuildBootstrapPlan(ctx, "cold-node", options, downloadRelease{})
	if err != nil {
		t.Fatal(err)
	}
	if plan.Release.Tag != tag || !strings.Contains(plan.CoreAssets["amd64"].URL, "/v26.11.9/") ||
		plan.CoreAssets["amd64"].SHA256 != "b651f7e1d9966ee2c1b1ee1bf8b52c72771824d3065dce96bbc8bcc19ed95f82" || len(plan.CoreConfig) == 0 {
		t.Fatalf("unexpected cold bootstrap plan: %#v", plan)
	}
	script, err := downloadScript(plan, "cold-task")
	selectedPath := "/opt/xui/cores/xray/26.11.9/xray"
	if err != nil || !strings.Contains(strings.SplitN(script, "phase=download", 2)[0], selectedPath) {
		t.Fatalf("selected Core path missing from preflight: %v", err)
	}
	options.RetryOf = "old-task"
	retry, err := BuildBootstrapPlan(ctx, "cold-node", options, downloadRelease{})
	if err != nil || retry.ID != plan.ID {
		t.Fatalf("retry changed frozen identity: %v", err)
	}
	options.RetryOf = ""
	older := options
	older.NodeRelease = "v0.1.7-pm07.2"
	older.RetryOf = "persisted-old-task"
	knownRetry, err := BuildBootstrapPlan(ctx, "cold-node", older, downloadRelease{})
	if err != nil {
		t.Fatal(err)
	}
	// This is the .2 new-plan identity from before the tag change.
	if knownRetry.ID != "ccf45afcf3e3287fbed7296997253f2f81966ae4bda2616fa6790bd5c5a3abe0" {
		t.Fatalf("the original .2 Plan ID changed: %s", knownRetry.ID)
	}
	older.RetryOf = ""
	if _, err := BuildBootstrapPlan(ctx, "cold-node", older, downloadRelease{}); err == nil {
		t.Fatal("retired .2 tag was admitted for a new installation")
	}
	reinstall, err := BuildReinstallPlan(ctx, "cold-node", options, downloadRelease{})
	if err != nil || reinstall.ID != plan.ID || reinstall.CoreAssets["arm64"] != plan.CoreAssets["arm64"] {
		t.Fatalf("DD changed the fixed first-contact plan: %v", err)
	}
	if _, err := BuildReinstallPlan(ctx, "cold-node", older, downloadRelease{}); err == nil {
		t.Fatal("DD admitted the retired .2 tag")
	}
	older.RetryOf = "persisted-old-task"
	if _, err := BuildReinstallPlan(ctx, "cold-node", older, downloadRelease{}); err == nil {
		t.Fatal("DD admitted the public Bootstrap retry pair")
	}
	for _, change := range []Options{
		{NodeRelease: "v0.1.7-pm07.1", Core: options.Core},
		{NodeRelease: tag, Core: CoreOptions{Type: "xray", Version: "v26.11.9", APIAddress: options.Core.APIAddress}},
		{NodeRelease: tag, Core: CoreOptions{Type: "sing-box", Version: "1.14.4", APIAddress: options.Core.APIAddress}},
	} {
		if _, err := BuildBootstrapPlan(ctx, "cold-node", change, downloadRelease{}); err == nil {
			t.Fatalf("admitted unsupported Bootstrap input: %#v", change)
		}
	}
}

func TestPublicBootstrapUsesExactReleaseForSingBox1144(t *testing.T) {
	const tag = "v0.1.7-pm07.13"
	ctx := context.Background()
	options := Options{NodeRelease: tag, Core: CoreOptions{Type: "sing-box", Version: "1.14.4", APIAddress: "127.0.0.1:19813"}}
	plan, err := BuildBootstrapPlan(ctx, "cold-node", options, downloadRelease{})
	if err != nil {
		t.Fatal(err)
	}
	asset := plan.CoreAssets["amd64"]
	if plan.Release.Tag != tag || asset.Name != "sing-box-1.14.4-linux-amd64.tar.gz" ||
		asset.SHA256 != "699a1b510aa4396b2176d32d1181920399ebf1e267835da6f3b598d0f7c24968" {
		t.Fatalf("unexpected sing-box Bootstrap assets: %s, %#v", plan.Release.Tag, asset)
	}
	script, err := downloadScript(plan, "cold-task")
	if err != nil || !strings.Contains(strings.SplitN(script, "phase=download", 2)[0], "/opt/xui/cores/sing-box/1.14.4/sing-box") {
		t.Fatalf("sing-box path missing from preflight: %v", err)
	}
	options.RetryOf = "old-task"
	retry, err := BuildBootstrapPlan(ctx, "cold-node", options, downloadRelease{})
	if err != nil || retry.ID != plan.ID {
		t.Fatalf("retry changed frozen identity: %v", err)
	}
	for _, historicalTag := range []string{"v0.1.7-pm07.1", "v0.1.7-pm07.4", "v0.1.7-pm07.5", "v0.1.7-pm07.6", "v0.1.7-pm07.7", "v0.1.7-pm07.12"} {
		historical := options
		historical.NodeRelease = historicalTag
		previous, err := BuildBootstrapPlan(ctx, "cold-node", historical, downloadRelease{})
		if err != nil || previous.Release.Tag != historicalTag || previous.ID == plan.ID {
			t.Fatalf("%s did not keep its own retry plan: %v", historicalTag, err)
		}
		historical.RetryOf = ""
		if _, err := BuildBootstrapPlan(ctx, "cold-node", historical, downloadRelease{}); err == nil {
			t.Fatalf("accepted %s for a new sing-box installation", historicalTag)
		}
	}
	options.RetryOf = "old-task"
	options.NodeRelease = "v0.1.7-pm07.3"
	if _, err := BuildBootstrapPlan(ctx, "cold-node", options, downloadRelease{}); err == nil {
		t.Fatal("accepted an Xray Node component for a sing-box retry")
	}
}

func TestSingBoxBootstrapKeepsFrozenPlanIDs(t *testing.T) {
	for _, tc := range []struct{ tag, retryOf, planID string }{
		{"v0.1.7-pm07.13", "", "ea500e463825c6ae15235ab9d86480efdbf25b2a5c4852b02b0dc9eba98b2ad4"},
		{"v0.1.7-pm07.12", "fixture-woodbine-original", "2428787e735ab556aef4af5ad55a0ec29c0e834a5a3d040a3e3c992fa1602fa4"},
	} {
		options := Options{NodeRelease: tc.tag, RetryOf: tc.retryOf, Core: CoreOptions{Type: "sing-box", Version: "1.14.4", APIAddress: "127.0.0.1:27481"}}
		plan, err := BuildBootstrapPlan(context.Background(), "woodbine-worker-2307", options, downloadRelease{})
		if err != nil || plan.ID != tc.planID {
			t.Fatalf("frozen %s plan = %s, %v", tc.tag, plan.ID, err)
		}
	}
}

func TestPublicBootstrapUsesExactReleaseForSingBox1145(t *testing.T) {
	const tag = "v0.1.7-pm07.16"
	ctx := context.Background()
	options := Options{NodeRelease: tag, Core: CoreOptions{Type: "sing-box", Version: "1.14.5", APIAddress: "127.0.0.1:27481"}}
	plan, err := BuildBootstrapPlan(ctx, "cold-node", options, downloadRelease{})
	if err != nil {
		t.Fatal(err)
	}
	for arch, hash := range map[string]string{
		"amd64": "ca57e405be6b7dc79a0efa91823a0cc4d81138cbe4a9aacbfd749c65e6fca3b2",
		"arm64": "1bd0560b1afd4695fb29a28f86131f8426f6cd3ac5f6e844cafae0ab6f493023",
	} {
		asset := plan.CoreAssets[arch]
		name := "sing-box-1.14.5-linux-" + arch + ".tar.gz"
		if asset.Name != name || asset.SHA256 != hash || asset.URL != "https://github.com/SagerNet/sing-box/releases/download/v1.14.5/"+name {
			t.Fatalf("wrong native archive for %s: %#v", arch, asset)
		}
	}
	script, err := downloadScript(plan, "cold-task")
	if err != nil {
		t.Fatal(err)
	}
	preflight := strings.SplitN(script, "phase=download", 2)[0]
	for _, version := range []string{"1.14.4", "1.14.5"} {
		if !strings.Contains(preflight, "/opt/xui/cores/sing-box/"+version+"/sing-box") {
			t.Fatalf("unprotected %s installation", version)
		}
	}
	for _, input := range []struct{ core, version, tag string }{
		{"sing-box", "1.14.5", "v0.1.7-pm07.13"},
		{"sing-box", "1.14.4", tag},
		{"sing-box", "1.14.3", tag},
		{"sing-box", "v1.14.5", tag},
		{"xray", "26.7.28", tag},
	} {
		wrong := Options{NodeRelease: input.tag, RetryOf: "failed-task", Core: CoreOptions{Type: input.core, Version: input.version, APIAddress: options.Core.APIAddress}}
		if _, err := BuildBootstrapPlan(ctx, "cold-node", wrong, downloadRelease{}); err == nil {
			t.Fatalf("admitted incompatible pair: %#v", wrong)
		}
	}
	options.Core = CoreOptions{Type: "xray", Version: "26.9.9", APIAddress: options.Core.APIAddress}
	if _, err := BuildReinstallPlan(ctx, "cold-node", options, downloadRelease{}); err == nil {
		t.Fatal("DD used the reserved sing-box 1.14.5 component")
	}
}

func TestPublicBootstrapUsesExactReleaseForSingBox1146(t *testing.T) {
	const tag = "bootstrap-v0.1.7-pm07.24"
	const historicalTag = "bootstrap-v0.1.7-pm07.20"
	ctx := context.Background()
	options := Options{NodeRelease: tag, Core: CoreOptions{Type: "sing-box", Version: "1.14.6", APIAddress: "127.0.0.1:27481"}}
	plan, err := BuildBootstrapPlan(ctx, "cold-node", options, downloadRelease{})
	if err != nil {
		t.Fatal(err)
	}
	retry := options
	retry.NodeRelease = historicalTag
	if _, err := BuildBootstrapPlan(ctx, "cold-node", retry, downloadRelease{}); err == nil {
		t.Fatal("historical component used for a fresh bootstrap")
	}
	retry.RetryOf = "original-task"
	if _, err := BuildBootstrapPlan(ctx, "cold-node", retry, downloadRelease{}); err != nil {
		t.Fatalf("historical bootstrap retry is no longer accepted: %v", err)
	}
	for arch, hash := range map[string]string{
		"amd64": "273e16c1c7881bee94d71e2e38f5bbb5e14971995fd8dd4e145394bf6d23311b",
		"arm64": "7c38264607307de3d2d715f231833b329d84720da4cfd820400ff7ec7ca0d5ea",
	} {
		asset := plan.CoreAssets[arch]
		name := "sing-box-1.14.6-linux-" + arch + ".tar.gz"
		if asset.Name != name || asset.SHA256 != hash || asset.URL != "https://github.com/SagerNet/sing-box/releases/download/v1.14.6/"+name {
			t.Fatalf("wrong native archive for %s: %#v", arch, asset)
		}
	}
	script, err := downloadScript(plan, "cold-task")
	if err != nil {
		t.Fatal(err)
	}
	preflight := strings.SplitN(script, "phase=download", 2)[0]
	for _, version := range []string{"1.14.4", "1.14.5", "1.14.6"} {
		if !strings.Contains(preflight, "/opt/xui/cores/sing-box/"+version+"/sing-box") {
			t.Fatalf("unprotected %s installation", version)
		}
	}
	for _, input := range []struct{ core, version, tag string }{
		{"sing-box", "1.14.6", "v0.1.7-pm07.13"},
		{"sing-box", "1.14.6", "v0.1.7-pm07.16"},
		{"sing-box", "1.14.6", "management-v0.1.7-pm07.19"},
		{"sing-box", "1.14.6", "management-v0.1.7-pm07.21"},
		{"sing-box", "1.14.6", "management-v0.1.7-pm07.22"},
		{"sing-box", "1.14.4", tag},
		{"sing-box", "1.14.5", tag},
		{"sing-box", "1.14.3", tag},
		{"sing-box", "v1.14.6", tag},
		{"xray", "26.7.28", tag},
		{"xray", "26.11.9", tag},
	} {
		wrong := Options{NodeRelease: input.tag, RetryOf: "failed-task", Core: CoreOptions{Type: input.core, Version: input.version, APIAddress: options.Core.APIAddress}}
		if _, err := BuildBootstrapPlan(ctx, "cold-node", wrong, downloadRelease{}); err == nil {
			t.Fatalf("admitted incompatible pair: %#v", wrong)
		}
	}
	options.Core = CoreOptions{Type: "xray", Version: "26.9.9", APIAddress: options.Core.APIAddress}
	if releaseTagPattern.MatchString(tag) {
		t.Fatal("the new component matches the release grammar used by old centers")
	}
	for _, reserved := range []string{"v0.1.7-pm07.16", tag, historicalTag} {
		options.NodeRelease = reserved
		if _, err := BuildReinstallPlan(ctx, "cold-node", options, downloadRelease{}); err == nil {
			t.Fatalf("DD used the reserved sing-box component %s", reserved)
		}
	}
}

func TestRecordedReleaseRepository(t *testing.T) {
	resolver := NewGitHubResolver()
	const tag = "v0.1.7-pm07.3"
	const archivedID int64 = 457109976
	if resolver.repository != "wcyws/xui" {
		t.Fatalf("new release repository = %s", resolver.repository)
	}
	if ResolverForRecordedRelease(resolver, tag, 464488889) != resolver || ResolverForRecordedRelease(resolver, "another-tag", archivedID) != resolver {
		t.Fatal("a different release selected the archived repository")
	}
	archived := ResolverForRecordedRelease(resolver, tag, archivedID).(*GitHubResolver)
	if archived.repository != "wcyws/xui-releases" || archived.client != resolver.client || archived == resolver {
		t.Fatal("recorded task lost its original release identity")
	}
}
