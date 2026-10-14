package systemops

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/controller/tasks"
)

const ProviderCleanupTaskKind = "node.provider.cleanup"

type CleanupStage struct {
	Name     string `json:"name"`
	ExitCode *int   `json:"exit_code"`
}

type CleanupPayload struct {
	NodeID     string              `json:"node_id"`
	Selection  CleanupSelection    `json:"selection"`
	Snapshot   string              `json:"snapshot"`
	Outcome    string              `json:"outcome"`
	ExitCode   *int                `json:"exit_code"`
	Before     *CleanupObservation `json:"before"`
	AfterStop  *CleanupObservation `json:"after_stop"`
	After      *CleanupObservation `json:"after"`
	AptActions []CleanupAction     `json:"apt_actions"`
	Stages     []CleanupStage      `json:"stages"`
	ErrorCode  string              `json:"error_code"`
}

type cleanupAuthorization struct {
	nodeID  string
	request CleanupRequest
}

type ProviderCleanupService struct {
	nodes      AptNodeReader
	commands   CommandRunner
	stream     AptStreamRunner
	creator    *tasks.TaskCreator
	store      AptTaskStore
	dispatcher *tasks.Dispatcher
	admission  sync.Map
}

func NewProviderCleanupService(nodes AptNodeReader, commands CommandRunner, stream AptStreamRunner, creator *tasks.TaskCreator, store AptTaskStore, dispatcher *tasks.Dispatcher) *ProviderCleanupService {
	return &ProviderCleanupService{nodes: nodes, commands: commands, stream: stream, creator: creator, store: store, dispatcher: dispatcher}
}

func queuedCleanup(nodeID string, request CleanupRequest) CleanupPayload {
	return CleanupPayload{NodeID: nodeID, Selection: request.CleanupSelection, Snapshot: request.Snapshot, Outcome: "queued", AptActions: []CleanupAction{}, Stages: []CleanupStage{}}
}

func (s *ProviderCleanupService) RemoveProviderBloat(ctx context.Context, nodeID string, request CleanupRequest) (contracttask.Task, error) {
	if !request.Valid() {
		return contracttask.Task{}, derrors.New(derrors.CodeInvalid, "cleanup requires exact identities and a confirmation snapshot")
	}
	if s == nil || s.nodes == nil || s.commands == nil || s.stream == nil || s.creator == nil || s.store == nil || s.dispatcher == nil {
		return contracttask.Task{}, derrors.New(derrors.CodeUnavailable, "provider cleanup runtime is unavailable")
	}
	if _, err := s.nodes.Get(ctx, nodeID); err != nil {
		return contracttask.Task{}, err
	}
	// Private admission is independent of caller-owned slices and durable
	// payload. Historical rows can never authorize another remote execution.
	request.Services = append([]string{}, request.Services...)
	request.Packages = append([]CleanupPackageID{}, request.Packages...)
	raw, err := json.Marshal(queuedCleanup(nodeID, request))
	if err != nil {
		return contracttask.Task{}, err
	}
	return s.dispatcher.Enqueue(func() (contracttask.Task, error) {
		t, err := s.creator.CreateTask(ctx, ProviderCleanupTaskKind, &nodeID, raw)
		if err == nil {
			s.admission.Store(t.ID, cleanupAuthorization{nodeID, request})
		}
		return t, err
	})
}

func (s *ProviderCleanupService) HandleTask(ctx context.Context, t contracttask.Task) error {
	input, admitted := s.admission.LoadAndDelete(t.ID)
	if !admitted {
		return errors.New("provider cleanup was not accepted by this process")
	}
	auth := input.(cleanupAuthorization)
	result := queuedCleanup(auth.nodeID, auth.request)
	cause := s.executeCleanup(ctx, t.ID, &result)
	if ctx.Err() != nil {
		result.Outcome, result.ErrorCode = "unknown", "cleanup.process_interrupted"
		cause = errors.Join(cause, context.Cause(ctx))
	}
	finalCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	_, logErr := tasks.NewFeedback(s.store).AppendLog(finalCtx, t.ID, contracttask.StreamSystem, contracttask.SourceProviderCleanup,
		"Cleanup is "+result.Outcome+". Stop does not disable startup; remove keeps configuration and standard package hooks can have effects. No automatic retry or rollback. Core, configuration and limits readiness remain independent.")
	if logErr != nil {
		result.ErrorCode = "cleanup.feedback_failed"
	}
	return errors.Join(cause, logErr, s.persistCleanup(finalCtx, t.ID, result, result.Outcome))
}

