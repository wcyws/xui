package systemops

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/controller/tasks"
	"golang.org/x/crypto/ssh"
)

const SystemUpgradeTaskKind = "node.system.upgrade"
const systemUpgradePrefix = "LC_ALL=C DEBIAN_FRONTEND=noninteractive UCF_FORCE_CONFFOLD=1 NEEDRESTART_MODE=l apt-get -q=1 -y -o Dpkg::Options::=--force-confold -o APT::Update=false -o APT::Get::Upgrade-Allow-New=false -o APT::Get::AutomaticRemove=false -o APT::Get::AutomaticRemove::Kernels=false -o APT::Get::Purge=false -o APT::Get::Force-Yes=false -o APT::Get::allow-downgrades=false -o APT::Get::allow-change-held-packages=false -o APT::Get::allow-remove-essential=false -o APT::Get::AllowUnauthenticated=false -o APT::Ignore-Hold=false "
const systemPackagesCommand = "LC_ALL=C dpkg-query -W -f='${Package}\\t${Version}\\t${Architecture}\\t${db:Status-Status}\\n'"
const systemRebootProbe = "if command -v needrestart >/dev/null 2>&1; then LC_ALL=C DEBIAN_FRONTEND=noninteractive NEEDRESTART_MODE=l needrestart -b -k -r l; else printf '%s\\n' 'XUI_NEEDRESTART_UNAVAILABLE'; fi"

func ValidUpgradeMode(mode string) bool { return mode == "upgrade" || mode == "dist-upgrade" }

type SystemPackage struct {
	Name         string `json:"name"`
	Version      string `json:"version"`
	Architecture string `json:"architecture"`
	Status       string `json:"status"`
}
type SystemPackageSnapshot struct {
	ObservedAt time.Time       `json:"observed_at"`
	Packages   []SystemPackage `json:"packages"`
}
type SystemPackageChange struct {
	Name         string         `json:"name"`
	Architecture string         `json:"architecture"`
	Before       *SystemPackage `json:"before"`
	After        *SystemPackage `json:"after"`
}
type SystemRebootObservation struct {
	Source         string    `json:"source"`
	ObservedAt     time.Time `json:"observed_at"`
	Version        string    `json:"version"`
	KernelStatus   int       `json:"kernel_status"`
	RunningKernel  string    `json:"running_kernel"`
	ExpectedKernel string    `json:"expected_kernel"`
}
type SystemUpgradeResult struct {
	NodeID            string                   `json:"node_id"`
	Mode              string                   `json:"mode"`
	Outcome           string                   `json:"outcome"`
	ExitCode          *int                     `json:"exit_code"`
	Before            *SystemPackageSnapshot   `json:"before"`
	After             *SystemPackageSnapshot   `json:"after"`
	Changes           []SystemPackageChange    `json:"changes"`
	RebootRequired    *bool                    `json:"reboot_required"`
	RebootObservation *SystemRebootObservation `json:"reboot_observation"`
	ErrorCode         string                   `json:"error_code,omitempty"`
}
type systemUpgradeAuthorization struct{ nodeID, mode string }
type SystemUpgradeService struct {
	nodes      AptNodeReader
	runner     AptStreamRunner
	creator    *tasks.TaskCreator
	store      AptTaskStore
	dispatcher *tasks.Dispatcher
	admission  sync.Map
}

