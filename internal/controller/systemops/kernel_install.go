package systemops

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"sync"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/tasks"
	"golang.org/x/crypto/ssh"
)

const KernelInstallTaskKind = "node.kernel.install"
const kernelInstallPrefix = "LC_ALL=C DEBIAN_FRONTEND=noninteractive apt-get -q=1 -y --no-remove --no-install-recommends -o APT::Cmd::Pattern-Only=true -o APT::Get::Force-Yes=false -o APT::Get::allow-downgrades=false -o APT::Get::allow-change-held-packages=false -o APT::Ignore-Hold=false install -- "
const kernelNativeArchitectureCommand = "dpkg --print-architecture"
const kernelInstalledPrefix = "LC_ALL=C dpkg-query -W -f='${Package}\t${Version}\t${Architecture}\t${db:Status-Status}\n' -- "

type KernelSelection struct {
	Name         string `json:"name"`
	Version      string `json:"version"`
	Architecture string `json:"architecture"`
}

var kernelName = regexp.MustCompile(`^linux-image-[0-9][a-z0-9+.-]*-(amd64|arm64)$`)
var kernelVersion = regexp.MustCompile(`^([0-9]+:)?[0-9][A-Za-z0-9.+~\-]*$`)

func (p KernelSelection) Valid() bool {
	return kernelName.MatchString(p.Name) && !strings.Contains(p.Name, "-unsigned") &&
		kernelVersion.MatchString(p.Version) && (p.Architecture == "amd64" || p.Architecture == "arm64") &&
		strings.HasSuffix(p.Name, "-"+p.Architecture)
}

type InstalledKernel struct {
	KernelSelection
	Status string `json:"status"`
}

type KernelInstallResult struct {
	NodeID    string           `json:"node_id"`
	Package   KernelSelection  `json:"package"`
	Outcome   string           `json:"outcome"`
	ExitCode  *int             `json:"exit_code"`
	Installed *InstalledKernel `json:"installed"`
	ErrorCode string           `json:"error_code,omitempty"`
}

type AvailableKernelReader interface {
	ListAvailableKernels(context.Context, string) ([]KernelPackage, error)
}

type kernelAuthorization struct {
	nodeID    string
	selection KernelSelection
}

type KernelInstallService struct {
	nodes      AptNodeReader
	available  AvailableKernelReader
	reader     CommandRunner
	runner     AptStreamRunner
	creator    *tasks.TaskCreator
	store      AptTaskStore
	dispatcher *tasks.Dispatcher
	admission  sync.Map
}

func NewKernelInstallService(nodes AptNodeReader, available AvailableKernelReader, reader CommandRunner, runner AptStreamRunner, creator *tasks.TaskCreator, store AptTaskStore, dispatcher *tasks.Dispatcher) *KernelInstallService {
	return &KernelInstallService{nodes: nodes, available: available, reader: reader, runner: runner, creator: creator, store: store, dispatcher: dispatcher}
}

func (s *KernelInstallService) InstallKernel(ctx context.Context, nodeID string, selection KernelSelection) (contracttask.Task, error) {
	if !selection.Valid() {
		return contracttask.Task{}, derrors.New(derrors.CodeInvalid, "kernel package selection is invalid")
	}
	if s == nil || s.nodes == nil || s.available == nil || s.reader == nil || s.runner == nil || s.creator == nil || s.store == nil || s.dispatcher == nil {
		return contracttask.Task{}, derrors.New(derrors.CodeUnavailable, "kernel install runtime is unavailable")
	}
	if _, err := s.nodes.Get(ctx, nodeID); err != nil {
		return contracttask.Task{}, err
	}
	raw, err := json.Marshal(KernelInstallResult{NodeID: nodeID, Package: selection, Outcome: "queued"})
	if err != nil {
		return contracttask.Task{}, err
	}
	return s.dispatcher.Enqueue(func() (contracttask.Task, error) {
		t, err := s.creator.CreateTask(ctx, KernelInstallTaskKind, &nodeID, raw)
		if err == nil {
			s.admission.Store(t.ID, kernelAuthorization{nodeID, selection})
		}
		return t, err
	})
}

func (s *KernelInstallService) prepare(ctx context.Context, auth kernelAuthorization) error {
	packages, err := s.available.ListAvailableKernels(ctx, auth.nodeID)
	if err != nil {
		return err
	}
	found := false
	for _, p := range packages {
		if p.Name == auth.selection.Name && p.Version == auth.selection.Version && p.Architecture == auth.selection.Architecture {
			found = true
			break
		}
	}
	if !found {
		return errors.New("selected kernel is no longer available")
	}
	arch, err := s.reader.Run(ctx, auth.nodeID, kernelNativeArchitectureCommand, nil)
	if err != nil {
		return err
	}
	if arch.ExitCode != 0 || strings.TrimSuffix(string(arch.Stdout), "\n") != auth.selection.Architecture {
		return errors.New("selected kernel does not match native architecture")
	}
	return nil
}

