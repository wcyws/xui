package bootstrap

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	"github.com/wcyws/xui/internal/node/install"
	"github.com/wcyws/xui/internal/node/xray"
)

// CoreConfirmation records this execution's confirmation, never a new Core start.
type CoreConfirmation struct {
	RootTaskID     string `json:"root_task_id"`
	PreviousTaskID string `json:"previous_task_id"`
	OwnerSHA256    string `json:"owner_sha256"`
	OSBootID       string `json:"os_boot_id"`
	CoreBootID     string `json:"core_boot_id"`
	FactsSHA256    string `json:"facts_sha256"`
}

type ExistingCoreInput struct {
	RootTaskID, PreviousTaskID, OSBootID string
	Original                             Result
}

// CanConfirmExistingCore accepts only the complete installation receipt that
// returned at Core start confirmation. Agent/health or truncated unknowns do
// not establish that the management tail remains unexecuted.
func CanConfirmExistingCore(plan Plan, root string, old Result) bool {
	r := old.Receipt
	if root == "" || (old.RetryRoot != "" && old.RetryRoot != root) || old.NodeID != plan.NodeID || old.PlanID != plan.ID || old.NodeRelease != plan.Release.Tag || old.SourceCommit != plan.Release.Commit || old.MetadataCommit != plan.Release.MetadataCommit || old.ReleaseID != plan.Release.ID || old.Outcome != "unknown" || old.Phase != "unknown" || old.ErrorCode != "bootstrap.core-start_failed" || old.Confirmation != nil || r == nil {
		return false
	}
	if r.Outcome != "unknown" || r.Phase != "core-start" || r.ErrorCode != old.ErrorCode || r.NodeID != plan.NodeID || r.NodeRelease != plan.Release.Tag || r.CoreType != plan.Options.Core.Type || r.CoreVersion != plan.Options.Core.Version || (r.Arch != "amd64" && r.Arch != "arm64") || r.AgentConfigSHA256 != digest(plan.AgentConfig) || r.ObservedAt.IsZero() || r.CoreBootID != "" || r.CoreConfigSHA256 != "" || r.Health != nil || r.HealthRequestID != "" || r.SnapshotRequestID != "" || len(r.Snapshot) != 0 {
		return false
	}
	return slices.Equal(r.CompletedActions, []string{"verified-assets", "installed-cli", "installed-core", "init-detect", "init-dirs", "init-state", "init-agent-config", "init-agent", "init-units", "core-checked"})
}

type existingCoreFacts struct {
	Owner       install.BootstrapOwnership `json:"owner"`
	OwnerSHA256 string                     `json:"owner_sha256"`
	OSBootID    string                     `json:"os_boot_id"`
	CoreBootID  string                     `json:"core_boot_id"`
	Arch        string                     `json:"arch"`
	Files       map[string]string          `json:"files"`
}

func existingCoreFiles(plan Plan, arch string) (map[string]string, error) {
	core, ok := xray.TrustedCoreDigest(plan.Options.Core.Version, arch)
	if !ok {
		return nil, errors.New("unsupported installed Core")
	}
	binary := "/opt/xui/cores/xray/" + plan.Options.Core.Version + "/xray"
	unit, err := install.RenderXrayUnit(binary, "/etc/xui/core/config.json")
	if err != nil {
		return nil, err
	}
	agent := install.RenderAgentUnit(install.AgentUnitSpec{User: "root", WantsCore: true})
	return map[string]string{
		"/usr/local/bin/xnode":                    plan.Release.CLI[arch].SHA256,
		"/usr/local/bin/xnode-agent":              plan.Release.Agent[arch].SHA256,
		binary:                                    core,
		"/etc/xui/core/config.json":               digest(plan.CoreConfig),
		"/etc/xui/agent/config.json":              digest(plan.AgentConfig),
		"/etc/systemd/system/xray.service":        digest([]byte(unit.Content)),
		"/etc/systemd/system/xnode-agent.service": digest([]byte(agent.Content)),
	}, nil
}

