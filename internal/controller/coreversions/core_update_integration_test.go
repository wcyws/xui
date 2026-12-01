package coreversions

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	"github.com/wcyws/xui/internal/controller/tasks"
	"github.com/wcyws/xui/internal/node/xray"
	migrations "github.com/wcyws/xui/migrations/controller/tasks"
	"io"
	_ "modernc.org/sqlite"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

type coreTestNode struct{ missing bool }

func (n coreTestNode) Get(context.Context, string) (nodes.Node, error) {
	if n.missing {
		return nodes.Node{}, derrors.New(derrors.CodeNotFound, "Node absent")
	}
	return nodes.Node{}, nil
}

type coreTestAuth struct{}

func (coreTestAuth) ResolveAuth(context.Context, credentials.CredentialRef) (credentials.AuthMaterial, error) {
	return credentials.AuthMaterial{}, nil
}

type coreTestRunner struct {
	calls int
	mode  string
	plan  Plan
}

func (r *coreTestRunner) Run(_ context.Context, _ string, cmd string, stdin []byte) (sshtransport.CommandResult, error) {
	r.calls++
	if cmd != "/usr/local/bin/xnode core install --json" {
		return sshtransport.CommandResult{}, errors.New("wrong command")
	}
	if err := json.Unmarshal(stdin, &r.plan); err != nil {
		return sshtransport.CommandResult{}, err
	}
	rcp := resultFor(r.plan)
	a := r.plan.Assets["amd64"]
	arch, path, actual, installed := "amd64", "/opt/xui/cores/xray/"+r.plan.Version+"/xray", r.plan.Version, true
	rcp.Phase = "complete"
	rcp.Outcome = "installed"
	rcp.Architecture = &arch
	rcp.ArchiveSHA256 = &a.ArchiveSHA256
	rcp.BinarySHA256 = &a.BinarySHA256
	rcp.BinaryPath = &path
	rcp.ActualVersion = &actual
	rcp.Installed = &installed
	if r.mode == "wrong" {
		rcp.Version = "26.10.17"
	}
	if r.mode == "failed" {
		code := "core_existing_binary_conflict"
		rcp.Phase, rcp.Outcome, rcp.ErrorCode, rcp.Installed = "install", "failed", &code, nil
	}
	raw, _ := json.Marshal(rcp)
	if r.mode == "unknown" {
		return sshtransport.CommandResult{}, errors.New("private transport cause")
	}
	if r.mode == "nonzero" {
		return sshtransport.CommandResult{Stdout: raw, ExitCode: 17}, nil
	}
	if r.mode == "failed" {
		return sshtransport.CommandResult{Stdout: raw, ExitCode: 1}, nil
	}
	return sshtransport.CommandResult{Stdout: raw}, nil
}
func TestCoreInstallUsesOriginalTaskSQLiteAndFrozenPrivateInput(t *testing.T) {
	for _, mode := range []string{"success", "wrong", "unknown", "feedback", "nonzero", "record", "failed"} {
		t.Run(mode, func(t *testing.T) {
			ctx := context.Background()
			db, err := sql.Open("sqlite", t.TempDir()+"/controller.db")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			db.SetMaxOpenConns(1)
			if _, err := storecore.NewMigrator(db, migrations.Definitions()).Migrate(ctx); err != nil {
				t.Fatal(err)
			}
			repo := storetasks.NewRepository(db, storecore.NewTransactor(db))
			reg := tasks.NewHandlerRegistry()
			disp := tasks.NewDispatcher(tasks.NewTaskRunner(repo, reg))
			runner := &coreTestRunner{mode: mode}
			s := NewService(coreTestNode{}, runner, tasks.NewTaskCreator(repo), repo, disp, coreTestAuth{})
			if err := reg.RegisterHandler(TaskKind, s.HandleTask); err != nil {
				t.Fatal(err)
			}
			if mode == "feedback" {
				if _, err := db.Exec("CREATE TRIGGER core_feedback_fail AFTER INSERT ON task_logs WHEN NEW.source='node.core.install' BEGIN SELECT RAISE(ABORT,'feedback cause'); END;"); err != nil {
					t.Fatal(err)
				}
			}
			if mode == "record" {
				if _, err := db.Exec(`CREATE TRIGGER core_result_fail BEFORE UPDATE OF payload ON tasks WHEN json_extract(NEW.payload,'$.outcome')='installed' BEGIN SELECT RAISE(ABORT,'result record cause'); END;`); err != nil {
					t.Fatal(err)
				}
			}
			disp.Start(ctx)
			defer disp.Shutdown()
			task, err := s.Install(ctx, "worker-fir-node", "xray", "v26.9.9")
			if err != nil || task.Kind != TaskKind || task.Status != contracttask.StatusQueued {
				t.Fatal(task, err)
			}
			deadline := time.Now().Add(5 * time.Second)
			var got contracttask.Task
			for time.Now().Before(deadline) {
				got, err = repo.Get(ctx, task.ID)
				if err != nil {
					t.Fatal(err)
				}
				if got.Status != contracttask.StatusQueued && got.Status != contracttask.StatusRunning {
					break
				}
				time.Sleep(time.Millisecond)
			}
			var r Result
			if json.Unmarshal(got.Payload, &r) != nil {
				t.Fatal(string(got.Payload))
			}
			if runner.calls != 1 {
				t.Fatal("replayed", runner.calls)
			}
			if mode == "success" {
				if got.Status != contracttask.StatusSuccess || r.Outcome != "installed" || r.Installed == nil || !*r.Installed {
					t.Fatal(got, r)
				}
			} else {
				if got.Status != contracttask.StatusFailed {
					t.Fatal(got)
				}
				if mode == "feedback" && (r.Outcome != "partial" || r.Installed == nil || !*r.Installed || *r.ErrorCode != "core_feedback_failed") {
					t.Fatal(r)
				}
				if mode == "unknown" && (r.Outcome != "unknown" || r.SSHExitCode != nil) {
					t.Fatal(r)
				}
				if mode == "nonzero" && (r.Outcome != "partial" || r.Installed == nil || !*r.Installed || r.SSHExitCode == nil || *r.SSHExitCode != 17 || r.ErrorCode == nil || *r.ErrorCode != "core_install_failed") {
					t.Fatal(r)
				}
				if mode == "record" && (r.Outcome != "partial" || r.Installed == nil || !*r.Installed || r.ErrorCode == nil || *r.ErrorCode != "core_result_record_failed") {
					t.Fatal("record failure lost original installed fact", r)
				}
				if mode == "failed" && (r.Outcome != "failed" || r.Installed != nil || r.ErrorCode == nil || *r.ErrorCode != "core_existing_binary_conflict") {
					t.Fatal(r)
				}
			}
			expected, err := xray.BuildCoreInstallPlan("worker-fir-node", "26.9.9")
			if err != nil {
				t.Fatal(err)
			}
			praw, _ := json.Marshal(runner.plan)
			nraw, _ := json.Marshal(expected)
			if string(praw) != string(nraw) {
				t.Fatal("Controller/Node trust plan differs")
			}
			if strings.Contains(string(got.Payload), "assets") || strings.Contains(string(got.Payload), "https:") {
				t.Fatal("private plan persisted")
			}
			logs, err := repo.ListLogs(ctx, task.ID, 0)
			if err != nil {
				t.Fatal(err)
			}
			for i, l := range logs {
				if l.Sequence != int64(i+1) || strings.Contains(l.Message, "private transport cause") {
					t.Fatal(l)
				}
			}
			if err := s.RecoverInterrupted(ctx); err != nil {
				t.Fatal(err)
			}
			if runner.calls != 1 {
				t.Fatal("recovery replay")
			}
		})
	}
}

