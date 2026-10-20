//go:build linux

package events

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/contracts/command"
	contracttraffic "github.com/wcyws/xui/internal/contracts/traffic"
	policy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/cert"
	"github.com/wcyws/xui/internal/node/deploy"
	"github.com/wcyws/xui/internal/node/deploy/xrayconfig"
	"github.com/wcyws/xui/internal/node/install"
	"github.com/wcyws/xui/internal/node/quota"
	"github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
	"github.com/wcyws/xui/internal/node/xray"
	"time"
)

const RestoreIDMetaKey = "state.restore.id"

func RestoreDirectory(dbPath, id string) (string, error) {
	if id == "" || filepath.Base(id) != id || id == "." || id == ".." {
		return "", errors.New("invalid restore ID")
	}
	return filepath.Join(dbPath+".recovery", id), nil
}

func LoadServiceFiles(ctx context.Context) ([]string, error) {
	paths := []string{}
	for _, unit := range []string{"xray.service", "xnode-agent.service"} {
		output, err := exec.CommandContext(ctx, "systemctl", "show", unit, "--property=FragmentPath", "--property=DropInPaths").Output()
		if err != nil {
			return nil, err
		}
		found := false
		for _, line := range strings.Split(string(output), "\n") {
			key, value, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			if key == "FragmentPath" {
				if !filepath.IsAbs(value) {
					return nil, errors.New("loaded service fragment unavailable")
				}
				paths = append(paths, value)
				found = true
			}
			if key == "DropInPaths" {
				for _, path := range strings.Fields(value) {
					paths = append(paths, path)
				}
			}
		}
		if !found {
			return nil, errors.New("loaded service fragment unavailable")
		}
	}
	return paths, nil
}

// ValidateTarget only reads the prepared management foundation. It does not
// migrate/replace a target DB, issue a certificate, stop or rebuild a Core.
func ValidateTarget(ctx context.Context, p *RuntimePackage, statePath, agentConfigPath, api string) error {
	m := p.Manifest
	detected := install.NewEnvironmentDetector().Detect()
	if detected.IsErr() {
		return detected.Err()
	}
	env := detected.Value()
	if env.OS != "debian" || (env.OSVersion != "12" && env.OSVersion != "13") || (env.Arch != "amd64" && env.Arch != "arm64") || !env.Systemd.Available || !env.IsRoot {
		return errors.New("Node recovery requires a prepared Debian 12/13 target")
	}
	if m.Architecture != runtime.GOARCH || m.Layout.StateDBPath != statePath || m.Layout.AgentConfigPath != agentConfigPath || m.Layout.APIAddress != api {
		return errors.New("Node package platform or canonical configuration mismatch")
	}
	if err := ValidateContents(ctx, p); err != nil {
		return err
	}
	original, err := os.ReadFile(p.PathFor(agentConfigPath))
	if err != nil {
		return err
	}
	target, err := os.ReadFile(agentConfigPath)
	if err != nil {
		return err
	}
	if !bytes.Equal(original, target) {
		return errors.New("prepared target Agent configuration differs")
	}
	configured, err := xray.NewRuntimeStatusProvider().GetLoadedCore(ctx)
	if err != nil {
		return err
	}
	if configured != m.Layout.Core {
		return errors.New("prepared target Core binding differs")
	}
	services, err := LoadServiceFiles(ctx)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(services, m.Layout.ServiceFiles) {
		return errors.New("prepared target service binding differs")
	}
	for _, e := range m.Entries {
		if e.Purpose != "dependency" {
			continue
		}
		digest, err := FileSHA256(ctx, e.Path)
		if err != nil {
			return err
		}
		info, err := os.Stat(e.Path)
		if err != nil {
			return err
		}
		if digest != e.SHA256 || uint32(info.Mode().Perm()) != e.Mode {
			return errors.New("prepared target exact dependency differs")
		}
	}
	// A readable existing identity is authoritative even before a business Push.
	u := url.URL{Scheme: "file", Path: statePath}
	db, err := sql.Open("sqlite", u.String()+"?mode=ro")
	if err == nil {
		defer db.Close()
		node, readErr := core.NewMetaRepository(db).GetMeta(core.NodeIDMetaKey)
		if readErr == nil && node != m.NodeID {
			return errors.New("prepared target Node identity differs")
		}
	}
	source, err := PackageSource(p)
	if err != nil {
		return err
	}
	status, err := xray.NewRuntimeStatusProvider().GetRuntimeStatus(ctx)
	if err != nil {
		return err
	}
	dependencies, err := RuntimeDependencies(source.CompleteConfig, m.Layout.Core.Binary, status.PID)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(dependencies, m.Layout.Dependencies) {
		return errors.New("prepared target Core dependency origins differ")
	}
	certificateFiles, err := RuntimeCertificates(source.CompleteConfig, m.Layout.Core.Binary, status.PID)
	if err != nil {
		return err
	}
	if len(certificateFiles) != len(m.Layout.CertificateFiles) {
		return errors.New("prepared target certificate origins differ")
	}
	for name, path := range certificateFiles {
		if m.Layout.CertificateFiles[name] != path {
			return errors.New("prepared target certificate origins differ")
		}
	}
	var config any
	if err := json.Unmarshal(source.CompleteConfig, &config); err != nil {
		return err
	}
	rewritePackagePaths(config, p)
	raw, err := json.Marshal(config)
	if err != nil {
		return err
	}
	path := filepath.Join(p.Directory, "check-config.json")
	if err := os.WriteFile(path, raw, 0600); err != nil {
		return err
	}
	_, err = xray.TestConfig(m.Layout.Core.Binary, path)
	return err
}
func rewritePackagePaths(value any, p *RuntimePackage) {
	switch v := value.(type) {
	case map[string]any:
		for key, x := range v {
			if s, ok := x.(string); ok && (p.PathFor(s) != "" || p.PathFor(p.Manifest.Layout.CertificateFiles[s]) != "") {
				path := p.PathFor(s)
				if path == "" {
					path = p.PathFor(p.Manifest.Layout.CertificateFiles[s])
				}
				v[key] = path
			} else {
				rewritePackagePaths(x, p)
			}
		}
	case []any:
		for _, x := range v {
			rewritePackagePaths(x, p)
		}
	}
}

