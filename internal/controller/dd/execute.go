package dd

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/backup"
	"github.com/wcyws/xui/internal/controller/bootstrap"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/controller/telemetry"
	"github.com/wcyws/xui/internal/node/events"
	"github.com/wcyws/xui/internal/node/xray"
	"golang.org/x/crypto/ssh"
)

const finalSystemWait = 30 * time.Minute
const finalSystemPoll = 10 * time.Second

const targetReadScript = `set -eu
test "$(id -u)" = 0
test "$(cat /proc/1/comm)" = systemd
test -d /run/systemd/system
. /etc/os-release
test "$ID" = debian
case "$VERSION_ID" in 12|13) ;; *) exit 1 ;; esac
case "$(uname -m)" in x86_64) arch=amd64 ;; aarch64|arm64) arch=arm64 ;; *) exit 1 ;; esac
test "$(dpkg --print-architecture)" = "$arch"
root=$(findmnt -n -o SOURCE /)
root=$(readlink -f "$root")
test -b "$root"
disk=$(lsblk -snrpo NAME,TYPE "$root" | awk '$2 == "disk" {print $1}')
test -n "$disk"
test "$disk" = "$requested_disk"
test "$(lsblk -dnro TYPE "$disk")" = disk
disk_id=$(blkid -s PTUUID -o value "$disk")
test -n "$disk_id"
boot=$(cat /proc/sys/kernel/random/boot_id)
test -n "$boot"
firmware=BIOS
if test -d /sys/firmware/efi; then firmware=UEFI; fi
printf 'XUI_DD_TARGET\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n' "$VERSION_ID" "$arch" "$disk" "$disk_id" "$root" "$boot" "$firmware"
`

// readTarget only observes the saved target. findmnt/lsblk/blkid prove that the
// explicitly selected whole disk backs the real persistent root; partitioning
// remains entirely in the adopted upstream Debian installer.
func (s *Service) readTarget(ctx context.Context, node nodes.Node, disk string) (Target, error) {
	script := "requested_disk=" + shellQuote(disk) + "\n" + targetReadScript
	output, err := s.transport.Run(ctx, node.ID, "/bin/sh -s", []byte(script))
	fields := strings.Split(strings.TrimSuffix(string(output.Stdout), "\n"), "\t")
	if err != nil {
		return Target{}, derrors.New(derrors.CodeConflict, "DD target root, native Debian system or selected whole disk is not confirmed").WithWrap(err)
	}
	if output.ExitCode != 0 || len(fields) != 8 || fields[0] != "XUI_DD_TARGET" || fields[3] != disk {
		return Target{}, derrors.New(derrors.CodeConflict, "DD target root, native Debian system or selected whole disk is not confirmed")
	}
	if (fields[1] != "12" && fields[1] != "13") || (fields[2] != "amd64" && fields[2] != "arm64") || fields[4] == "" || fields[5] == "" || fields[6] == "" || (fields[7] != "BIOS" && fields[7] != "UEFI") {
		return Target{}, derrors.New(derrors.CodeConflict, "DD target facts are incomplete")
	}
	return Target{NodeID: node.ID, Endpoint: nodes.NodeEndpoint(node), CredentialID: node.CredentialID, OSVersion: fields[1], Architecture: fields[2], Disk: fields[3], DiskID: fields[4], RootDevice: fields[5], BootID: fields[6], Firmware: fields[7]}, nil
}

func attempt(step *Step) {
	now := time.Now().UTC()
	step.Attempted, step.Outcome, step.StartedAt = true, "started", &now
}
func complete(step *Step) {
	now := time.Now().UTC()
	step.Completed, step.Outcome, step.CompletedAt = true, "complete", &now
}

// bootstrapOutput keeps the actual Run bytes beside this DD's private plan.
// It records no stdin or authentication and never replaces the Run result.
type bootstrapOutput struct {
	bootstrap.CommandRunner
	directory, rootID, taskID, planID string
	saveErr                           error
	multiple                          bool
	sequence                          int
}