func validateExistingCore(plan Plan, input ExistingCoreInput, f existingCoreFacts) error {
	o := f.Owner
	want, err := existingCoreFiles(plan, f.Arch)
	if err != nil {
		return err
	}
	wantInput, _ := json.Marshal(map[string]any{"node_release": plan.Release.Tag, "core": plan.Options.Core, "cli_sha256": plan.Release.CLI[f.Arch].SHA256, "agent_sha256": plan.Release.Agent[f.Arch].SHA256, "core_archive_sha256": plan.CoreAssets[f.Arch].SHA256, "core_config_sha256": digest(plan.CoreConfig), "agent_config_sha256": digest(plan.AgentConfig)})
	var actualInput, expectedInput any
	if json.Unmarshal(o.Input, &actualInput) != nil || json.Unmarshal(wantInput, &expectedInput) != nil || !reflect.DeepEqual(actualInput, expectedInput) || !reflect.DeepEqual(o.Files, want) || !reflect.DeepEqual(f.Files, want) || o.TaskID != input.RootTaskID || o.NodeID != plan.NodeID || o.PlanID != plan.ID || !o.Started || !o.StateInitialized || f.OSBootID != input.OSBootID || f.OSBootID == "" || f.CoreBootID == "" || len(f.OwnerSHA256) != 64 || f.Arch != input.Original.Receipt.Arch {
		return errors.New("original installation owner, files, boot or Core binding differs")
	}
	return nil
}

// ConfirmExistingCore runs only under a fresh DD admission. It never enters
// downloadScript, BeginBootstrap, InitNode or StartConfiguredCore. Its second
// Run rechecks all facts under the original installation lock before actions.
func (s *Service) ConfirmExistingCore(ctx context.Context, operationID string, plan Plan, input ExistingCoreInput, save func(Result, int) error) (Result, error) {
	out := resultForPlan(plan, "running")
	out.RetryRoot, out.Phase = input.RootTaskID, "confirm-core"
	if operationID == input.PreviousTaskID || input.PreviousTaskID == "" || !CanConfirmExistingCore(plan, input.RootTaskID, input.Original) {
		return out, errors.New("only the original Core confirmation failure permits this management tail")
	}
	fail := func(code string, cause error) (Result, error) {
		out.Outcome, out.ErrorCode = "unknown", code
		return out, errors.Join(cause, save(out, 0))
	}
	if err := save(out, 0); err != nil {
		return out, err
	}
	script := existingCoreScript(plan)
	probe, err := s.transport.Run(ctx, plan.NodeID, "/bin/sh -s", []byte(script+"check_agent_stopped\nread_facts\n"))
	var facts existingCoreFacts
	if err != nil || probe.ExitCode != 0 || json.Unmarshal(probe.Stdout, &facts) != nil {
		return fail("bootstrap.core_confirmation_unknown", errors.Join(errors.New("original Core facts unavailable"), err))
	}
	if err := validateExistingCore(plan, input, facts); err != nil {
		return fail("bootstrap.core_confirmation_conflict", err)
	}
	fingerprint := digest([]byte(strings.TrimSpace(string(probe.Stdout))))
	out.Confirmation = &CoreConfirmation{RootTaskID: input.RootTaskID, PreviousTaskID: input.PreviousTaskID, OwnerSHA256: facts.OwnerSHA256, OSBootID: facts.OSBootID, CoreBootID: facts.CoreBootID, FactsSHA256: fingerprint}
	if err := save(out, 1); err != nil {
		return out, err
	}
	script += "expected=" + shellSingleQuote(fingerprint) + "\n" + existingManagementTail
	remote, runErr := s.transport.Run(ctx, plan.NodeID, "/bin/sh -s", []byte(script))
	var wire struct {
		Phase, Outcome, ErrorCode string
		CompletedActions          []string `json:"completed_actions"`
		Health, Snapshot          command.CommandResponse
		FactsSHA256               string `json:"facts_sha256"`
	}
	if json.Unmarshal(remote.Stdout, &wire) != nil || runErr != nil || remote.ExitCode != 0 || wire.Outcome != "managed" || wire.Phase != "completed" || wire.FactsSHA256 != fingerprint || !wire.Health.OK || !wire.Snapshot.OK {
		out.Phase = wire.Phase
		if wire.Outcome == "unknown" {
			out.Receipt = &Receipt{NodeID: plan.NodeID, Arch: facts.Arch, NodeRelease: plan.Release.Tag, CoreType: plan.Options.Core.Type, CoreVersion: plan.Options.Core.Version, Outcome: "unknown", Phase: wire.Phase, CompletedActions: wire.CompletedActions, ObservedAt: time.Now().UTC()}
		}
		return fail("bootstrap.management_tail_unknown", errors.Join(errors.New("management tail did not complete"), runErr))
	}
	r := Receipt{NodeID: plan.NodeID, Arch: facts.Arch, NodeRelease: plan.Release.Tag, CoreType: plan.Options.Core.Type, CoreVersion: plan.Options.Core.Version,
		Outcome: "managed", Phase: "completed", CompletedActions: wire.CompletedActions, AgentConfigSHA256: facts.Files["/etc/xui/agent/config.json"], CoreConfigSHA256: facts.Files["/etc/xui/core/config.json"],
		CoreBootID: facts.CoreBootID, HealthRequestID: wire.Health.RequestID, SnapshotRequestID: wire.Snapshot.RequestID, Snapshot: wire.Snapshot.Data, ObservedAt: time.Now().UTC()}
	if json.Unmarshal(wire.Health.Data, &r.Health) != nil {
		return fail("bootstrap.management_tail_unknown", errors.New("management health receipt unavailable"))
	}
	out.Receipt = &r
	if err := VerifyConfirmedBootstrap(plan, r, *out.Confirmation); err != nil {
		return fail("bootstrap.receipt_mismatch", err)
	}
	out.Outcome, out.Phase = "managed", "completed"
	return out, save(out, len(r.CompletedActions))
}