func (s *ProviderCleanupService) executeCleanup(ctx context.Context, id string, result *CleanupPayload) error {
	result.Outcome, result.ErrorCode = "failed", "cleanup.prepare_failed"
	if err := ctx.Err(); err != nil {
		return err
	}
	feedback := tasks.NewFeedback(s.store)
	phase := func(name string) error {
		err := feedback.SetPhase(ctx, id, name, 0)
		_, logErr := feedback.AppendLog(ctx, id, contracttask.StreamSystem, contracttask.SourceProviderCleanup, "Starting cleanup stage: "+name+".")
		return errors.Join(err, logErr)
	}
	if err := phase("prepare"); err != nil {
		result.ErrorCode = "cleanup.feedback_failed"
		return err
	}
	plan, exit, err := s.prepareCleanup(ctx, result.NodeID, result.Selection)
	result.Stages = append(result.Stages, CleanupStage{"prepare", exit})
	result.Before, result.AptActions = plan.Before, plan.AptActions
	if err != nil {
		return err
	}
	if plan.Status != "ready" || plan.Snapshot == nil || *plan.Snapshot != result.Snapshot {
		result.ErrorCode = "cleanup.selection_expired"
		return errors.New("cleanup selection has expired or is blocked")
	}
	// This write must succeed before either stop or apt is entered.
	if err := s.persistCleanup(ctx, id, *result, "prepare"); err != nil {
		result.ErrorCode = "cleanup.feedback_failed"
		return err
	}
	var cause, feedbackErr error
	if len(result.Selection.Services) > 0 {
		if err := phase("stop_services"); err != nil {
			result.ErrorCode = "cleanup.feedback_failed"
			return err
		}
		command := "LC_ALL=C systemctl --no-ask-password --job-mode=fail stop --"
		for _, service := range result.Selection.Services {
			command += " " + cleanupQuote(service)
		}
		result.Outcome, result.ErrorCode = "unknown", "cleanup.stop_unconfirmed"
		result.Stages = append(result.Stages, CleanupStage{"stop_services", nil})
		if err := s.persistCleanup(ctx, id, *result, "stop_services"); err != nil {
			result.Stages = result.Stages[:len(result.Stages)-1]
			result.Outcome, result.ErrorCode = "failed", "cleanup.feedback_failed"
			return err
		}
		exit, runErr, logErr := s.runCleanupMutation(ctx, id, result.NodeID, command, false)
		result.Stages[len(result.Stages)-1].ExitCode = exit
		result.ExitCode = exit
		cause = runErr
		feedbackErr = logErr
		result.Outcome, result.ErrorCode = "unknown", "cleanup.stop_unconfirmed"
		if ctx.Err() != nil {
			return errors.Join(cause, feedbackErr)
		}
		feedbackErr = errors.Join(feedbackErr, phase("observe_services"))
		var observationErr error
		result.AfterStop, exit, observationErr = s.observeCleanup(ctx, result.NodeID, result.Selection, result.Before)
		result.Stages = append(result.Stages, CleanupStage{"observe_services", exit})
		result.After = result.AfterStop
		cause = errors.Join(cause, observationErr)
		if result.ExitCode == nil || observationErr != nil || result.AfterStop == nil || !result.AfterStop.Complete {
			return errors.Join(cause, feedbackErr, errors.New("service stop result is unknown"))
		}
		if *result.ExitCode != 0 || !cleanupStopped(result.Before, result.AfterStop) {
			result.Outcome, result.ErrorCode = "failed", "cleanup.stop_failed"
			if cleanupChanged(result.Before, result.AfterStop) {
				result.Outcome = "partial"
			}
			return errors.Join(cause, feedbackErr, errors.New("selected services were not completely stopped"))
		}
		if err := s.persistCleanup(ctx, id, *result, "observe_services"); err != nil {
			feedbackErr = errors.Join(feedbackErr, err)
		}
		if feedbackErr != nil {
			result.Outcome, result.ErrorCode = "partial", "cleanup.feedback_failed"
			return errors.Join(cause, feedbackErr)
		}
	}
	if len(result.Selection.Packages) > 0 {
		if err := phase("remove_packages"); err != nil {
			result.Outcome, result.ErrorCode = "failed", "cleanup.feedback_failed"
			if cleanupChanged(result.Before, result.AfterStop) {
				result.Outcome = "partial"
			}
			return errors.Join(cause, err)
		}
		result.Outcome, result.ErrorCode = "unknown", "cleanup.remove_unconfirmed"
		previousExit := result.ExitCode
		result.ExitCode = nil
		result.Stages = append(result.Stages, CleanupStage{"remove_packages", nil})
		if err := s.persistCleanup(ctx, id, *result, "remove_packages"); err != nil {
			result.Stages = result.Stages[:len(result.Stages)-1]
			result.ExitCode = previousExit
			result.Outcome, result.ErrorCode = "failed", "cleanup.feedback_failed"
			if cleanupChanged(result.Before, result.AfterStop) {
				result.Outcome = "partial"
			}
			return err
		}
		exit, runErr, logErr := s.runCleanupMutation(ctx, id, result.NodeID, cleanupRemoveCommand(result.AptActions, result.Selection), true)
		result.ExitCode = exit
		result.Stages[len(result.Stages)-1].ExitCode = exit
		cause, feedbackErr = errors.Join(cause, runErr), errors.Join(feedbackErr, logErr)
		result.Outcome, result.ErrorCode = "unknown", "cleanup.remove_unconfirmed"
		if ctx.Err() != nil {
			return errors.Join(cause, feedbackErr)
		}
	}
	feedbackErr = errors.Join(feedbackErr, phase("observe_after"))
	var observationErr error
	result.After, exit, observationErr = s.observeCleanup(ctx, result.NodeID, result.Selection, result.Before)
	result.Stages = append(result.Stages, CleanupStage{"observe_after", exit})
	cause = errors.Join(cause, observationErr)
	if result.ExitCode == nil || observationErr != nil || result.After == nil || !result.After.Complete {
		return errors.Join(cause, feedbackErr, errors.New("cleanup after observation is unknown"))
	}
	result.Outcome, result.ErrorCode = "failed", "cleanup.incomplete"
	if cleanupChanged(result.Before, result.After) || cleanupChanged(result.Before, result.AfterStop) {
		result.Outcome = "partial"
	}
	if *result.ExitCode == 0 && cause == nil && cleanupCompleted(result) {
		result.Outcome, result.ErrorCode = "completed", ""
	} else {
		cause = errors.Join(cause, errors.New("cleanup did not complete all confirmed actions"))
	}
	if feedbackErr != nil {
		result.ErrorCode = "cleanup.feedback_failed"
	}
	return errors.Join(cause, feedbackErr)
}