func (r *bootstrapOutput) Run(ctx context.Context, nodeID, command string, stdin []byte) (sshtransport.CommandResult, error) {
	directory := r.directory
	if r.multiple {
		r.sequence++
		directory = filepath.Join(directory, fmt.Sprintf("run-%d", r.sequence))
		if err := os.Mkdir(directory, 0700); err != nil {
			r.saveErr = errors.Join(r.saveErr, err)
			return sshtransport.CommandResult{}, err
		}
	}
	started := time.Now().UTC()
	result, runErr := r.CommandRunner.Run(ctx, nodeID, command, stdin)
	finished := time.Now().UTC()
	var exit *int
	var sshExit *ssh.ExitError
	if runErr == nil || errors.As(runErr, &sshExit) {
		code := result.ExitCode
		exit = &code
	}
	metadata := map[string]any{
		"root_task_id": r.rootID, "task_id": r.taskID, "node_id": nodeID, "plan_id": r.planID,
		"started_at": started, "finished_at": finished, "exit_code": exit, "reported_exit_code": result.ExitCode,
		"stdout_bytes": len(result.Stdout), "stdout_sha256": fmt.Sprintf("%x", sha256.Sum256(result.Stdout)),
		"stderr_bytes": len(result.Stderr), "stderr_sha256": fmt.Sprintf("%x", sha256.Sum256(result.Stderr)),
	}
	if runErr != nil {
		metadata["transport_error"] = runErr.Error()
		metadata["transport_error_type"] = fmt.Sprintf("%T", runErr)
	}
	raw, marshalErr := json.Marshal(metadata)
	r.saveErr = errors.Join(r.saveErr,
		os.WriteFile(filepath.Join(directory, "stdout"), result.Stdout, 0600),
		os.WriteFile(filepath.Join(directory, "stderr"), result.Stderr, 0600),
		marshalErr,
		os.WriteFile(filepath.Join(directory, "result.json"), raw, 0600),
	)
	if r.multiple && r.saveErr != nil {
		return result, errors.Join(runErr, r.saveErr)
	}
	return result, runErr
}

func (s *Service) phase(ctx context.Context, r *record, phase string, progress int) error {
	r.Result.Phase, r.Result.Outcome = phase, "running"
	return s.save(ctx, r, progress)
}

func (s *Service) fail(ctx context.Context, r *record, code, outcome string, progress int, cause error) error {
	r.Result.ErrorCode, r.Result.Outcome = code, outcome
	r.Result.Continuation = "explicit_confirmation_required"
	if canForce(r) {
		r.Result.Continuation = "confirm_without_backup"
	}
	return errors.Join(derrors.New(derrors.CodeUnavailable, "DD stopped; inspect the original Task and explicitly continue only after checking its recorded facts").WithWrap(cause), s.save(ctx, r, progress))
}

func (s *Service) admittedNode(ctx context.Context, r *record) (nodes.Node, error) {
	node, trust, err := s.currentNode(ctx, r.Result.NodeID, &r.Result.Target)
	if err != nil {
		return node, err
	}
	if trust != r.Trust {
		return node, derrors.New(derrors.CodeConflict, "DD SSH trust changed; confirm and test in Nodes, then explicitly continue")
	}
	return node, nil
}

func (s *Service) capture(ctx context.Context, r *record, resume bool) error {
	a := &r.Result.Attempts
	if !a.Capture.Attempted {
		attempt(&a.Capture)
		if err := s.phase(ctx, r, "capture", 0); err != nil {
			return err
		}
		artifact, err := s.recovery.BackupNode(ctx, r.Result.NodeID)
		if err != nil {
			a.Capture.Outcome = "unknown"
			var exit *ssh.ExitError
			if errors.As(err, &exit) {
				a.Capture.Outcome = "failed"
			}
			return s.fail(ctx, r, "dd.capture_failed", a.Capture.Outcome, 0, err)
		}
		path, err := s.recordPath(r.RootTaskID)
		if err != nil {
			return err
		}
		r.EarlyPath = filepath.Join(filepath.Dir(path), "early.tar.gz")
		if err := events.CopyPrivate(ctx, artifact.Path, r.EarlyPath, 0600); err != nil {
			a.Capture.Outcome = "failed"
			return s.fail(ctx, r, "dd.capture_not_preserved", "failed", 0, err)
		}
		// The complete original bytes now have a private durable owner.
		if err := os.RemoveAll(filepath.Dir(artifact.Path)); err != nil {
			return err
		}
		plan, err := BuildManagementPlan(ctx, r.Result.NodeID, r.Result.Options.Bootstrap, r.EarlyPath, s.directory, s.recordedResolver(r))
		if err != nil {
			a.Capture.Outcome = "failed"
			return s.fail(ctx, r, "dd.capture_incompatible", "failed", 0, err)
		}
		r.Management, r.Result.EarlyPackage = &plan, packageSummary(plan)
		complete(&a.Capture)
		if err := s.save(ctx, r, 10); err != nil {
			return err
		}
	}
	if !a.Capture.Completed {
		return s.fail(ctx, r, "dd.capture_original_unknown", "unknown", 0, errors.New("original capture cannot be replayed"))
	}
	if r.FinalPath != "" {
		return nil
	}
	var final FinalCapture
	var err error
	original, readErr := ReadFinalCapture(s.directory, r.RootTaskID)
	if readErr == nil {
		if !resume || !original.Attempted {
			return s.fail(ctx, r, "dd.freeze_original_unknown", "unknown", 10, errors.New("only the original attempted freeze may be retrieved"))
		}
		final, err = RetrieveFinalPackage(ctx, s.directory, r.RootTaskID, s.recordedResolver(r), s.recovery)
	} else if !errors.Is(readErr, os.ErrNotExist) {
		return s.fail(ctx, r, "dd.freeze_original_unavailable", "unknown", 10, readErr)
	} else if a.Freeze.Attempted {
		return s.fail(ctx, r, "dd.freeze_original_unavailable", "unknown", 10, readErr)
	} else {
		// The provider persists its exact attempt before issuing dd-freeze.
		// DD must not hold its pollMu or dispatch a subordinate Task.
		final, err = CaptureFinalPackage(ctx, r.Result.NodeID, r.RootTaskID, r.EarlyPath, s.directory, r.Result.Options.Bootstrap, s.recordedResolver(r), s.recovery)
	}
	a.Freeze.Attempted = final.Attempted
	r.Result.Freeze = freezeSummary(final.Receipt)
	if err != nil {
		a.Freeze.Outcome = "unknown"
		return s.fail(ctx, r, "dd.freeze_not_confirmed", "unknown", 10, err)
	}
	if final.Management == nil || final.NodeID != r.Result.NodeID || final.OperationID != r.RootTaskID {
		return s.fail(ctx, r, "dd.freeze_association", "unknown", 10, errors.New("final package association differs"))
	}
	r.Management, r.FinalPath = final.Management, final.PackagePath
	r.Result.FinalPackage = packageSummary(*final.Management)
	complete(&a.Freeze)
	return s.save(ctx, r, 20)
}