type releasesTransport struct {
	calls int
	fail  bool
}

func (r *releasesTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	r.calls++
	if req.URL.String() != "https://api.github.com/repos/XTLS/Xray-core/releases" {
		return nil, errors.New("not default page")
	}
	if r.fail {
		return nil, errors.New("private failure")
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`[{"tag_name":"v26.10.17","prerelease":true,"published_at":"2026-10-17T00:00:00Z"},{"tag_name":"v26.9.9","prerelease":true,"published_at":"2026-09-09T00:00:00Z"},{"tag_name":"not-version"}]`))}, nil
}
func TestExactTargetsAndOfficialObservationHaveNoFallback(t *testing.T) {
	for _, raw := range []string{`{"version":"26.10.17"}`, `{"version":" 26.9.9"}`, `{"version":"26.9.9","arch":"amd64"}`, `{"version":9}`, `null`} {
		if _, err := ParseVersion([]byte(raw), "xray"); err == nil {
			t.Fatal(raw)
		}
	}
	if v, err := ParseVersion([]byte(`{"version":"v26.9.9"}`), "xray"); err != nil || v != "26.9.9" {
		t.Fatal(v, err)
	}
	targets := GetVersions().Versions
	if len(targets) != 3 || targets[0].Version != "26.7.28" || targets[1].Version != "26.9.9" ||
		targets[2] != (Version{"26.11.9", "v26.11.9", "676eaf66f8f05d4d558ee7a74b4736623d3feeb9", false, 438773896}) {
		t.Fatal("unexpected Xray support set", targets)
	}
	r := &releasesTransport{}
	c := &http.Client{Transport: r}
	got, err := GetOfficialVersions(context.Background(), c)
	if err != nil || len(got.Versions) != 2 || got.Versions[0].Supported || !got.Versions[1].Supported {
		t.Fatal(got, err)
	}
	r.fail = true
	got, err = GetOfficialVersions(context.Background(), c)
	if err == nil || len(got.Versions) != 0 || r.calls != 2 {
		t.Fatal("cached fallback", got, err)
	}
}