func (s *ProviderCleanupService) observeCleanup(ctx context.Context, nodeID string, selection CleanupSelection, before *CleanupObservation) (*CleanupObservation, *int, error) {
	r, err := s.commands.Run(ctx, nodeID, cleanupPackagesCommand, nil)
	exit := actualGRUBExit(r, err)
	if err != nil || exit == nil || *exit != 0 {
		return nil, exit, errors.Join(err, errors.New("after dpkg observation failed"))
	}
	all, err := parseCleanupPackages(r.Stdout)
	if err != nil {
		return nil, exit, err
	}
	observation := &CleanupObservation{ObservedAt: time.Now().UTC(), Source: "systemctl/dpkg-query", Complete: true, Services: []CleanupService{}, Packages: selectedCleanupPackages(selection, all)}
	for i, id := range selection.Services {
		old := &before.Services[i]
		u, code, e := s.readCleanupUnit(ctx, nodeID, id, all, selection, old)
		exit = code
		if e != nil {
			observation.Complete = false
			return observation, exit, e
		}
		u.service.StopTargets = append([]string{}, old.StopTargets...)
		// A removed, package-owned unit can legitimately lose its service
		// interface. File/package facts, rather than invented field values,
		// explain that state. Otherwise all stopping fields remain required.
		removed := old.ProvidedBy != nil && cleanupPackageRemoved(observation, old.ProvidedBy) && u.service.UnitFileExists != nil && !*u.service.UnitFileExists
		if !removed && !cleanupServiceFieldsComplete(u.service) {
			observation.Complete = false
		}
		observation.Services = append(observation.Services, u.service)
	}
	return observation, exit, nil
}