func (s *Service) execute(ctx context.Context, a admission) error {
	r := a.plan
	node, err := s.admittedNode(ctx, r)
	if err != nil {
		return s.fail(ctx, r, "dd.trust_confirmation_required", "failed", 0, err)
	}
	if !r.Result.WithoutBackup {
		if err := s.capture(ctx, r, a.resume); err != nil {
			return err
		}
	}
	steps := &r.Result.Attempts
	if !steps.Prepare.Attempted {
		node, err = s.admittedNode(ctx, r)
		if err != nil {
			return s.fail(ctx, r, "dd.trust_confirmation_required", "failed", 20, err)
		}
		if err := s.transport.CloseConnection(node.ID); err != nil {
			return err
		}
		current, err := s.readTarget(ctx, node, r.Result.Target.Disk)
		if err != nil || current != r.Result.Target {
			return s.fail(ctx, r, "dd.target_changed", "failed", 20, err)
		}
		if r.Management != nil {
			fresh, err := BuildManagementPlan(ctx, node.ID, r.Result.Options.Bootstrap, r.FinalPath, s.directory, s.recordedResolver(r))
			if err != nil || fresh.PackageSHA256 != r.Management.PackageSHA256 {
				return s.fail(ctx, r, "dd.final_package_changed", "failed", 20, err)
			}
			if err := s.recovery.ValidatePackageMembers(ctx, node.ID, fresh.Manifest); err != nil {
				return s.fail(ctx, r, "dd.members_changed", "failed", 20, err)
			}
		}
		auth, err := s.auth.ResolveAuth(ctx, credentials.CredentialRef{ID: node.CredentialID})
		if err != nil {
			return s.fail(ctx, r, "dd.credential_unavailable", "failed", 20, err)
		}
		script, buildErr := prepareScript(r, node, auth)
		clear(auth.Password)
		clear(auth.PrivateKey)
		if buildErr != nil {
			return s.fail(ctx, r, "dd.credential_incompatible", "failed", 20, buildErr)
		}
		attempt(&steps.Prepare)
		if err := s.phase(ctx, r, "prepare", 20); err != nil {
			clear(script)
			return err
		}
		output, runErr := s.transport.Run(ctx, node.ID, "/bin/sh -s", script)
		clear(script)
		prepared, parseErr := parsePrepared(output.Stdout, r)
		if parseErr != nil {
			steps.Prepare.Outcome = "unknown"
			return s.fail(ctx, r, "dd.prepare_unknown", "unknown", 20, errors.Join(runErr, parseErr))
		}
		r.Result.Preparation = prepared
		complete(&steps.Prepare)
		artifacts, archiveErr := parseInstallerArtifacts(output.Stdout, r)
		r.Artifacts = artifacts
		if err := s.save(ctx, r, 30); err != nil {
			return err
		}
		if runErr != nil || output.ExitCode != 0 || archiveErr != nil {
			if runErr == nil && output.ExitCode != 0 {
				runErr = errors.New("installer artifact archive command did not complete")
			}
			return s.fail(ctx, r, "dd.prepare_artifacts_not_preserved", "partial", 30, errors.Join(runErr, archiveErr))
		}
	}
	if steps.Prepare.Completed && !steps.Reboot.Attempted && r.Result.FinalSystem == nil {
		node, err = s.admittedNode(ctx, r)
		if err != nil {
			return s.fail(ctx, r, "dd.trust_confirmation_required", "failed", 30, err)
		}
		if err := s.retrieveInstallerArtifacts(ctx, r); err != nil {
			return s.fail(ctx, r, "dd.prepare_artifacts_not_preserved", "partial", 30, err)
		}
		node, err = s.admittedNode(ctx, r)
		if err != nil {
			return s.fail(ctx, r, "dd.trust_confirmation_required", "failed", 30, err)
		}
		attempt(&steps.Reboot)
		if err := s.phase(ctx, r, "reboot", 30); err != nil {
			return err
		}
		output, runErr := s.transport.Run(ctx, node.ID, "systemctl reboot --no-block", nil)
		steps.Reboot.Outcome = "unknown"
		if runErr == nil && output.ExitCode == 0 {
			steps.Reboot.Outcome = "accepted"
		}
		// The normal disconnect is expected. Neither command acceptance nor a
		// new boot proves that the final Debian installation completed.
		if err := s.transport.CloseConnection(node.ID); err != nil {
			return err
		}
		if err := s.save(ctx, r, 40); err != nil {
			return err
		}
	}
	if err := s.phase(ctx, r, "wait-system", 40); err != nil {
		return err
	}
	previousSystem := r.Result.FinalSystem
	system, err := s.waitFinalSystem(ctx, r)
	if err != nil {
		var trustRequired *nodes.SSHTrustRequired
		if errors.As(err, &trustRequired) {
			return s.fail(ctx, r, "dd.trust_confirmation_required", "unknown", 40, err)
		}
		return s.fail(ctx, r, "dd.final_system_not_confirmed", "unknown", 40, err)
	}
	// Agent execution history is evidence from this boot. A new boot cannot
	// establish that the earlier unknown installation's tail was never run.
	if a.confirmExisting && (previousSystem == nil || previousSystem.BootID != system.BootID) {
		return s.fail(ctx, r, "dd.management_boot_changed", "unknown", 40, errors.New("original Core confirmation boot changed"))
	}
	r.Result.FinalSystem = system
	if steps.Reboot.Attempted && !steps.Reboot.Completed {
		complete(&steps.Reboot)
	}
	if err := s.save(ctx, r, 50); err != nil {
		return err
	}
	if a.confirmExisting {
		if err := s.confirmExistingManagement(ctx, r); err != nil {
			return err
		}
	}
	bootstrapStep := &steps.Bootstrap
	if r.BootstrapContinuation != nil {
		bootstrapStep = &r.BootstrapContinuation.Attempt
	}
	if r.ManagementConfirmation != nil {
		bootstrapStep = &r.ManagementConfirmation.Attempt
	}
	if !bootstrapStep.Completed {
		if r.ManagementConfirmation != nil {
			return s.fail(ctx, r, "dd.management_confirmation_unknown", "unknown", 50, errors.New("management tail cannot be replayed"))
		}
		if bootstrapStep.Attempted || (steps.Bootstrap.Attempted && !a.bootstrapContinuation) {
			return s.fail(ctx, r, "dd.bootstrap_original_unknown", "unknown", 50, errors.New("started Bootstrap is never replayed"))
		}
		if _, err := s.admittedNode(ctx, r); err != nil {
			return s.fail(ctx, r, "dd.trust_confirmation_required", "failed", 50, err)
		}
		plan := r.Initial
		if r.Management != nil {
			plan = r.Management.Bootstrap
		}
		if a.bootstrapContinuation {
			continuation := r.BootstrapContinuation
			if continuation == nil || continuation.Attempt.ID != r.LatestTaskID || continuation.PreviousTaskID != r.Result.PreviousTaskID || !bootstrapDownloadFailed(r) {
				return s.fail(ctx, r, "dd.bootstrap_continuation_mismatch", "unknown", 50, errors.New("original Bootstrap continuation association differs"))
			}
			fresh, err := BuildManagementPlan(ctx, node.ID, r.Result.Options.Bootstrap, r.FinalPath, s.directory, s.recordedResolver(r))
			if err != nil || !reflect.DeepEqual(fresh, *r.Management) {
				return s.fail(ctx, r, "dd.bootstrap_continuation_source_changed", "failed", 50, err)
			}
			if err := s.recovery.ValidatePackageMembers(ctx, node.ID, fresh.Manifest); err != nil {
				return s.fail(ctx, r, "dd.members_changed", "failed", 50, err)
			}
			// ExecutePlan and the Node installation provider keep the original
			// root as owner, including a first marker when all paths are absent.
			plan.RetryRoot = steps.Bootstrap.ID
		}
		management := s.management
		var output *bootstrapOutput
		if a.bootstrapContinuation {
			path, pathErr := s.recordPath(r.RootTaskID)
			if pathErr != nil {
				return pathErr
			}
			directory := filepath.Join(filepath.Dir(path), "bootstrap-"+r.LatestTaskID)
			if err := os.Mkdir(directory, 0700); err != nil {
				return s.fail(ctx, r, "dd.bootstrap_output_unavailable", "failed", 50, err)
			}
			output = &bootstrapOutput{CommandRunner: s.transport, directory: directory, rootID: r.RootTaskID, taskID: r.LatestTaskID, planID: plan.ID}
			// Only this inline DD operation decorates the existing transport.
			// ExecutePlan uses no TaskCreator, queue or second Dispatcher.
			management = bootstrap.NewService(s.nodes, s.recordedResolver(r), output, nil, nil, nil)
		}
		attempt(bootstrapStep)
		if err := s.phase(ctx, r, "bootstrap", 50); err != nil {
			return err
		}
		_, err := management.ExecutePlan(ctx, steps.Bootstrap.ID, plan, func(value bootstrap.Result, _ int) error {
			if r.BootstrapContinuation != nil {
				r.BootstrapContinuation.Result = &value
			} else {
				r.Bootstrap = &value
			}
			bootstrapStep.Outcome = value.Outcome
			if value.Outcome == "managed" {
				complete(bootstrapStep)
			}
			return s.save(ctx, r, 60)
		})
		if output != nil {
			err = errors.Join(err, output.saveErr)
		}
		if err != nil {
			return s.fail(ctx, r, "dd.bootstrap_not_complete", "unknown", 60, err)
		}
	}
	if r.Result.WithoutBackup {
		r.Result.Phase, r.Result.Outcome, r.Result.ErrorCode = "verify", "reinstalled_without_restore", "dd.original_state_not_restored"
		r.Result.Continuation = "original_state_unavailable"
		return errors.Join(errors.New("Debian was reinstalled without restoring original Node state"), s.save(ctx, r, 60))
	}
	if err := s.phase(ctx, r, "restore", 60); err != nil {
		return err
	}
	if !steps.Restore.Completed {
		prepared := r.PreparationAttempted && !r.ImportAttempted && r.Restore != nil && r.Restore.Preparation != nil && r.Restore.Alignment != nil
		if (r.PreparationAttempted || r.ImportAttempted) && !prepared {
			receipt, err := s.recovery.ReadRestoreReceipt(ctx, node.ID, steps.Restore.ID, r.Management.PackageSHA256)
			if err != nil || !restoreComplete(receipt, r) {
				return s.fail(ctx, r, "dd.restore_original_unknown", "unknown", 60, err)
			}
			if r.Restore == nil {
				r.Restore = &backup.NodeRestoreResult{NodeID: node.ID, Source: backup.NodeRestorePreview{PackageSHA256: r.Management.PackageSHA256}}
			}
			r.Restore.Installed, r.Restore.Outcome = &receipt, "complete"
			complete(&steps.Restore)
		} else {
			if _, err := s.admittedNode(ctx, r); err != nil {
				return s.fail(ctx, r, "dd.trust_confirmation_required", "failed", 60, err)
			}
			attempt(&steps.Restore)
			if err := s.save(ctx, r, 60); err != nil {
				return err
			}
			input, err := os.Open(r.FinalPath)
			if err != nil {
				return s.fail(ctx, r, "dd.final_package_unavailable", "failed", 60, err)
			}
			save := func(value backup.NodeRestoreResult) error {
				r.Restore = &value
				if value.Outcome == "preparing" {
					r.PreparationAttempted = true
				}
				if value.Outcome == "installing" {
					r.ImportAttempted = true
				}
				steps.Restore.Outcome = value.Outcome
				if value.Installed != nil && restoreComplete(*value.Installed, r) {
					complete(&steps.Restore)
				}
				return s.save(ctx, r, 80)
			}
			var restoreErr error
			if prepared {
				_, restoreErr = s.recovery.ExecutePreparedRestore(ctx, node.ID, steps.Restore.ID, input, *r.Restore, save)
			} else {
				_, restoreErr = s.recovery.ExecuteRestore(ctx, node.ID, steps.Restore.ID, input, save)
			}
			err = errors.Join(restoreErr, input.Close())
			if err != nil {
				return s.fail(ctx, r, "dd.restore_not_complete", "unknown", 80, err)
			}
		}
	}
	if err := s.phase(ctx, r, "verify", 90); err != nil {
		return err
	}
	verified, err := s.verify(ctx, r)
	if err != nil {
		return s.fail(ctx, r, "dd.verification_not_complete", "partial", 90, err)
	}
	r.Result.Verification, r.Result.Phase, r.Result.Outcome, r.Result.ErrorCode = verified, "complete", "complete", ""
	r.Result.Continuation = "complete"
	return s.save(ctx, r, 100)
}