func TestLegacyCoreInstallPlanIDs(t *testing.T) {
	for version, want := range map[string]string{
		"26.7.28": "bd89e80035c2540f2ee153cf37b71cfe8e924752a39032ed9c27febbcd42ba9f",
		"v26.9.9": "1942eb2dad76e9134d1dfd61df1b94d6b8cb504fb70099f3cc027b9fbc1f4379",
	} {
		plan, err := BuildPlan("w2275-legacy-fixture", "xray", version)
		if err != nil || plan.PlanID != want {
			t.Fatalf("legacy %s plan = %+v, %v", version, plan, err)
		}
	}
}

func TestOfficialSingBoxKeepsPrereleaseWithoutOfferingInstallation(t *testing.T) {
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != "https://api.github.com/repos/SagerNet/sing-box/releases" {
			t.Fatal(r.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`[
			{"tag_name":"v1.15.0-alpha.13","prerelease":true,"published_at":"2026-11-24T00:00:00Z"},
			{"tag_name":"v1.14.6","prerelease":false,"published_at":"2026-11-27T00:00:00Z"},
			{"tag_name":"v1.14.5","prerelease":false,"published_at":"2026-11-26T00:00:00Z"},
			{"tag_name":"v1.14.4","prerelease":false,"published_at":"2026-10-24T00:00:00Z"},
			{"tag_name":"v1.14.3","prerelease":false,"published_at":"2026-10-10T00:00:00Z"}
		]`))}, nil
	})}
	service := &Service{client: client}
	versions, err := service.Versions(context.Background(), "sing-box")
	if err != nil || len(versions.Versions) != 4 || versions.Versions[0] != (Version{"1.14.3", "v1.14.3", "7054cac5124465ffdb145870d7c01885566711b1", false, 407496210}) ||
		versions.Versions[1].Version != "1.14.4" || versions.Versions[2] != (Version{"1.14.5", "v1.14.5", "a6844a780ba173e189a018d0ac62df67cd50b8e9", false, 459694537}) ||
		versions.Versions[3] != (Version{"1.14.6", "v1.14.6", "a713aee3058f97f3facc98e85244a3e73c82dca1", false, 460843657}) ||
		versions.ManagementUpdate == nil || *versions.ManagementUpdate != (ManagementUpdateVersion{NodeRelease: "management-v0.1.7-pm07.17", SourceNodeRelease: "v0.1.7-pm07.16"}) {
		t.Fatal(versions, err)
	}
	wantUpdates := []ManagementUpdateVersion{
		{NodeRelease: "management-v0.1.7-pm07.17", SourceNodeRelease: "v0.1.7-pm07.16", CoreVersion: "1.14.5"},
		{NodeRelease: "management-v0.1.7-pm07.18", SourceNodeRelease: "v0.1.7-pm07.7", CoreVersion: "1.14.4"},
		{NodeRelease: "management-v0.1.7-pm07.19", SourceNodeRelease: "management-v0.1.7-pm07.18", CoreVersion: "1.14.4"},
		{NodeRelease: "management-v0.1.7-pm07.21", SourceNodeRelease: "bootstrap-v0.1.7-pm07.20", CoreVersion: "1.14.6"},
		{NodeRelease: "management-v0.1.7-pm07.22", SourceNodeRelease: "management-v0.1.7-pm07.21", CoreVersion: "1.14.6"},
		{NodeRelease: "management-v0.1.7-pm07.23", SourceNodeRelease: "management-v0.1.7-pm07.18", CoreVersion: "1.14.4"},
	}
	if !reflect.DeepEqual(versions.ManagementUpdates, wantUpdates) || len(GetVersions().ManagementUpdates) != 0 {
		t.Fatalf("unexpected management choices: %+v", versions.ManagementUpdates)
	}
	official, err := service.Official(context.Background(), "sing-box")
	if err != nil || len(official.Versions) != 5 || !official.Versions[0].Prerelease ||
		official.Versions[0].Supported || !official.Versions[1].Supported || !official.Versions[2].Supported || !official.Versions[3].Supported || !official.Versions[4].Supported {
		t.Fatal(official, err)
	}
	if _, err := BuildPlan("xray-node", "xray", "1.14.4"); err == nil {
		t.Fatal("sing-box release was accepted by the Xray install endpoint")
	}
}