func NewSystemUpgradeService(nodes AptNodeReader, runner AptStreamRunner, creator *tasks.TaskCreator, store AptTaskStore, dispatcher *tasks.Dispatcher) *SystemUpgradeService {
	return &SystemUpgradeService{nodes: nodes, runner: runner, creator: creator, store: store, dispatcher: dispatcher}
}
func (s *SystemUpgradeService) RunSystemUpgrade(ctx context.Context, nodeID, mode string) (contracttask.Task, error) {
	if !ValidUpgradeMode(mode) {
		return contracttask.Task{}, derrors.New(derrors.CodeInvalid, "system upgrade requires upgrade or dist-upgrade")
	}
	if s == nil || s.nodes == nil || s.runner == nil || s.creator == nil || s.store == nil || s.dispatcher == nil {
		return contracttask.Task{}, derrors.New(derrors.CodeUnavailable, "system upgrade runtime is unavailable")
	}
	if _, err := s.nodes.Get(ctx, nodeID); err != nil {
		return contracttask.Task{}, err
	}
	raw, err := json.Marshal(SystemUpgradeResult{NodeID: nodeID, Mode: mode, Outcome: "queued"})
	if err != nil {
		return contracttask.Task{}, err
	}
	return s.dispatcher.Enqueue(func() (contracttask.Task, error) {
		t, err := s.creator.CreateTask(ctx, SystemUpgradeTaskKind, &nodeID, raw)
		if err == nil {
			s.admission.Store(t.ID, systemUpgradeAuthorization{nodeID, mode})
		}
		return t, err
	})
}

func (s *SystemUpgradeService) observePackages(ctx context.Context, nodeID string) (*SystemPackageSnapshot, error) {
	r, err := s.runner.RunStream(ctx, nodeID, systemPackagesCommand, func(sshtransport.Stream, []byte) error { return nil })
	if err != nil {
		return nil, err
	}
	if r.ExitCode != 0 {
		return nil, errors.New("dpkg package observation exited nonzero")
	}
	observed := time.Now().UTC()
	if !utf8.Valid(r.Stdout) || len(r.Stdout) == 0 || r.Stdout[len(r.Stdout)-1] != '\n' {
		return nil, errors.New("dpkg package observation is incomplete")
	}
	packages := make([]SystemPackage, 0)
	seen := make(map[string]bool)
	for _, line := range strings.Split(string(r.Stdout[:len(r.Stdout)-1]), "\n") {
		f := strings.Split(line, "\t")
		if len(f) != 4 || f[0] == "" || f[3] == "" {
			return nil, errors.New("dpkg package observation has invalid columns")
		}
		key := f[0] + "\x00" + f[2]
		if seen[key] {
			return nil, errors.New("dpkg package observation has duplicate identity")
		}
		seen[key] = true
		packages = append(packages, SystemPackage{f[0], f[1], f[2], f[3]})
	}
	return &SystemPackageSnapshot{observed, packages}, nil
}

func systemPackageChanges(before, after *SystemPackageSnapshot) []SystemPackageChange {
	if before == nil || after == nil {
		return nil
	}
	changes := make(map[string]SystemPackageChange)
	for _, p := range before.Packages {
		changes[p.Name+"\x00"+p.Architecture] = SystemPackageChange{Name: p.Name, Architecture: p.Architecture, Before: &p}
	}
	for _, p := range after.Packages {
		key := p.Name + "\x00" + p.Architecture
		c := changes[key]
		c.Name, c.Architecture, c.After = p.Name, p.Architecture, &p
		changes[key] = c
	}
	result := make([]SystemPackageChange, 0)
	for _, c := range changes {
		if c.Before == nil || c.After == nil || *c.Before != *c.After {
			result = append(result, c)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Name == result[j].Name {
			return result[i].Architecture < result[j].Architecture
		}
		return result[i].Name < result[j].Name
	})
	return result
}

var needrestartValue = regexp.MustCompile(`^[A-Za-z0-9.+:~_-]+$`)
var needrestartVersion = regexp.MustCompile(`^[0-9]+(\.[0-9]+)*$`)

func systemKernelObservation(raw []byte) *SystemRebootObservation {
	fields := make(map[string]string)
	for _, line := range strings.Split(string(raw), "\n") {
		key, value, ok := strings.Cut(line, ": ")
		if !ok || (key != "NEEDRESTART-VER" && key != "NEEDRESTART-KSTA" && key != "NEEDRESTART-KCUR" && key != "NEEDRESTART-KEXP") {
			continue
		}
		if _, exists := fields[key]; exists {
			return nil
		}
		fields[key] = value
	}
	status, err := strconv.Atoi(fields["NEEDRESTART-KSTA"])
	if err != nil || status < 0 || status > 3 || fields["NEEDRESTART-KSTA"] != strconv.Itoa(status) || !needrestartVersion.MatchString(fields["NEEDRESTART-VER"]) || !needrestartValue.MatchString(fields["NEEDRESTART-KCUR"]) || !needrestartValue.MatchString(fields["NEEDRESTART-KEXP"]) {
		return nil
	}
	return &SystemRebootObservation{"needrestart.kernel", time.Now().UTC(), fields["NEEDRESTART-VER"], status, fields["NEEDRESTART-KCUR"], fields["NEEDRESTART-KEXP"]}
}