func (s *Service) confirmExistingManagement(ctx context.Context, r *record) error {
	c := r.ManagementConfirmation
	if c == nil || c.Attempt.Attempted || c.Attempt.ID != r.LatestTaskID || c.PreviousTaskID != r.Result.PreviousTaskID || r.Management == nil || r.Result.FinalSystem == nil {
		return s.fail(ctx, r, "dd.management_confirmation_unknown", "unknown", 50, errors.New("fresh management confirmation admission unavailable"))
	}
	step, original := r.Result.Attempts.Bootstrap, r.Bootstrap
	if r.BootstrapContinuation != nil {
		step, original = r.BootstrapContinuation.Attempt, r.BootstrapContinuation.Result
	}
	allowed := s.canConfirmExistingCore(r, step, original)
	if !allowed {
		return s.fail(ctx, r, "dd.management_confirmation_conflict", "failed", 50, errors.New("original Core installation evidence differs"))
	}
	fresh, err := BuildManagementPlan(ctx, r.Result.NodeID, r.Result.Options.Bootstrap, r.FinalPath, s.directory, s.recordedResolver(r))
	if err != nil || !reflect.DeepEqual(fresh, *r.Management) {
		return s.fail(ctx, r, "dd.members_changed", "failed", 50, err)
	}
	if err := s.recovery.ValidatePackageMembers(ctx, r.Result.NodeID, fresh.Manifest); err != nil {
		return s.fail(ctx, r, "dd.members_changed", "failed", 50, err)
	}
	if _, err := s.admittedNode(ctx, r); err != nil {
		return s.fail(ctx, r, "dd.trust_confirmation_required", "failed", 50, err)
	}
	path, err := s.recordPath(r.RootTaskID)
	if err != nil {
		return err
	}
	directory := filepath.Join(filepath.Dir(path), "confirmation-"+r.LatestTaskID)
	if err := os.Mkdir(directory, 0700); err != nil {
		return err
	}
	output := &bootstrapOutput{CommandRunner: s.transport, directory: directory, rootID: r.RootTaskID, taskID: r.LatestTaskID, planID: fresh.Bootstrap.ID, multiple: true}
	management := bootstrap.NewService(nil, nil, output, nil, nil, nil)
	attempt(&c.Attempt)
	if err := s.phase(ctx, r, "bootstrap", 50); err != nil {
		return err
	}
	_, err = management.ConfirmExistingCore(ctx, r.LatestTaskID, fresh.Bootstrap, bootstrap.ExistingCoreInput{RootTaskID: r.RootTaskID, PreviousTaskID: c.PreviousTaskID, OSBootID: r.Result.FinalSystem.BootID, Original: *original}, func(value bootstrap.Result, _ int) error {
		c.Result, c.Attempt.Outcome = &value, value.Outcome
		if value.Outcome == "managed" {
			complete(&c.Attempt)
		}
		return s.save(ctx, r, 60)
	})
	err = errors.Join(err, output.saveErr)
	if err != nil {
		return s.fail(ctx, r, "dd.management_confirmation_unknown", "unknown", 60, err)
	}
	return nil
}