func TestSingBoxInstallPlanKeepsExistingPurposes(t *testing.T) {
	const node = "7a2c6d524ac6d68f54b09a11b5e49fd3"
	for version, want := range map[string]string{
		"1.14.3": "8fc30236d794b50514434a2a2d2369d8fccce2dc59719b1eab1aea8fd77465df",
		"1.14.4": "237f02f2f37077a5f164b207f64cc77e50c706326fa420a870fbc913220cf258",
	} {
		for _, target := range []string{version, "v" + version} {
			plan, err := BuildPlan(node, catalog.SingBox, target)
			if err != nil || plan.PlanID != want || plan.TargetCore() != catalog.SingBox || plan.Version != version || len(plan.Assets) != 2 {
				t.Fatalf("sing-box %s plan: %+v, %v", target, plan, err)
			}
		}
	}
	plan, err := BuildPlan(node, catalog.SingBox, "1.14.5")
	if err != nil || plan.ReleaseID != 459694537 || plan.SourceCommit != "a6844a780ba173e189a018d0ac62df67cd50b8e9" ||
		plan.TargetCore() != catalog.SingBox || plan.Version != "1.14.5" || len(plan.Assets) != 2 ||
		plan.Assets["amd64"].BinarySHA256 != "c90cb751197910feabc43026491e451b8ed1800ef7d493d1e31cd32a0b6a4383" ||
		plan.Assets["arm64"].BinarySHA256 != "488fd6d94750ee902cb654cf6dd49b10b5d51f9e39c16dc4882bc55ea371fe20" {
		t.Fatalf("sing-box 1.14.5 install plan: %+v, %v", plan, err)
	}
	if _, ok := catalog.BootstrapNodeRelease(catalog.SingBox, "1.14.3"); ok {
		t.Fatal("install-only version 1.14.3 became eligible for management bootstrap")
	}
	plan, err = BuildPlan(node, catalog.SingBox, "1.14.6")
	if err != nil || plan.ReleaseID != 460843657 || plan.SourceCommit != "a713aee3058f97f3facc98e85244a3e73c82dca1" || len(plan.Assets) != 2 ||
		plan.Assets["amd64"].BinarySHA256 != "b25ff28e2c9e90e1d2f201736d156200f2d5cd22ce98578e40bdbb6c2cfc31d2" ||
		plan.Assets["arm64"].BinarySHA256 != "81d8832df1ff9b1bcc6a20edbd7e61507293537d950a03dc7b8e1bd50c18af22" {
		t.Fatalf("sing-box 1.14.6 install plan: %+v, %v", plan, err)
	}
	if tag, ok := catalog.BootstrapNodeRelease(catalog.SingBox, "1.14.6"); !ok || tag != "bootstrap-v0.1.7-pm07.24" || !catalog.IsSingBoxManagedVersion("1.14.6") ||
		!catalog.IsSingBoxDeploymentCandidateVersion("1.14.6") {
		t.Fatal("unexpected 1.14.6 management observation, bootstrap or deployment candidate qualification")
	}
	for version, want := range map[string]string{"1.14.4": "v0.1.7-pm07.13", "1.14.5": "v0.1.7-pm07.16"} {
		if tag, ok := catalog.BootstrapNodeRelease(catalog.SingBox, version); !ok || tag != want {
			t.Fatalf("unexpected sing-box %s management bootstrap pairing: %s, %t", version, tag, ok)
		}
		if !catalog.IsSingBoxManagedVersion(version) || !catalog.IsSingBoxDeploymentCandidateVersion(version) {
			t.Fatalf("sing-box %s lost its runtime or deployment candidate qualification", version)
		}
	}
	for _, arch := range []string{"amd64", "arm64"} {
		if release, asset, ok := catalog.ControllerAsset(catalog.SingBox, catalog.ConfigChecker, arch); !ok || release.Version != "1.14.4" || !strings.HasSuffix(asset.URL, "-musl.tar.gz") {
			t.Fatalf("original sing-box configuration checker changed: %+v %+v", release, asset)
		}
		if release, _, ok := catalog.ControllerAsset(catalog.Xray, catalog.ProxyClient, arch); !ok || release.Version != "26.11.9" {
			t.Fatalf("original Xray proxy client changed: %+v", release)
		}
		for _, version := range []string{"1.14.4", "1.14.5", "1.14.6"} {
			release, checker, ok := catalog.SingBoxCheckerAsset("v"+version, arch)
			native, nativeOK := catalog.LookupAsset(catalog.SingBox, version, arch)
			if !ok || !nativeOK || release.Version != version || !strings.HasSuffix(checker.URL, "-musl.tar.gz") || checker.BinarySHA256 == native.BinarySHA256 {
				t.Fatalf("sing-box %s %s checker: %+v %+v", version, arch, release, checker)
			}
		}
	}
	for _, target := range []string{"1.14.3", "v1.14.3", "1.14.7", " 1.14.5", "vv1.14.5"} {
		if _, ok := catalog.SingBoxDraftVersion(target); ok {
			t.Fatalf("unexpected sing-box draft target %q", target)
		}
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