func PackageSource(p *RuntimePackage) (deploy.CurrentBundleConfig, error) {
	db, err := sql.Open("sqlite", "file:"+p.Database+"?mode=ro")
	if err != nil {
		return deploy.CurrentBundleConfig{}, err
	}
	defer db.Close()
	running, err := stateslots.NewRunningConfigRepo(db).Get()
	if err != nil || running == nil {
		return deploy.CurrentBundleConfig{}, errors.Join(err, errors.New("Node package confirmed source missing"))
	}
	original := filepath.Join(p.Manifest.Layout.StateDBPath+".bundles", hex.EncodeToString([]byte(running.RunningRevisionID))+".json")
	path := p.PathFor(original)
	if path == "" {
		return deploy.CurrentBundleConfig{}, errors.New("Node package complete Bundle missing")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return deploy.CurrentBundleConfig{}, err
	}
	var decoded bundle.Bundle
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return deploy.CurrentBundleConfig{}, err
	}
	m := decoded.Manifest()
	if m.SchemaVersion != bundle.SchemaVersionV2 || m.NodeID != p.Manifest.NodeID || m.RevisionID != running.RunningRevisionID || m.CoreType != "xray" || m.CoreVersion != p.Manifest.CoreVersion || running.BinaryPath != p.Manifest.Layout.Core.Binary || running.ConfigPath != p.Manifest.Layout.Core.ConfigPath {
		return deploy.CurrentBundleConfig{}, errors.New("Node package source binding mismatch")
	}
	return deploy.CurrentBundleConfig{NodeID: m.NodeID, RevisionID: m.RevisionID, CoreType: m.CoreType, CoreVersion: m.CoreVersion, Core: p.Manifest.Layout.Core, CompleteConfig: decoded.CoreConfig(), TrafficPolicyJSON: decoded.TrafficPolicy()}, nil
}