func (s *Service) finalSystem(ctx context.Context, r *record, confirmed *FinalSystem) (*FinalSystem, error) {
	node, err := s.admittedNode(ctx, r)
	if err != nil {
		return nil, err
	}
	target, err := s.readTarget(ctx, node, r.Result.Target.Disk)
	if err != nil {
		return nil, err
	}
	if target.OSVersion != r.Result.Options.OSVersion || target.Architecture != r.Result.Target.Architecture || target.BootID == r.Result.Target.BootID {
		return nil, errors.New("observed SSH system is not the final installation")
	}
	output, err := s.transport.Run(ctx, node.ID, "cat /var/lib/xui/dd-installation.json", nil)
	var marker installationMarker
	if err != nil {
		return nil, err
	}
	if output.ExitCode != 0 || json.Unmarshal(output.Stdout, &marker) != nil || marker.InstallationID != r.InstallationID || marker.NodeID != node.ID || marker.OSVersion != target.OSVersion || marker.Architecture != target.Architecture || marker.Disk != target.Disk || marker.InstallerCommit != InstallerCommit {
		return nil, errors.New("successful installer late association is not confirmed")
	}
	if confirmed != nil && confirmed.BootID != target.BootID {
		return nil, errors.New("previously confirmed final boot changed")
	}
	return &FinalSystem{InstallationID: r.InstallationID, NodeID: node.ID, OSVersion: target.OSVersion, Architecture: target.Architecture, Disk: target.Disk, BootID: target.BootID, InstallerCommit: InstallerCommit}, nil
}