func cleanupPackageRemoved(observation *CleanupObservation, p *CleanupPackage) bool {
	for _, actual := range observation.Packages {
		if actual.Name == p.Name && actual.Architecture == p.Architecture {
			return actual.Status == "config-files" || actual.Status == "not-installed"
		}
	}
	return false
}

func cleanupStopped(before, after *CleanupObservation) bool {
	if before == nil || after == nil || !after.Complete || len(before.Services) != len(after.Services) {
		return false
	}
	for i, s := range after.Services {
		b := before.Services[i]
		if s.ID != b.ID || s.ActiveState == nil || *s.ActiveState != "inactive" || s.MainPID == nil || *s.MainPID != 0 || s.Result == nil || *s.Result != "success" || s.UnitFileState == nil || b.UnitFileState == nil || *s.UnitFileState != *b.UnitFileState {
			return false
		}
	}
	return true
}

func cleanupCompleted(result *CleanupPayload) bool {
	if len(result.Selection.Services) > 0 {
		if len(result.Selection.Packages) == 0 {
			return cleanupStopped(result.Before, result.After)
		}
		if !cleanupStopped(result.Before, result.AfterStop) {
			return false
		}
	}
	for _, p := range result.After.Packages {
		if p.Status != "config-files" && p.Status != "not-installed" {
			return false
		}
	}
	for i, s := range result.After.Services {
		b := result.Before.Services[i]
		if b.ProvidedBy != nil && cleanupPackageRemoved(result.After, b.ProvidedBy) && s.UnitFileExists != nil && !*s.UnitFileExists {
			// Do not ignore a reported live process merely because a unit file
			// disappeared. Loaded cache or missing Result is otherwise real.
			if s.ActiveState != nil && *s.ActiveState != "inactive" || s.MainPID != nil && *s.MainPID != 0 {
				return false
			}
			continue
		}
		oneBefore := &CleanupObservation{Complete: true, Services: []CleanupService{b}}
		oneAfter := &CleanupObservation{Complete: true, Services: []CleanupService{s}}
		if !cleanupStopped(oneBefore, oneAfter) {
			return false
		}
	}
	return true
}

func cleanupChanged(before, after *CleanupObservation) bool {
	if before == nil || after == nil {
		return false
	}
	b, a := *before, *after
	b.ObservedAt = time.Time{}
	a.ObservedAt = time.Time{}
	left, _ := json.Marshal(b)
	right, _ := json.Marshal(a)
	return string(left) != string(right)
}

func (s *ProviderCleanupService) runCleanupMutation(ctx context.Context, id, nodeID, command string, apt bool) (*int, error, error) {
	feedback := tasks.NewFeedback(s.store)
	emit := func(stream contracttask.LogStream, message string) error {
		_, err := feedback.AppendLog(ctx, id, stream, contracttask.SourceProviderCleanup, message)
		return err
	}
	var write func(sshtransport.Stream, []byte) error
	var finish func() error
	var setFinal func(context.Context)
	if apt {
		output := newAptOutput(emit)
		write = output.Write
		finish = output.Finish
		setFinal = func(final context.Context) {
			output.emit = func(stream contracttask.LogStream, message string) error {
				_, err := feedback.AppendLog(final, id, stream, contracttask.SourceProviderCleanup, message)
				return err
			}
		}
	} else {
		output := newCustomCommandOutput(emit)
		write = output.Write
		finish = output.Finish
		setFinal = func(final context.Context) {
			output.emit = func(stream contracttask.LogStream, message string) error {
				_, err := feedback.AppendLog(final, id, stream, contracttask.SourceProviderCleanup, message)
				return err
			}
		}
	}
	r, err := s.stream.RunStream(ctx, nodeID, command, func(stream sshtransport.Stream, data []byte) error { _ = write(stream, data); return nil })
	exit := actualGRUBExit(r, err)
	if apt && strings.Contains(string(r.Stderr), cleanupApprovalMissing) {
		err = errors.Join(err, errors.New("APT did not provide the required V3 approval"))
	}
	final, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	setFinal(final)
	return exit, err, finish()
}