func ValidateContents(ctx context.Context, p *RuntimePackage) error {
	supported, err := core.SupportedNodeSchema(ctx, p.Directory)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(supported, p.Manifest.Schema) {
		return errors.New("unsupported Node schema identities")
	}
	source, err := PackageSource(p)
	if err != nil {
		return err
	}
	members, err := PackageMembers(source)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(members, p.Manifest.Members) {
		return errors.New("Node package complete member evidence differs")
	}
	serviceMembers, err := PackageServices(source)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(serviceMembers, p.Manifest.Services) {
		return errors.New("Node package complete service evidence differs")
	}

	assets, err := runtimeAssetNames(source.CompleteConfig)
	if err != nil {
		return err
	}
	for _, name := range assets {
		found := false
		for _, path := range p.Manifest.Layout.Dependencies {
			if strings.HasSuffix(path, "/"+filepath.Clean(name)) {
				found = true
			}
		}
		if !found {
			return errors.New("Node package referenced Core asset missing")
		}
	}
	for _, path := range p.Manifest.Layout.Dependencies {
		found := false
		for _, name := range assets {
			if strings.HasSuffix(path, "/"+filepath.Clean(name)) {
				found = true
			}
		}
		if !found {
			return errors.New("Node package unreferenced Core dependency")
		}
	}
	root := filepath.Join(filepath.Dir(p.Manifest.Layout.StateDBPath), "certificates")
	allowed := map[string]string{p.Manifest.Layout.StateDBPath: "database", p.Manifest.Layout.AgentConfigPath: "agent-config", source.Core.ConfigPath: "config", source.Core.Binary: "dependency", p.Manifest.Layout.AgentBinary: "dependency", p.Manifest.Layout.CLIBinary: "dependency", filepath.Join(p.Manifest.Layout.StateDBPath+".bundles", hex.EncodeToString([]byte(source.RevisionID))+".json"): "source"}
	for _, path := range append(append([]string{}, p.Manifest.Layout.ServiceFiles...), p.Manifest.Layout.Dependencies...) {
		allowed[path] = "dependency"
	}
	relative, err := relativeCertificateNames(source.CompleteConfig)
	if err != nil {
		return err
	}
	if len(relative) != len(p.Manifest.Layout.CertificateFiles) {
		return errors.New("Node package certificate origins incomplete")
	}
	for _, name := range relative {
		path := p.Manifest.Layout.CertificateFiles[name]
		if !filepath.IsAbs(path) {
			return errors.New("Node package relative certificate origin unavailable")
		}
		allowed[path] = "config-file"
	}
	var config any
	if err := json.Unmarshal(source.CompleteConfig, &config); err != nil {
		return err
	}
	for _, path := range ReferencedFiles(config) {
		if _, ok := allowed[path]; !ok {
			allowed[path] = "config-file"
		}
	}
	db, err := sql.Open("sqlite", "file:"+p.Database+"?mode=ro")
	if err != nil {
		return err
	}
	defer db.Close()
	var records cert.CertificateInstallations
	raw, err := core.NewMetaRepository(db).GetMeta(cert.CertificateInstallationsMetaKey)
	if err == nil {
		if err := json.Unmarshal([]byte(raw), &records); err != nil {
			return err
		}
		for _, r := range records {
			allowed[r.CertificatePath] = "certificate"
			allowed[r.PrivateKeyPath] = "certificate"
		}
	}
	for _, e := range p.Manifest.Entries {
		if strings.HasPrefix(e.Path, root+string(filepath.Separator)) && e.Purpose == "certificate" {
			if strings.HasSuffix(e.Path, "/policy.json") {
				var saved cert.SavedPolicy
				if err := ReadJSON(p.EntryPath(e), &saved); err != nil {
					return err
				}
				if err := saved.Policy.Validate(); err != nil {
					return err
				}
				if saved.Policy.NodeID != p.Manifest.NodeID {
					return errors.New("Node certificate profile identity differs")
				}
			}
			delete(allowed, e.Path)
			continue
		}
		if allowed[e.Path] != e.Purpose {
			return fmt.Errorf("unsupported Node package file purpose %q", e.Purpose)
		}
		delete(allowed, e.Path)
	}
	if len(allowed) != 0 {
		return errors.New("Node package required file missing")
	}
	return nil
}