// Bounded polling belongs only to the declared wait-system stage. No script,
// reboot, Bootstrap, preparation or import is retried by this loop.
func (s *Service) waitFinalSystem(ctx context.Context, r *record) (*FinalSystem, error) {
	wait, cancel := context.WithTimeout(ctx, finalSystemWait)
	defer cancel()
	ticker := time.NewTicker(finalSystemPoll)
	defer ticker.Stop()
	for {
		// A new admitted Task confirms this installation's current boot. The
		// previous Task's observation is history, not a permanent boot lock.
		system, err := s.finalSystem(wait, r, nil)
		if err == nil {
			return system, nil
		}
		// A changed key leaves the old confirmed trust row intact. Consume
		// the original typed cause instead of waiting for that row to change.
		var trustRequired *nodes.SSHTrustRequired
		if errors.As(err, &trustRequired) {
			return nil, err
		}
		if _, trustErr := s.admittedNode(wait, r); trustErr != nil {
			return nil, trustErr
		}
		_ = s.transport.CloseConnection(r.Result.NodeID)
		select {
		case <-wait.Done():
			return nil, errors.Join(wait.Err(), err)
		case <-ticker.C:
		}
	}
}

func restoreComplete(receipt command.StateRestoreResult, r *record) bool {
	return r.Management != nil && receipt.RestoreID == r.RootTaskID && receipt.RestoreID == r.Result.Attempts.Restore.ID && receipt.NodeID == r.Result.NodeID && receipt.PackageSHA256 == r.Management.PackageSHA256 && receipt.Outcome == "complete" && receipt.DatabaseInstalled && receipt.AlignmentInstalled && receipt.EnforcementComplete && receipt.RevisionID == r.Management.Manifest.RevisionID && receipt.AgentPIDAfter > 0 && receipt.CoreBootID != ""
}

