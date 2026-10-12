package systemops

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sync"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/controller/tasks"
	"golang.org/x/crypto/ssh"
)

const KernelDefaultTaskKind = "node.kernel.default"
const kernelDefaultPreviewCommand = "LC_ALL=C grub-mkconfig"
const kernelDefaultGenerateCommand = "LC_ALL=C update-grub"

type KernelDefaultSelection struct {
	EntryID  string `json:"entry_id"`
	Snapshot string `json:"snapshot"`
}

var kernelDefaultSnapshot = regexp.MustCompile(`^[a-f0-9]{64}$`)

func (s KernelDefaultSelection) Valid() bool {
	return kernelDefaultID.MatchString(s.EntryID) && kernelDefaultSnapshot.MatchString(s.Snapshot)
}

type KernelDefaultResult struct {
	NodeID       string                 `json:"node_id"`
	Selection    KernelDefaultSelection `json:"selection"`
	Outcome      string                 `json:"outcome"`
	Stage        string                 `json:"stage"`
	ExitCode     *int                   `json:"exit_code"`
	PreviewExit  *int                   `json:"preview_exit_code,omitempty"`
	WriteExit    *int                   `json:"write_exit_code,omitempty"`
	GenerateExit *int                   `json:"generate_exit_code,omitempty"`
	Before       *KernelDefaultState    `json:"before"`
	After        *KernelDefaultState    `json:"after"`
	ErrorCode    string                 `json:"error_code,omitempty"`
}

type kernelDefaultAuthorization struct {
	nodeID    string
	selection KernelDefaultSelection
}

type KernelDefaultService struct {
	nodes      AptNodeReader
	reader     *KernelDefaultReader
	runner     AptStreamRunner
	creator    *tasks.TaskCreator
	store      AptTaskStore
	dispatcher *tasks.Dispatcher
	admission  sync.Map
}

func NewKernelDefaultService(nodes AptNodeReader, reader *KernelDefaultReader, runner AptStreamRunner, creator *tasks.TaskCreator, store AptTaskStore, dispatcher *tasks.Dispatcher) *KernelDefaultService {
	return &KernelDefaultService{nodes: nodes, reader: reader, runner: runner, creator: creator, store: store, dispatcher: dispatcher}
}

func (s *KernelDefaultService) SetDefaultKernel(ctx context.Context, nodeID string, selection KernelDefaultSelection) (contracttask.Task, error) {
	if nodeID == "" || !selection.Valid() {
		return contracttask.Task{}, derrors.New(derrors.CodeInvalid, "kernel default selection is invalid")
	}
	if s == nil || s.nodes == nil || s.reader == nil || s.runner == nil || s.creator == nil || s.store == nil || s.dispatcher == nil {
		return contracttask.Task{}, derrors.New(derrors.CodeUnavailable, "kernel default runtime is unavailable")
	}
	if _, err := s.nodes.Get(ctx, nodeID); err != nil {
		return contracttask.Task{}, err
	}
	raw, err := json.Marshal(KernelDefaultResult{NodeID: nodeID, Selection: selection, Outcome: "queued", Stage: "queued"})
	if err != nil {
		return contracttask.Task{}, err
	}
	return s.dispatcher.Enqueue(func() (contracttask.Task, error) {
		task, err := s.creator.CreateTask(ctx, KernelDefaultTaskKind, &nodeID, raw)
		if err == nil {
			s.admission.Store(task.ID, kernelDefaultAuthorization{nodeID, selection})
		}
		return task, err
	})
}

func selectedDefault(read kernelDefaultRead, selection KernelDefaultSelection) *KernelDefaultEntry {
	if read.state.Status != "ready" || read.state.Snapshot == nil || *read.state.Snapshot != selection.Snapshot {
		return nil
	}
	for _, entry := range read.state.Entries {
		if entry.EntryID == selection.EntryID {
			return &entry
		}
	}
	return nil
}

func actualGRUBExit(result sshtransport.CommandResult, err error) *int {
	if err == nil {
		return &result.ExitCode
	}
	var exit *ssh.ExitError
	if errors.As(err, &exit) && exit.ExitStatus() >= 0 && exit.Signal() == "" {
		code := exit.ExitStatus()
		return &code
	}
	return nil
}