func (s *SystemUpgradeService) HandleTask(ctx context.Context, t contracttask.Task) error {
	authorization, admitted := s.admission.LoadAndDelete(t.ID)
	if !admitted {
		return errors.New("system upgrade was not accepted by this process")
	}
	var result SystemUpgradeResult
	if err := json.Unmarshal(t.Payload, &result); err != nil {
		return err
	}
	result.Outcome, result.ErrorCode = "unknown", "upgrade.exit_unknown"
	feedback := tasks.NewFeedback(s.store)
	var cause, feedbackErr error
	var output *aptOutput
	{
		auth := authorization.(systemUpgradeAuthorization)
		result = SystemUpgradeResult{NodeID: auth.nodeID, Mode: auth.mode, Outcome: "running"}
		cause = feedback.SetPhase(ctx, t.ID, "upgrade_prepare", 0)
		if cause == nil {
			_, cause = feedback.AppendLog(ctx, t.ID, contracttask.StreamSystem, contracttask.SourceSystemUpgrade, "Reading complete dpkg-query package state before the selected system upgrade.")
		}
		if cause != nil {
			result.Outcome, result.ErrorCode = "failed", "upgrade.feedback_failed"
		} else {
			result.Before, cause = s.observePackages(ctx, auth.nodeID)
			if cause != nil {
				result.Outcome, result.ErrorCode = "failed", "upgrade.prepare_failed"
			} else {
				// Persist the complete before observation before any package mutation.
				cause = s.persistSystemUpgrade(ctx, t.ID, result, "upgrade_prepare")
				if cause == nil {
					cause = feedback.SetPhase(ctx, t.ID, "upgrade_running", 0)
				}
				if cause != nil {
					result.Outcome, result.ErrorCode = "failed", "upgrade.feedback_failed"
				} else {
					output = newAptOutput(func(stream contracttask.LogStream, message string) error {
						_, err := feedback.AppendLog(ctx, t.ID, stream, contracttask.SourceSystemUpgrade, message)
						return err
					})
					command, err := s.runner.RunStream(ctx, auth.nodeID, systemUpgradePrefix+auth.mode, func(stream sshtransport.Stream, data []byte) error {
						// A feedback write failure must not kill or replay apt. Retain
						// its cause while the original SSH session finishes normally.
						if e := output.Write(stream, data); e != nil {
							feedbackErr = e
						}
						return nil
					})
					cause = err
					result.Outcome, result.ErrorCode = "unknown", "upgrade.exit_unknown"
					var exit *ssh.ExitError
					if err == nil {
						result.ExitCode = &command.ExitCode
					} else if errors.As(err, &exit) && exit.ExitStatus() >= 0 && exit.Signal() == "" {
						code := exit.ExitStatus()
						result.ExitCode = &code
					}
					if result.ExitCode != nil && ctx.Err() == nil {
						feedbackErr = errors.Join(feedbackErr, feedback.SetPhase(ctx, t.ID, "upgrade_observe", 0))
						var observationErr error
						result.After, observationErr = s.observePackages(ctx, auth.nodeID)
						result.Changes = systemPackageChanges(result.Before, result.After)
						cause = errors.Join(cause, observationErr)
						if *result.ExitCode != 0 {
							result.Outcome, result.ErrorCode = "failed", "upgrade.nonzero_exit"
							cause = errors.Join(cause, errors.New("system upgrade exited nonzero"))
						} else if err == nil && observationErr == nil {
							result.Outcome, result.ErrorCode = "completed", ""
						} else {
							result.ErrorCode = "upgrade.observation_unconfirmed"
							cause = errors.Join(cause, errors.New("system upgrade package result is unconfirmed"))
						}
						probe, probeErr := s.runner.RunStream(ctx, auth.nodeID, systemRebootProbe, func(sshtransport.Stream, []byte) error { return nil })
						if probeErr == nil && probe.ExitCode == 0 {
							result.RebootObservation = systemKernelObservation(probe.Stdout)
						}
						if result.RebootObservation != nil && result.RebootObservation.KernelStatus >= 2 {
							required := true
							result.RebootRequired = &required
						}
					}
				}
			}
		}
	}
	if ctx.Err() != nil {
		result.Outcome, result.ErrorCode = "unknown", "upgrade.process_interrupted"
		cause = errors.Join(cause, context.Cause(ctx))
	}
	finalCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if output != nil {
		output.emit = func(stream contracttask.LogStream, message string) error {
			_, err := feedback.AppendLog(finalCtx, t.ID, stream, contracttask.SourceSystemUpgrade, message)
			return err
		}
		feedbackErr = errors.Join(feedbackErr, output.Finish())
	}
	message := "Upgrade exit or package observation is unknown; packages may be partially changed. No automatic retry."
	if result.Outcome == "completed" {
		message = "Upgrade exited 0 and both dpkg-query observations are complete. Recorded changes do not prove all packages are current, reboot completion or Core readiness."
	} else if result.Outcome == "failed" {
		if result.ExitCode == nil {
			message = "Upgrade preparation failed; apt was not executed."
		} else {
			message = "Upgrade exited nonzero; preserved dpkg-query observations may show partial package changes. No automatic retry."
		}
	}
	_, logErr := feedback.AppendLog(finalCtx, t.ID, contracttask.StreamSystem, contracttask.SourceSystemUpgrade, message)
	feedbackErr = errors.Join(feedbackErr, logErr)
	message = "Kernel reboot requirement is unknown; no automatic reboot."
	if result.RebootRequired != nil {
		message = "needrestart.kernel observed a pending kernel. This hint may predate this upgrade; review default/next/prev boot arrangement before a separately confirmed reboot."
	} else if result.RebootObservation != nil && result.RebootObservation.KernelStatus == 1 {
		message = "needrestart.kernel did not report a kernel update; overall reboot requirement remains unknown."
	}
	_, logErr = feedback.AppendLog(finalCtx, t.ID, contracttask.StreamSystem, contracttask.SourceSystemUpgrade, message)
	feedbackErr = errors.Join(feedbackErr, logErr)
	if feedbackErr != nil {
		result.ErrorCode = "upgrade.feedback_failed"
	}
	phase := result.Outcome
	return errors.Join(cause, feedbackErr, s.persistSystemUpgrade(finalCtx, t.ID, result, phase))
}

func (s *SystemUpgradeService) persistSystemUpgrade(ctx context.Context, id string, result SystemUpgradeResult, phase string) error {
	raw, err := json.Marshal(result)
	if err != nil {
		return err
	}
	progress := 0
	if result.Outcome == "completed" {
		progress = 100
	}
	return s.store.UpdatePayload(ctx, id, raw, phase, progress)
}

func (s *SystemUpgradeService) RecoverInterrupted(ctx context.Context) error {
	previous, err := s.store.List(ctx, contracttask.TaskFilter{Kind: SystemUpgradeTaskKind})
	if err != nil {
		return err
	}
	for _, t := range previous {
		if t.Status != contracttask.StatusQueued && t.Status != contracttask.StatusRunning {
			continue
		}
		var result SystemUpgradeResult
		if err := json.Unmarshal(t.Payload, &result); err != nil {
			return err
		}
		result.Outcome, result.ErrorCode = "unknown", "upgrade.process_interrupted"
		if err := s.persistSystemUpgrade(ctx, t.ID, result, "unknown"); err != nil {
			return err
		}
		if _, err := s.store.UpdateStatus(ctx, t.ID, contracttask.StatusFailed, "unknown", 0); err != nil {
			return err
		}
	}
	return nil
}