// The existing Node providers read systemd MainPID and /proc starttime for
// GetXrayBootID, and pair the retained Bundle with the actual Core binding.
// Read those same facts over the existing authenticated runner. No Node entry
// that installs, applies or rebuilds a runtime is invoked by verification.
const restoredRuntimeReadScript = `set -eu
test "$(id -u)" = 0
agent=$(systemctl show xnode-agent.service --property=MainPID --value)
core=$(systemctl show xray.service --property=MainPID --value)
test "$agent" -gt 0
test "$core" -gt 0
test /proc/"$agent"/exe -ef "$agent_binary"
test /proc/"$core"/exe -ef "$core_binary"
actual=$(od -An -tx1 /proc/"$core"/cmdline | tr -d ' \n')
expected=$(printf '%s\000run\000-config\000%s\000' "$core_binary" "$core_config" | od -An -tx1 | tr -d ' \n')
test "$actual" = "$expected"
if tr '\000' '\n' < /proc/"$core"/environ | grep -qE '^(xray[.]location[.]confdir|XRAY_LOCATION_CONFDIR)='; then exit 1; fi
agent_ticks=$(sed 's/^.*) //' /proc/"$agent"/stat | awk '{print $20}')
core_ticks=$(sed 's/^.*) //' /proc/"$core"/stat | awk '{print $20}')
test -f "$source_file" && test ! -L "$source_file"
source_hash=$(sha256sum "$source_file" | cut -d ' ' -f 1)
config_hash=$(sha256sum "$core_config" | cut -d ' ' -f 1)
test "$(systemctl show xnode-agent.service --property=MainPID --value)" = "$agent"
test "$(systemctl show xray.service --property=MainPID --value)" = "$core"
printf 'XUI_DD_RESTORED\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n' "$(cat /proc/sys/kernel/random/boot_id)" "$agent" "$agent_ticks" "$core" "$core_ticks" "$source_hash" "$config_hash"
`

type restoredRuntime struct {
	boot, sourceHash, configHash string
	agentPID, corePID            int
	agentTicks, coreTicks        uint64
}

func readRestoredRuntime(ctx context.Context, runner bootstrap.CommandRunner, r *record, receipt command.StateRestoreResult) (restoredRuntime, error) {
	var facts restoredRuntime
	layout := r.Management.Manifest.Layout
	var source events.PackageEntry
	for _, entry := range r.Management.Manifest.Entries {
		if entry.Purpose == "source" {
			source = entry
		}
	}
	if source.Path == "" || source.SHA256 == "" {
		return facts, errors.New("original restored Bundle source is unavailable")
	}
	script := "agent_binary=" + shellQuote(layout.AgentBinary) + "\ncore_binary=" + shellQuote(layout.Core.Binary) + "\ncore_config=" + shellQuote(layout.Core.ConfigPath) + "\nsource_file=" + shellQuote(source.Path) + "\n" + restoredRuntimeReadScript
	output, err := runner.Run(ctx, r.Result.NodeID, "/bin/sh -s", []byte(script))
	fields := strings.Split(strings.TrimSuffix(string(output.Stdout), "\n"), "\t")
	if err != nil || output.ExitCode != 0 || len(fields) != 8 || fields[0] != "XUI_DD_RESTORED" {
		return facts, errors.Join(err, errors.New("restored process or source read failed"))
	}
	facts.boot, facts.sourceHash, facts.configHash = fields[1], fields[6], fields[7]
	agentPID, e1 := strconv.Atoi(fields[2])
	agentTicks, e2 := strconv.ParseUint(fields[3], 10, 64)
	corePID, e3 := strconv.Atoi(fields[4])
	coreTicks, e4 := strconv.ParseUint(fields[5], 10, 64)
	facts.agentPID, facts.agentTicks, facts.corePID, facts.coreTicks = agentPID, agentTicks, corePID, coreTicks
	// The original Restore starts this Agent before that Agent rebuilds Core.
	// A reused Agent PID starting after the original Core cannot match it.
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil || agentTicks == 0 || agentTicks > coreTicks || agentPID != receipt.AgentPIDAfter || xray.GetXrayBootID(corePID, coreTicks) != receipt.CoreBootID || facts.boot != r.Result.FinalSystem.BootID || facts.sourceHash != source.SHA256 || facts.configHash == "" {
		return facts, errors.New("original restored Agent, Core generation or Bundle source differs")
	}
	return facts, nil
}