func (s *KernelDefaultService) HandleTask(ctx context.Context, task contracttask.Task) error {
	var result KernelDefaultResult
	if err := json.Unmarshal(task.Payload, &result); err != nil {
		return err
	}
	result.Outcome, result.Stage, result.ErrorCode = "unknown", "prepare", "kernel_default.authorization_missing"
	authorization, admitted := s.admission.LoadAndDelete(task.ID)
	feedback := tasks.NewFeedback(s.store)
	var runErr, feedbackErr error
	log := func(message string) {
		_, err := feedback.AppendLog(ctx, task.ID, contracttask.StreamSystem, contracttask.SourceKernelDefault, message)
		feedbackErr = errors.Join(feedbackErr, err)
	}
	phase := func(stage string) {
		result.Stage = stage
		feedbackErr = errors.Join(feedbackErr, feedback.SetPhase(ctx, task.ID, "kernel_default_"+stage, 0))
		// Persist the last known stage before the next irreversible step.
		feedbackErr = errors.Join(feedbackErr, s.persistDefault(ctx, task.ID, result))
	}
	var before kernelDefaultRead
	var target *KernelDefaultEntry
	var output *aptOutput
	if !admitted {
		runErr = errors.New("kernel default task was not admitted by this process")
	} else {
		auth := authorization.(kernelDefaultAuthorization)
		result.NodeID, result.Selection = auth.nodeID, auth.selection
		phase("prepare")
		log("Reading installed images, the actual GRUB menu and the confirmation snapshot.")
		before, runErr = s.reader.read(ctx, auth.nodeID)
		if runErr == nil {
			result.Before = &before.state
			target = selectedDefault(before, auth.selection)
			if target == nil {
				runErr = errors.New("the confirmed GRUB selection has expired or is unsupported")
				result.ErrorCode = "kernel_default.selection_expired"
			}
		}
		if runErr == nil && feedbackErr == nil {
			preview, err := s.reader.runner.Run(ctx, auth.nodeID, kernelDefaultPreviewCommand, nil)
			result.PreviewExit = actualGRUBExit(preview, err)
			if err != nil || result.PreviewExit == nil || *result.PreviewExit != 0 {
				runErr = errors.Join(err, errors.New("standard GRUB preview failed"))
				result.ErrorCode = "kernel_default.preview_failed"
			} else {
				menu, reason := parseGRUBMenu(preview.Stdout, before.images)
				if reason != "" || !sameGRUBGeneration(before.menu, menu) || !containsDefaultEntry(menu, *target) {
					runErr = errors.New("GRUB preview no longer matches the confirmed menu")
					result.ErrorCode = "kernel_default.preview_changed"
				}
			}
		}
		if runErr == nil && feedbackErr == nil {
			latest, err := s.reader.read(ctx, auth.nodeID)
			if err != nil || selectedDefault(latest, auth.selection) == nil {
				runErr = errors.Join(err, errors.New("GRUB inputs changed during preparation"))
				result.ErrorCode = "kernel_default.selection_expired"
			}
		}
		if runErr != nil || feedbackErr != nil {
			result.Outcome = "failed"
			if result.ErrorCode == "kernel_default.authorization_missing" {
				result.ErrorCode = "kernel_default.prepare_failed"
			}
		} else {
			output = newAptOutput(func(stream contracttask.LogStream, message string) error {
				_, err := feedback.AppendLog(ctx, task.ID, stream, contracttask.SourceKernelDefault, message)
				// A log failure must not close SSH or hide the actual execution
				// result. Preserve the error and continue the bounded operation.
				feedbackErr = errors.Join(feedbackErr, err)
				return nil
			})
			phase("write")
			log("Writing the single fixed-ID GRUB default drop-in; grubenv and saved/next/prev entries are preserved.")
			if feedbackErr != nil {
				result.Outcome, result.ErrorCode = "failed", "kernel_default.feedback_failed"
			} else {
				write, err := s.runner.RunStream(ctx, auth.nodeID, kernelDefaultWriteCommand(target.EntryID), output.Write)
				result.WriteExit = actualGRUBExit(write, err)
				result.ExitCode = result.WriteExit
				runErr = err
				if result.WriteExit == nil {
					result.Outcome, result.ErrorCode = "unknown", "kernel_default.write_exit_unknown"
				} else if *result.WriteExit != 0 {
					result.Outcome, result.ErrorCode = "failed", "kernel_default.write_failed"
					runErr = errors.Join(runErr, errors.New("GRUB drop-in write failed"))
				} else if runErr == nil {
					phase("generate")
					log("Running the standard update-grub once. Tool exit alone does not confirm the default.")
					generated, err := s.runner.RunStream(ctx, auth.nodeID, kernelDefaultGenerateCommand, output.Write)
					result.GenerateExit = actualGRUBExit(generated, err)
					result.ExitCode = result.GenerateExit
					runErr = errors.Join(runErr, err)
					result.Outcome, result.ErrorCode = "unknown", "kernel_default.generate_exit_unknown"
					if result.GenerateExit != nil && *result.GenerateExit != 0 {
						result.Outcome, result.ErrorCode = "failed", "kernel_default.generate_failed"
						runErr = errors.Join(runErr, errors.New("update-grub exited unsuccessfully"))
					}
				}
				phaseBeforeReadback := result.Stage
				phase("readback")
				after, readErr := s.reader.read(ctx, auth.nodeID)
				if readErr == nil {
					result.After = &after.state
				}
				if result.GenerateExit != nil && *result.GenerateExit == 0 && runErr == nil {
					observed := after.state.Default
					if readErr == nil && after.state.Status == "ready" && observed != nil && observed.Mode == "fixed" && observed.Selector == target.EntryID && observed.EntryID == target.EntryID && observed.Release == target.Release && containsDefaultEntry(after.menu, *target) && sameGRUBGeneration(before.menu, after.menu) && sameGRUBOtherInputs(before, after) {
						result.Outcome, result.ErrorCode = "set", ""
					} else {
						result.Outcome, result.ErrorCode = "unknown", "kernel_default.readback_unconfirmed"
						runErr = errors.Join(runErr, readErr, errors.New("effective persistent default was not confirmed"))
					}
				} else {
					result.Stage = phaseBeforeReadback
					runErr = errors.Join(runErr, readErr)
				}
			}
		}
	}
	finalCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if output != nil {
		output.emit = func(stream contracttask.LogStream, message string) error {
			_, err := feedback.AppendLog(finalCtx, task.ID, stream, contracttask.SourceKernelDefault, message)
			return err
		}
		feedbackErr = errors.Join(feedbackErr, output.Finish())
	}
	if feedbackErr != nil {
		result.ErrorCode = "kernel_default.feedback_failed"
	}
	persistErr := s.persistDefault(finalCtx, task.ID, result)
	message := "GRUB default is not confirmed. Configuration may be partially changed; no automatic retry or rollback."
	if result.Outcome == "set" {
		message = "The actual generated GRUB configuration confirms the selected persistent default. Existing next_entry still takes precedence for one boot. No reboot or running-kernel change is claimed."
	} else if result.Outcome == "failed" && result.WriteExit == nil {
		message = "Preparation failed; the GRUB default was not written. Refresh the real state before another confirmation."
	}
	_, logErr := feedback.AppendLog(finalCtx, task.ID, contracttask.StreamSystem, contracttask.SourceKernelDefault, message)
	if logErr != nil {
		result.ErrorCode = "kernel_default.feedback_failed"
		persistErr = errors.Join(persistErr, s.persistDefault(finalCtx, task.ID, result))
	}
	if result.Outcome != "set" && runErr == nil {
		runErr = errors.New("kernel default was not confirmed")
	}
	return errors.Join(runErr, feedbackErr, persistErr, logErr)
}