func (s *ProviderCleanupService) persistCleanup(ctx context.Context, id string, result CleanupPayload, phase string) error {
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

func (s *ProviderCleanupService) RecoverInterrupted(ctx context.Context) error {
	previous, err := s.store.List(ctx, contracttask.TaskFilter{Kind: ProviderCleanupTaskKind})
	if err != nil {
		return err
	}
	for _, t := range previous {
		if t.Status != contracttask.StatusQueued && t.Status != contracttask.StatusRunning {
			continue
		}
		// Preserve every existing payload fact and all append-only logs. Only
		// the interrupted outcome changes; no admission is reconstructed.
		var payload map[string]json.RawMessage
		if err := json.Unmarshal(t.Payload, &payload); err != nil {
			return err
		}
		if payload == nil {
			payload = make(map[string]json.RawMessage)
		}
		payload["outcome"] = json.RawMessage(`"unknown"`)
		payload["error_code"] = json.RawMessage(`"cleanup.process_interrupted"`)
		raw, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		if err := s.store.UpdatePayload(ctx, t.ID, raw, "unknown", 0); err != nil {
			return err
		}
		if _, err := s.store.UpdateStatus(ctx, t.ID, contracttask.StatusFailed, "unknown", 0); err != nil {
			return err
		}
	}
	return nil
}

// The official Pre-Install-Pkgs V3 protocol contains configuration followed
// by package actions. The hook consumes configuration without printing it,
// checks every action, and refuses before dpkg if the actual solver differs.
// APT owns its locks and original hooks. This file/receipt live only inside
// the one private directory and are removed on the normal command exit.
const cleanupHook = `#!/bin/sh
set -eu
test "${APT_HOOK_INFO_FD-}" = 0 || exit 74
awk -v approved="$1" -v receipt="$2" '
BEGIN {
  while ((getline line < approved) > 0) {
    split(line, f, " "); key=f[1] ":" f[2]; expected[key]=f[3]; count++
  }
  close(approved)
}
NR==1 { if ($0 != "VERSION 3") { bad=1; exit }; header=1; next }
!actions { if ($0 == "") actions=1; next }
{
  key=$1 ":" $3
  if (NF != 9 || $9 != "**REMOVE**" || $5 != ">" || $6 != "-" || $7 != "-" || ! (key in expected) || expected[key] != $2 || seen[key]++) { bad=1 }
  actual++
}
END {
  if (bad || !header || !actions || actual != count) exit 74
  for (key in expected) if (seen[key] != 1) exit 74
  print "approved" > receipt
}'
`

const cleanupApprovalMissing = "APT V3 approval was not obtained."

func cleanupRemoveCommand(actions []CleanupAction, selection CleanupSelection) string {
	var approved strings.Builder
	for _, a := range actions {
		approved.WriteString(a.Name + " " + a.Architecture + " " + a.Version + "\n")
	}
	script := `set -eu
umask 077
d=$(mktemp -d /tmp/xui-provider-cleanup.XXXXXXXXXX)
trap 'rm -rf -- "$d"' EXIT
printf '%s' ` + cleanupQuote(approved.String()) + ` > "$d/approved"
printf '%s' ` + cleanupQuote(cleanupHook) + ` > "$d/check"
chmod 0700 "$d/check"
set +e
LC_ALL=C DEBIAN_FRONTEND=noninteractive NEEDRESTART_MODE=l apt-get -q=1 -y` + cleanupAptOptions + ` -o "DPkg::Pre-Install-Pkgs::=$d/check $d/approved $d/receipt" -o "DPkg::Tools::Options::$d/check::Version=3" -o "DPkg::Tools::Options::$d/check::InfoFD=0" remove --` + cleanupPackageArgs(selection) + `
rc=$?
if [ "$rc" -eq 0 ] && [ ! -f "$d/receipt" ]; then printf '%s\n' ` + cleanupQuote(cleanupApprovalMissing) + ` >&2; fi
exit "$rc"
`
	return "LC_ALL=C sh -c " + cleanupQuote(script)
}