func (s *Service) verify(ctx context.Context, r *record) (*Verification, error) {
	if _, err := s.finalSystem(ctx, r, r.Result.FinalSystem); err != nil {
		return nil, err
	}
	receipt, err := s.recovery.ReadRestoreReceipt(ctx, r.Result.NodeID, r.Result.Attempts.Restore.ID, r.Management.PackageSHA256)
	if err != nil || !restoreComplete(receipt, r) || r.Restore == nil || r.Restore.Installed == nil || !reflect.DeepEqual(receipt, *r.Restore.Installed) {
		return nil, errors.Join(err, errors.New("original restore receipt is not complete"))
	}
	path, err := s.recordPath(r.RootTaskID)
	if err != nil {
		return nil, err
	}
	directory := filepath.Join(filepath.Dir(path), "verification-"+r.LatestTaskID)
	if err := os.Mkdir(directory, 0700); err != nil {
		return nil, err
	}
	output := &bootstrapOutput{CommandRunner: s.transport, directory: directory, rootID: r.RootTaskID, taskID: r.LatestTaskID, planID: r.Management.Bootstrap.ID, multiple: true}
	before, err := readRestoredRuntime(ctx, output, r, receipt)
	if err != nil {
		return nil, err
	}
	snapshot, err := telemetry.ReadNodeSnapshot(ctx, output, r.Result.NodeID)
	if err != nil {
		return nil, err
	}
	after, err := readRestoredRuntime(ctx, output, r, receipt)
	if err != nil || before != after || snapshot.Xray.Value.Runtime == nil || snapshot.Xray.Value.Runtime.PID != after.corePID {
		return nil, errors.Join(err, errors.New("restored runtime changed during observation"))
	}
	running := snapshot.RunningConfig.Value
	if running == nil || running.BinaryPath != r.Management.Manifest.Layout.Core.Binary || running.ConfigPath != r.Management.Manifest.Layout.Core.ConfigPath {
		return nil, errors.New("restored running configuration binding differs")
	}
	if r.Restore.Alignment == nil || !reflect.DeepEqual(snapshot.Traffic.Value.Recovery, r.Restore.Alignment) {
		return nil, errors.New("current Node recovery basis differs from the original Restore")
	}
	return verifyRestoredObservation(r, receipt, snapshot)
}

func verifyRestoredObservation(r *record, receipt command.StateRestoreResult, snapshot telemetry.NodeObservation) (*Verification, error) {
	x := snapshot.Xray.Value
	running := snapshot.RunningConfig.Value
	confirmation := snapshot.RuntimeConfirmation
	management := snapshot.ManagementHealth
	if snapshot.Traffic.Error != nil || snapshot.Traffic.Value.NodeID != r.Result.NodeID || snapshot.Traffic.Value.Source != "persisted_node_counters" || snapshot.Xray.Error != nil || x.Runtime == nil || x.Runtime.PID <= 0 || x.Version == nil || *x.Version != r.Result.Options.Bootstrap.Core.Version ||
		snapshot.RunningConfig.Error != nil || running == nil || running.RuntimeState != bundle.RuntimeStateApplied || running.Status != bundle.StatusSucceeded ||
		running.RequestedRevisionID != receipt.RevisionID || running.RunningRevisionID != receipt.RevisionID || running.CoreType != r.Result.Options.Bootstrap.Core.Type || running.CoreVersion != r.Result.Options.Bootstrap.Core.Version ||
		confirmation == nil || confirmation.Error != nil || confirmation.Value.NodeID != r.Result.NodeID ||
		management == nil || management.Error != nil || management.Value.NodeID != r.Result.NodeID || !management.Value.Health.DBHealthy || !management.Value.Health.CoreHealthy ||
		snapshot.Certificates.Error != nil || snapshot.CertificateAutonomy == nil || snapshot.CertificateAutonomy.Error != nil || snapshot.CertificateAutonomy.Value.NodeID != r.Result.NodeID ||
		!strings.HasPrefix(receipt.CoreBootID, strconv.Itoa(x.Runtime.PID)+":") {
		return nil, errors.New("fresh Node source, management, Core, enforcement or certificate autonomy is not confirmed")
	}
	return &Verification{RequestID: snapshot.RequestID, CorePID: x.Runtime.PID, CoreBootID: receipt.CoreBootID, RevisionID: receipt.RevisionID, ObservedAt: time.Now().UTC()}, nil
}