func kernelDefaultWriteCommand(entryID string) string {
	contents := kernelDefaultMarker + "\nGRUB_DEFAULT=" + quoteGRUBShell(entryID) + "\n"
	return "LC_ALL=C sh -c " + quoteGRUBShell("set -eu; mkdir -p /etc/default/grub.d; test ! -L "+kernelDefaultDropIn+"; umask 022; printf '%s' "+quoteGRUBShell(contents)+" > "+kernelDefaultDropIn+"; chmod 0644 "+kernelDefaultDropIn+"; printf 'XUI fixed GRUB default drop-in written.\\n'")
}

func containsDefaultEntry(menu *grubMenu, target KernelDefaultEntry) bool {
	if menu != nil {
		for _, entry := range menu.entries {
			if entry == target {
				return true
			}
		}
	}
	return false
}

func sameGRUBOtherInputs(before, after kernelDefaultRead) bool {
	for command, value := range before.inputs {
		if command != kernelDefaultFilesCommand && !bytes.Equal(value, after.inputs[command]) {
			return false
		}
	}
	excluded := func(key string) bool {
		return key == "file:/boot/grub/grub.cfg" || key == "mode:/boot/grub/grub.cfg" || key == "file:"+kernelDefaultDropIn || key == "mode:"+kernelDefaultDropIn
	}
	for key, value := range before.files {
		if !excluded(key) && !bytes.Equal(value, after.files[key]) {
			return false
		}
	}
	for key := range after.files {
		if _, exists := before.files[key]; !exists && !excluded(key) {
			return false
		}
	}
	return true
}

func (s *KernelDefaultService) persistDefault(ctx context.Context, id string, result KernelDefaultResult) error {
	raw, err := json.Marshal(result)
	if err != nil {
		return err
	}
	progress := 0
	if result.Outcome == "set" {
		progress = 100
	}
	return s.store.UpdatePayload(ctx, id, raw, "kernel_default_"+result.Stage, progress)
}

func (s *KernelDefaultService) RecoverInterrupted(ctx context.Context) error {
	previous, err := s.store.List(ctx, contracttask.TaskFilter{Kind: KernelDefaultTaskKind})
	if err != nil {
		return err
	}
	for _, task := range previous {
		if task.Status != contracttask.StatusQueued && task.Status != contracttask.StatusRunning {
			continue
		}
		var result KernelDefaultResult
		if err := json.Unmarshal(task.Payload, &result); err != nil {
			return fmt.Errorf("read interrupted kernel default task: %w", err)
		}
		result.Outcome = "unknown"
		result.ErrorCode = "kernel_default.process_interrupted"
		if err := s.persistDefault(ctx, task.ID, result); err != nil {
			return err
		}
		if _, err := s.store.UpdateStatus(ctx, task.ID, contracttask.StatusFailed, "kernel_default_"+result.Stage, 0); err != nil {
			return err
		}
	}
	return nil
}