func VerifyConfirmedBootstrap(plan Plan, r Receipt, c CoreConfirmation) error {
	if c.RootTaskID == "" || c.PreviousTaskID == "" || len(c.OwnerSHA256) != 64 || len(c.FactsSHA256) != 64 || c.OSBootID == "" || c.CoreBootID != r.CoreBootID || !slices.Equal(r.CompletedActions, []string{"core-confirmed", "services-enabled", "agent-started", "fresh-health", "fresh-snapshot"}) {
		return errors.New("receipt does not prove this original Core confirmation and management tail")
	}
	return verifyBootstrap(plan, r, r.CompletedActions)
}

// This fixed adapter returns safe ownership/process/file facts for Controller
// parsing; no Python or other JSON interpreter is required on the Node.
func existingCoreScript(plan Plan) string {
	binary := "/opt/xui/cores/xray/" + plan.Options.Core.Version + "/xray"
	var b strings.Builder
	fmt.Fprintf(&b, "set -eu\nbinary=%s\n", shellSingleQuote(binary))
	b.WriteString(`test "$(id -u)" = 0
test -f /run/xui-bootstrap.lock
exec 9<>/run/xui-bootstrap.lock
flock -n 9
check_agent_stopped() {
 state=$(systemctl is-active xnode-agent.service) && code=0 || code=$?
 test "$state:$code" = inactive:3
 # MainPID=0 alone also describes a service that already ran and exited.
 for property in MainPID ExecMainPID ExecMainStartTimestampMonotonic ExecMainExitTimestampMonotonic NRestarts; do
  test "$(systemctl show xnode-agent.service --property="$property" --value)" = 0
 done
}
read_facts() {
 test "$(systemctl show xray.service --property=ActiveState --value)" = active
 for unit in xray.service xnode-agent.service; do
  test "$(systemctl show "$unit" --property=FragmentPath --value)" = "/etc/systemd/system/$unit"
  test -z "$(systemctl show "$unit" --property=DropInPaths --value)"
  test "$(systemctl show "$unit" --property=NeedDaemonReload --value)" = no
 done
 pid=$(systemctl show xray.service --property=MainPID --value)
 test "$pid" -gt 0
 generation=$(sed 's/.*) //' "/proc/$pid/stat" | awk '{print $20}')
 test -n "$generation"
 test "$(stat -Lc '%d:%i' "$binary")" = "$(stat -Lc '%d:%i' "/proc/$pid/exe")"
 argv=$(sha256sum "/proc/$pid/cmdline" | cut -d ' ' -f 1)
 want=$(printf '%s\000run\000-config\000/etc/xui/core/config.json\000' "$binary" | sha256sum | cut -d ' ' -f 1)
 test "$argv" = "$want"
 confdir=$(tr '\000' '\n' < "/proc/$pid/environ" | awk -F= '($1=="xray.location.confdir" || $1=="XRAY_LOCATION_CONFDIR") && length(substr($0,index($0,"=")+1)) {print "nonempty"}')
 test -z "$confdir"
 case "$(uname -m)" in x86_64|amd64) arch=amd64;; aarch64|arm64) arch=arm64;; *) return 1;; esac
 printf '{"owner":'
 cat /var/lib/xui/bootstrap-input.json
 printf ',"owner_sha256":"%s","os_boot_id":"%s","core_boot_id":"%s:%s","arch":"%s","files":{' "$(sha256sum /var/lib/xui/bootstrap-input.json | cut -d ' ' -f 1)" "$(cat /proc/sys/kernel/random/boot_id)" "$pid" "$generation" "$arch"
`)
	paths := []string{"/usr/local/bin/xnode", "/usr/local/bin/xnode-agent", binary, "/etc/xui/core/config.json", "/etc/xui/agent/config.json", "/etc/systemd/system/xray.service", "/etc/systemd/system/xnode-agent.service"}
	for i, path := range paths {
		prefix := ""
		if i != 0 {
			prefix = ","
		}
		format := prefix + fmt.Sprintf("%q:", path) + "\"%s\""
		fmt.Fprintf(&b, " printf %s \"$(sha256sum %s | cut -d ' ' -f 1)\"\n", shellSingleQuote(format), shellSingleQuote(path))
	}
	b.WriteString(" printf '}}'\n test \"$(systemctl show xray.service --property=MainPID --value)\" = \"$pid\"\n test \"$(sed 's/.*) //' /proc/\"$pid\"/stat | awk '{print $20}')\" = \"$generation\"\n}\n")
	return b.String()
}