func (s *KernelInstallService) HandleTask(ctx context.Context, task contracttask.Task) error {
	var result KernelInstallResult
	if err := json.Unmarshal(task.Payload, &result); err != nil {
		return err
	}
	result.Outcome, result.ExitCode, result.ErrorCode = "unknown", nil, "kernel.exit_unknown"
	authorization, admitted := s.admission.LoadAndDelete(task.ID)
	feedback := tasks.NewFeedback(s.store)
	var runErr error
	var output *aptOutput
	if !admitted {
		runErr = errors.New("kernel installation was not accepted by this process")
	} else {
		auth := authorization.(kernelAuthorization)
		result.NodeID, result.Package = auth.nodeID, auth.selection
		runErr = feedback.SetPhase(ctx, task.ID, "kernel_prepare", 0)
		if runErr == nil {
			_, runErr = feedback.AppendLog(ctx, task.ID, contracttask.StreamSystem, contracttask.SourceKernelInstall, "Checking the selected available kernel and native architecture before installation.")
		}
		if runErr == nil {
			runErr = s.prepare(ctx, auth)
		}
		if runErr != nil {
			result.Outcome, result.ErrorCode = "failed", "kernel.prepare_failed"
		} else {
			runErr = feedback.SetPhase(ctx, task.ID, "kernel_installing", 0)
			if runErr != nil {
				result.Outcome, result.ErrorCode = "failed", "kernel.feedback_failed"
			} else {
				output = newAptOutput(func(stream contracttask.LogStream, message string) error {
					_, err := feedback.AppendLog(ctx, task.ID, stream, contracttask.SourceKernelInstall, message)
					return err
				})
				commandResult, err := s.runner.RunStream(ctx, auth.nodeID, kernelInstallPrefix+"'"+auth.selection.Name+":"+auth.selection.Architecture+"="+auth.selection.Version+"'", output.Write)
				runErr = err
				var exit *ssh.ExitError
				if err == nil {
					result.ExitCode = &commandResult.ExitCode
				} else if errors.As(err, &exit) && exit.ExitStatus() >= 0 && exit.Signal() == "" {
					code := exit.ExitStatus()
					result.ExitCode = &code
				}
				if result.ExitCode != nil {
					if *result.ExitCode != 0 {
						result.Outcome, result.ErrorCode = "failed", "kernel.nonzero_exit"
						if runErr == nil {
							runErr = errors.New("apt exited with a nonzero status")
						}
					} else {
						result.ErrorCode = "kernel.install_unconfirmed"
						observed, queryErr := s.reader.Run(ctx, auth.nodeID, kernelInstalledPrefix+"'"+auth.selection.Name+":"+auth.selection.Architecture+"'", nil)
						if queryErr == nil && observed.ExitCode == 0 {
							fields := strings.Split(strings.TrimSuffix(string(observed.Stdout), "\n"), "\t")
							if len(fields) == 4 {
								result.Installed = &InstalledKernel{KernelSelection: KernelSelection{fields[0], fields[1], fields[2]}, Status: fields[3]}
							}
						}
						if queryErr == nil && result.Installed != nil && result.Installed.KernelSelection == auth.selection && result.Installed.Status == "installed" {
							result.Outcome, result.ErrorCode = "installed", ""
						} else {
							runErr = errors.Join(runErr, queryErr, errors.New("selected kernel installation was not confirmed by dpkg"))
						}
					}
				}
			}
		}
	}
	finalCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	var finishErr error
	if output != nil {
		output.emit = func(stream contracttask.LogStream, message string) error {
			_, err := feedback.AppendLog(finalCtx, task.ID, stream, contracttask.SourceKernelInstall, message)
			return err
		}
		finishErr = output.Finish()
		if finishErr != nil {
			result.ErrorCode = "kernel.feedback_failed"
		}
	}
	persistErr := s.persistKernel(finalCtx, task.ID, result)
	message := "Installation outcome is unknown; package or dependency changes may have occurred. No automatic retry."
	switch result.Outcome {
	case "installed":
		message = "dpkg confirmed the exact selected package installed. The running kernel has not been changed by this operation."
	case "failed":
		if result.ExitCode == nil {
			message = "Pre-installation checks failed; apt install was not executed."
		} else {
			message = "Apt exited with a nonzero status; package or dependency changes may have occurred. No automatic retry."
		}
	}
	_, logErr := feedback.AppendLog(finalCtx, task.ID, contracttask.StreamSystem, contracttask.SourceKernelInstall, message)
	return errors.Join(runErr, finishErr, persistErr, logErr)
}

func (s *KernelInstallService) persistKernel(ctx context.Context, id string, result KernelInstallResult) error {
	raw, err := json.Marshal(result)
	if err != nil {
		return err
	}
	progress := 0
	if result.Outcome == "installed" {
		progress = 100
	}
	return s.store.UpdatePayload(ctx, id, raw, result.Outcome, progress)
}

func (s *KernelInstallService) RecoverInterrupted(ctx context.Context) error {
	previous, err := s.store.List(ctx, contracttask.TaskFilter{Kind: KernelInstallTaskKind})
	if err != nil {
		return err
	}
	for _, task := range previous {
		if task.Status != contracttask.StatusQueued && task.Status != contracttask.StatusRunning {
			continue
		}
		var result KernelInstallResult
		if err := json.Unmarshal(task.Payload, &result); err != nil {
			return err
		}
		result.Outcome, result.ErrorCode = "unknown", "kernel.process_interrupted"
		if err := s.persistKernel(ctx, task.ID, result); err != nil {
			return err
		}
		if _, err := s.store.UpdateStatus(ctx, task.ID, contracttask.StatusFailed, "unknown", 0); err != nil {
			return err
		}
	}
	return nil
}