// PreserveCurrentFacts replaces the candidate's entire measured counter set
// and received traffic metadata from the final readable snapshot. No MAX,
// synthesized raw value, new sample or cycle reset participates.
func PreserveCurrentFacts(ctx context.Context, current, candidate string) error {
	db, err := sql.Open("sqlite", candidate)
	if err != nil {
		return err
	}
	defer db.Close()
	u := url.URL{Scheme: "file", Path: current}
	if _, err := db.ExecContext(ctx, `ATTACH DATABASE ? AS current_state`, u.String()+"?mode=ro"); err != nil {
		return err
	}
	defer db.Exec(`DETACH DATABASE current_state`)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, query := range []string{`DELETE FROM traffic_counters`, `INSERT INTO traffic_counters SELECT * FROM current_state.traffic_counters`, `DELETE FROM node_meta WHERE key LIKE 'traffic.%'`, `INSERT INTO node_meta SELECT * FROM current_state.node_meta WHERE key LIKE 'traffic.%'`} {
		if _, err := tx.ExecContext(ctx, query); err != nil {
			return err
		}
	}
	var oldRaw, newRaw string
	if err := tx.QueryRowContext(ctx, `SELECT policy_json FROM current_state.current_traffic_policy WHERE singleton_id=1`).Scan(&oldRaw); err != nil {
		return err
	}
	if err := tx.QueryRowContext(ctx, `SELECT policy_json FROM current_traffic_policy WHERE singleton_id=1`).Scan(&newRaw); err != nil {
		return err
	}
	var oldPolicy, newPolicy policy.TrafficPolicyDocument
	if err := json.Unmarshal([]byte(oldRaw), &oldPolicy); err != nil {
		return err
	}
	if err := json.Unmarshal([]byte(newRaw), &newPolicy); err != nil {
		return err
	}
	newPolicy.NodeQuotaBytes = oldPolicy.NodeQuotaBytes
	newPolicy.NodeUsageMode = oldPolicy.NodeUsageMode
	raw, err := json.Marshal(newPolicy)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE current_traffic_policy SET policy_json=?,node_usage_mode=? WHERE singleton_id=1`, string(raw), newPolicy.NodeUsageMode); err != nil {
		return err
	}
	return tx.Commit()
}

// InstallCoordinatedState runs only in the external CLI, after the real Agent
// and all old holders have exited. The already-validated candidate gets the
// explicit coordinate and every current B before the new RunAgent can start.
func InstallCoordinatedState(ctx context.Context, p *RuntimePackage, prep command.StatePreparation, plan command.StateImportPlan, receipt *command.StateRestoreResult) error {
	if plan.RestoreID != prep.RestoreID || plan.NodeID != prep.NodeID || plan.PackageSHA256 != prep.PackageSHA256 || plan.Basis.RestoreID != plan.RestoreID || plan.Basis.NodeID != plan.NodeID || plan.Basis.PackageSHA256 != plan.PackageSHA256 {
		return errors.New("Node restore plan association differs")
	}
	if len(plan.Basis.Clients) != len(prep.Start.Clients) || !reflect.DeepEqual(plan.Basis.Previous, prep.Start.Recovery) {
		return errors.New("Node restore contribution baseline differs")
	}
	starts := map[string]contracttraffic.DirectionalTrafficObservation{}
	for _, c := range prep.Start.Clients {
		starts[c.ScopeID] = c
	}
	for _, b := range plan.Basis.Clients {
		c, ok := starts[b.ClientID]
		if !ok || b.StartUplink != c.UplinkTotal || b.StartDownlink != c.DownlinkTotal {
			return errors.New("Node restore measured baseline differs")
		}
		up, down, err := contracttraffic.ContributionCoordinates(prep.Start, c)
		if err != nil || b.BookedUplink < up || b.BookedDownlink < down {
			return errors.Join(err, errors.New("Node restore booked contribution precedes proven baseline"))
		}
		if _, _, err := contracttraffic.ContributionCoordinates(contracttraffic.TrafficContributionSnapshot{NodeID: plan.NodeID, Recovery: &plan.Basis}, c); err != nil {
			return err
		}
		delete(starts, b.ClientID)
	}
	db, err := core.OpenStateDB(p.Database)
	if err != nil {
		return err
	}
	meta := core.NewMetaRepository(db)
	received := statepolicy.NewEligibilityStore(meta, statepolicy.NewRepository(db))
	needed := map[string]bool{}
	for _, m := range p.Manifest.Members {
		needed[m.ClientID] = true
	}
	for _, r := range plan.Eligibilities {
		if !needed[r.ClientID] {
			db.Close()
			return errors.New("Node restore eligibility member differs")
		}
		if err := received.SaveEligibility(ctx, policy.EligibilityRequest{NodeID: plan.NodeID, ReceivedEligibility: r}); err != nil {
			db.Close()
			return err
		}
		delete(needed, r.ClientID)
	}
	if len(needed) != 0 {
		db.Close()
		return errors.New("Node restore current eligibility incomplete")
	}
	if err := statepolicy.NewRecoveryStore(meta).SaveRecoveryBasis(plan.Basis); err != nil {
		db.Close()
		return err
	}
	if err := meta.SetMeta(RestoreIDMetaKey, plan.RestoreID); err != nil {
		db.Close()
		return err
	}
	source, err := PackageSource(p)
	if err != nil {
		db.Close()
		return err
	}
	planNow, err := quota.EvaluateAllPolicies(ctx, plan.NodeID, received, counters.NewCounterRepo(db), time.Now())
	if err != nil {
		db.Close()
		return err
	}
	effective, err := xrayconfig.PrepareEffectiveConfig(source.CompleteConfig, planNow)
	if err != nil {
		db.Close()
		return err
	}
	effectivePath := filepath.Join(p.Directory, "startup-config.json")
	if err := os.WriteFile(effectivePath, effective, 0600); err != nil {
		db.Close()
		return err
	}
	if err := db.Close(); err != nil {
		return err
	}
	retained := prep.OriginalDirectory
	if err := core.RestoreNodeDB(p.Manifest.Layout.StateDBPath, p.Database, retained); err != nil {
		return err
	}
	receipt.DatabaseInstalled = true
	receipt.AlignmentInstalled = true
	if err := WriteJSON(filepath.Join(retained, "result.json"), receipt); err != nil {
		return err
	}
	for _, e := range p.Manifest.Entries {
		if e.Purpose == "database" || e.Purpose == "dependency" {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(e.Path), 0700); err != nil {
			return err
		}
		if _, err := os.Stat(e.Path); err == nil {
			saved := filepath.Join(retained, "files", filepath.Base(e.Name))
			if err := os.MkdirAll(filepath.Dir(saved), 0700); err != nil {
				return err
			}
			if err := CopyPrivate(ctx, e.Path, saved, os.FileMode(e.Mode)); err != nil {
				return err
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		temp, err := os.CreateTemp(filepath.Dir(e.Path), ".node-install-")
		if err != nil {
			return err
		}
		tempPath := temp.Name()
		temp.Close()
		os.Remove(tempPath)
		sourcePath := p.EntryPath(e)
		if e.Purpose == "config" {
			sourcePath = effectivePath
		}
		if err := CopyPrivate(ctx, sourcePath, tempPath, os.FileMode(e.Mode)); err != nil {
			return err
		}
		if err := os.Rename(tempPath, e.Path); err != nil {
			return err
		}
	}
	receipt.Outcome = "starting"
	receipt.Phase = "runtime"
	return WriteJSON(filepath.Join(retained, "result.json"), receipt)
}

// AgentServicePID and StopAgent use the installed original unit. A CLI process
// stays outside that unit, so it can wait for true process/DB termination.
func AgentServicePID(ctx context.Context) (int, error) {
	output, err := exec.CommandContext(ctx, "systemctl", "show", "xnode-agent.service", "--property=MainPID", "--value").Output()
	if err != nil {
		return 0, err
	}
	var pid int
	if _, err := fmt.Sscanf(strings.TrimSpace(string(output)), "%d", &pid); err != nil {
		return 0, err
	}
	return pid, nil
}
func StopAgent(ctx context.Context) (int, error) {
	before, err := AgentServicePID(ctx)
	if err != nil {
		return 0, err
	}
	if err := exec.CommandContext(ctx, "systemctl", "stop", "xnode-agent.service").Run(); err != nil {
		return before, err
	}
	after, err := AgentServicePID(ctx)
	if err != nil {
		return before, err
	}
	if after != 0 {
		return before, errors.New("old Agent still active")
	}
	if before > 0 {
		raw, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", before))
		if err == nil {
			_, tail, _ := strings.Cut(string(raw), ") ")
			if !strings.HasPrefix(tail, "Z") {
				return before, errors.New("old Agent process has not exited")
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return before, err
		}
	}
	return before, nil
}