// Adapted from cmd/xnode/core_bootstrap.go:runManagedBootstrap's unexecuted
// tail and the installed health/snapshot CLI. The original installation lock
// spans the recheck, actions and final process/configuration verification.
const existingManagementTail = `phase=confirm-core
actions='[]'
health=null
snapshot=null
failure() { code=$?; trap - EXIT; printf '{"outcome":"unknown","phase":"%s","completed_actions":%s,"health":%s,"snapshot":%s}\n' "$phase" "$actions" "$health" "$snapshot"; exit "$code"; }
trap failure EXIT
before=$(read_facts)
test "$(printf '%s' "$before" | sha256sum | cut -d ' ' -f 1)" = "$expected"
check_agent_stopped
actions='["core-confirmed"]'
phase=enable
systemctl enable xray.service xnode-agent.service
actions='["core-confirmed","services-enabled"]'
phase=agent-start
# The original Agent unit Wants Xray. Do not let this confirmation start Core
# implicitly if it exits; the final generation check still rejects any change.
systemctl --job-mode=ignore-dependencies start xnode-agent.service
actions='["core-confirmed","services-enabled","agent-started"]'
deadline=$(( $(date +%s) + 5 ))
while test ! -S /run/xui/agent.sock; do
 test "$(date +%s)" -lt "$deadline"
 sleep 0.025
done
phase=health
health=$(/usr/local/bin/xnode agent health --json)
actions='["core-confirmed","services-enabled","agent-started","fresh-health"]'
phase=snapshot
snapshot=$(/usr/local/bin/xnode snapshot --json)
actions='["core-confirmed","services-enabled","agent-started","fresh-health","fresh-snapshot"]'
phase=verify
after=$(read_facts)
test "$(printf '%s' "$after" | sha256sum | cut -d ' ' -f 1)" = "$expected"
agent_pid=$(systemctl show xnode-agent.service --property=MainPID --value)
test "$agent_pid" -gt 0
test "$(stat -Lc '%d:%i' /usr/local/bin/xnode-agent)" = "$(stat -Lc '%d:%i' "/proc/$agent_pid/exe")"
test "$(sha256sum "/proc/$agent_pid/cmdline" | cut -d ' ' -f 1)" = "$(printf '/usr/local/bin/xnode-agent\000' | sha256sum | cut -d ' ' -f 1)"
trap - EXIT
printf '{"outcome":"managed","phase":"completed","completed_actions":%s,"facts_sha256":"%s","health":%s,"snapshot":%s}\n' "$actions" "$expected" "$health" "$snapshot"
`
