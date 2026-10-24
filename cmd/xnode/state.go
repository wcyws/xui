//go:build linux

package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	"github.com/wcyws/xui/internal/node/agent"
	"github.com/wcyws/xui/internal/node/deploy"
	"github.com/wcyws/xui/internal/node/events"
	"github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
	nodetraffic "github.com/wcyws/xui/internal/node/traffic"
	"github.com/wcyws/xui/internal/node/xray"
)

func cmdState(args []string) error {
	if len(args) == 0 {
		return errors.New("state requires inbox, export, preview, prepare, import, status or cleanup")
	}
	if args[0] == "dd-freeze" || args[0] == "dd-freeze-status" {
		return cmdDDFreezeState(args)
	}
	fs := flag.NewFlagSet("state "+args[0], flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "return safe execution JSON")
	file := fs.String("file", "", "selected original Node package")
	id := fs.String("id", "", "original restore Task ID")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if !*asJSON || fs.NArg() != 0 {
		return errors.New("state requires --json")
	}
	cfg, err := agent.LoadAgentConfig()
	if err != nil {
		return err
	}
	ctx := context.Background()
	switch args[0] {
	case "inbox":
		path, err := os.MkdirTemp(filepath.Dir(cfg.StateDBPath), ".node-upload-")
		if err != nil {
			return err
		}
		return stateReply(map[string]string{"path": path}, nil)
	case "cleanup":
		// Only an exact artifact created by this request is eligible. Accepted
		// restore candidates/originals/recovery and existing backups are outside
		// these two private staging shapes; there is no scan or retention policy.
		parent, name := filepath.Dir(*file), filepath.Base(*file)
		base := filepath.Base(parent)
		valid := (strings.HasPrefix(base, ".node-capture-") && name == "node-state.tar.gz") || (strings.HasPrefix(base, ".node-upload-") && name == "selected.tar.gz")
		if !filepath.IsAbs(*file) || filepath.Clean(*file) != *file || filepath.Dir(parent) != filepath.Dir(cfg.StateDBPath) || !valid {
			return stateReply(nil, errors.New("not an exact Node request artifact"))
		}
		return stateReply(map[string]bool{"removed": true}, os.RemoveAll(parent))
	case "export":
		raw, envelope, err := forwardCommand(cfg.IPCSocketPath, command.StateExportCommand, json.RawMessage(`{}`))
		if err != nil {
			return err
		}
		if _, err := stdout.Write(raw); err != nil {
			return err
		}
		if !*envelope.OK {
			return errors.New("Node export failed")
		}
		return nil
	case "preview":
		p, err := stageStateFile(ctx, cfg, *file)
		if err != nil {
			return stateReply(nil, err)
		}
		defer p.Cleanup()
		return stateReply(p.Manifest, nil)
	case "prepare":
		result, err := prepareState(ctx, cfg, *file, *id)
		return stateReply(result, err)
	case "import":
		var plan command.StateImportPlan
		decoder := json.NewDecoder(os.Stdin)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&plan); err != nil {
			return errors.New("invalid restore plan")
		}
		if err := decoder.Decode(new(any)); err != io.EOF {
			return errors.New("invalid single restore plan")
		}
		result, err := importState(ctx, cfg, plan)
		return stateReply(result, err)
	case "status":
		dir, err := events.RestoreDirectory(cfg.StateDBPath, *id)
		if err != nil {
			return err
		}
		var result command.StateRestoreResult
		if err := events.ReadJSON(filepath.Join(dir, "result.json"), &result); err != nil {
			return err
		}
		if result.RestoreID != *id {
			return errors.New("restore result association differs")
		}
		return stateReply(result, nil)
	default:
		return errors.New("unknown state command")
	}
}

// This receipt belongs to the CLI, outside the Agent's frozen owner. It is
// deliberately not a new command/IPC contract or an import permission.
type ddFreezeResult struct {
	OperationID            string     `json:"operation_id"`
	NodeID                 string     `json:"node_id"`
	SourcePackageSHA256    string     `json:"source_package_sha256"`
	PackageSHA256          string     `json:"package_sha256,omitempty"`
	Phase                  string     `json:"phase"`
	Outcome                string     `json:"outcome"`
	Path                   string     `json:"path,omitempty"`
	CutAt                  *time.Time `json:"cut_at,omitempty"`
	CoreStoppedAt          *time.Time `json:"core_stopped_at,omitempty"`
	CertificateJobsDrained bool       `json:"certificate_jobs_drained"`
	AgentPIDBefore         int        `json:"agent_pid_before"`
	AgentStopped           bool       `json:"agent_stopped"`
	HandlersDrained        bool       `json:"handlers_drained"`
	OwnerDrained           bool       `json:"owner_drained"`
	DatabaseClosed         bool       `json:"database_closed"`
	ErrorCode              string     `json:"error_code,omitempty"`
}

type ddFreezeRequest struct {
	SourceFile string                    `json:"source_file"`
	Captured   command.StateExportResult `json:"captured"`
	Result     ddFreezeResult            `json:"result"`
}

func cmdDDFreezeState(args []string) error {
	fs := flag.NewFlagSet("state "+args[0], flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "return private DD receipt")
	id := fs.String("id", "", "original DD operation ID")
	file := ""
	if args[0] == "dd-freeze" {
		fs.StringVar(&file, "file", "", "validated original Node package")
	}
	// DD has one exact input. In particular, repeated flags cannot silently
	// change the operation or package selected by the Controller.
	seen := map[string]bool{}
	for i := 1; i < len(args); i++ {
		name, _, hasValue := strings.Cut(args[i], "=")
		if !strings.HasPrefix(name, "--") || seen[name] || (name != "--json" && name != "--id" && !(name == "--file" && args[0] == "dd-freeze")) {
			return errors.New("invalid or repeated DD state flag")
		}
		seen[name] = true
		if name != "--json" && !hasValue {
			i++ // flag.Parse checks the actual required value below.
		}
	}
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if !*asJSON || fs.NArg() != 0 || *id == "" || (args[0] == "dd-freeze" && !filepath.IsAbs(file)) {
		return errors.New("DD state requires --json --id and freeze requires --file ABS")
	}
	cfg, err := agent.LoadAgentConfig()
	if err != nil {
		return err
	}
	if args[0] == "dd-freeze-status" {
		result, err := readDDFreeze(cfg, *id)
		return stateReply(result, err)
	}
	result, err := freezeDDState(context.Background(), cfg, file, *id)
	return stateReply(result, err)
}

func ddFreezeDirectory(cfg agent.AgentConfig, id string) (string, error) {
	// Reuse the existing operation ID rule, with a separate CLI-local receipt
	// namespace so a later restore cannot overwrite the freeze attempt.
	if _, err := events.RestoreDirectory(cfg.StateDBPath, id); err != nil {
		return "", err
	}
	return filepath.Join(cfg.StateDBPath+".dd-freeze", id), nil
}

func readDDFreeze(cfg agent.AgentConfig, id string) (ddFreezeResult, error) {
	dir, err := ddFreezeDirectory(cfg, id)
	if err != nil {
		return ddFreezeResult{}, err
	}
	var request ddFreezeRequest
	if err := events.ReadJSON(filepath.Join(dir, "request.json"), &request); err != nil {
		return ddFreezeResult{}, err
	}
	if request.Result.OperationID != id {
		return ddFreezeResult{}, errors.New("DD freeze association differs")
	}
	return request.Result, nil
}

func freezeDDState(ctx context.Context, cfg agent.AgentConfig, file, id string) (out ddFreezeResult, err error) {
	dir, err := ddFreezeDirectory(cfg, id)
	if err != nil {
		return out, err
	}
	if _, statErr := os.Stat(dir); statErr == nil || !errors.Is(statErr, os.ErrNotExist) {
		return out, errors.New("DD freeze already attempted; read original status, do not replay")
	}
	p, err := stageStateFile(ctx, cfg, file)
	if err != nil {
		return out, err
	}
	defer func() { err = errors.Join(err, p.Cleanup()) }()
	if err = os.MkdirAll(filepath.Dir(dir), 0700); err != nil {
		return out, err
	}
	if err = os.Mkdir(dir, 0700); err != nil {
		return out, err
	}
	r := ddFreezeRequest{SourceFile: file, Result: ddFreezeResult{OperationID: id, NodeID: p.Manifest.NodeID, SourcePackageSHA256: p.SHA256, Phase: "capture", Outcome: "unknown"}}
	save := func() error { return events.WriteJSON(filepath.Join(dir, "request.json"), r) }
	defer func() {
		if err != nil {
			r.Result.ErrorCode = "node.dd_freeze_failed"
			err = errors.Join(err, save())
		}
		out = r.Result
	}()
	r.Result.AgentPIDBefore, err = events.AgentServicePID(ctx)
	if err != nil {
		return out, err
	}
	if r.Result.AgentPIDBefore <= 0 {
		return out, errors.New("DD final capture requires the original live Agent")
	}
	// An exclusive request and its attempt are durable before the one capture.
	if err = save(); err != nil {
		return out, err
	}
	payload, _ := json.Marshal(command.StateRequest{RestoreID: id, PackagePath: file})
	raw, envelope, err := forwardCommand(cfg.IPCSocketPath, command.StateImportCommand, payload)
	if err != nil {
		return out, err
	}
	if !*envelope.OK {
		return out, errors.New("original owner did not confirm final capture")
	}
	var response command.CommandResponse
	if err = json.Unmarshal(raw, &response); err != nil {
		return out, err
	}
	if err = json.Unmarshal(response.Data, &r.Captured); err != nil {
		return out, err
	}
	r.Result.Phase, r.Result.Outcome = "stop-agent", "partial"
	r.Result.CutAt, r.Result.CoreStoppedAt = &r.Captured.CutAt, &r.Captured.CoreStoppedAt
	r.Result.CertificateJobsDrained = r.Captured.CertificateJobsDrained
	if err = save(); err != nil {
		return out, err
	}
	// No ordinary owner command may follow capture(true): the owner is frozen.
	before, err := events.StopAgent(ctx)
	if err != nil {
		return out, err
	}
	if before != r.Result.AgentPIDBefore {
		return out, errors.New("original Agent generation changed during capture")
	}
	r.Result.AgentStopped, r.Result.HandlersDrained, r.Result.OwnerDrained, r.Result.DatabaseClosed = true, true, true, true
	r.Result.Phase = "archive"
	if err = save(); err != nil {
		return out, err
	}
	if !filepath.IsAbs(r.Captured.Path) {
		return out, errors.New("final capture path unavailable")
	}
	var manifest events.RuntimeManifest
	if err = events.ReadJSON(filepath.Join(r.Captured.Path, "manifest.json"), &manifest); err != nil {
		return out, err
	}
	if manifest.NodeID != r.Result.NodeID || manifest.CutAt.IsZero() || manifest.CoreStoppedAt.IsZero() || !manifest.CutAt.Equal(r.Captured.CutAt) || !manifest.CoreStoppedAt.Equal(r.Captured.CoreStoppedAt) || !r.Captured.CertificateJobsDrained {
		return out, errors.New("final capture association or stop evidence differs")
	}
	final := &events.RuntimePackage{Directory: r.Captured.Path, Database: filepath.Join(r.Captured.Path, "node.db"), Manifest: manifest}
	if err = events.ValidateContents(ctx, final); err != nil {
		return out, err
	}
	archive, err := events.WriteRuntimePackage(ctx, final)
	if err != nil {
		return out, err
	}
	r.Result.Path = archive.Path
	r.Result.PackageSHA256, err = events.FileSHA256(ctx, archive.Path)
	if err != nil {
		return out, err
	}
	r.Result.Phase, r.Result.Outcome = "complete", "frozen"
	if err = save(); err != nil {
		r.Result.Phase, r.Result.Outcome = "archive", "partial"
		return out, err
	}
	return r.Result, nil
}

func stateReply(value any, cause error) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	response := command.CommandResponse{Type: command.ResponseType, RequestID: fmt.Sprintf("xnode-state-%d", time.Now().UnixNano()), OK: cause == nil, Data: raw}
	if cause != nil {
		response.Error = &command.CommandError{Code: "node.state_failed", Message: "Node state operation failed"}
	}
	if err := json.NewEncoder(stdout).Encode(response); err != nil {
		return err
	}
	if cause != nil {
		return fmt.Errorf("Node state operation failed: %w", cause)
	}
	return nil
}
func stageStateFile(ctx context.Context, cfg agent.AgentConfig, file string) (*events.RuntimePackage, error) {
	if !filepath.IsAbs(file) {
		return nil, errors.New("absolute package path required")
	}
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	p, err := events.StageRuntimePackage(ctx, f, filepath.Dir(cfg.StateDBPath))
	if err != nil {
		return nil, err
	}
	if err := events.ValidateTarget(ctx, p, cfg.StateDBPath, agent.AgentConfigPath, cfg.Core.APIAddress); err != nil {
		return nil, errors.Join(err, p.Cleanup())
	}
	p.SHA256, err = events.FileSHA256(ctx, file)
	if err != nil {
		return nil, errors.Join(err, p.Cleanup())
	}
	return p, nil
}
func prepareState(ctx context.Context, cfg agent.AgentConfig, file, id string) (out command.StatePreparation, err error) {
	p, err := stageStateFile(ctx, cfg, file)
	if err != nil {
		return out, err
	}
	dir, err := events.RestoreDirectory(cfg.StateDBPath, id)
	if err != nil {
		return out, errors.Join(err, p.Cleanup())
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0700); err != nil {
		return out, err
	}
	// O_EXCL by directory: an unknown or previous request cannot replay prepare.
	if err := os.Mkdir(dir, 0700); err != nil {
		return out, errors.Join(err, p.Cleanup())
	}
	oldDir := p.Directory
	if err := os.Rename(oldDir, filepath.Join(dir, "candidate")); err != nil {
		return out, err
	}
	p.Directory = filepath.Join(dir, "candidate")
	p.Database = filepath.Join(p.Directory, "node.db")
	out = command.StatePreparation{RestoreID: id, NodeID: p.Manifest.NodeID, PackageSHA256: p.SHA256, OriginalDirectory: dir}
	receipt := command.StateRestoreResult{RestoreID: id, NodeID: out.NodeID, PackageSHA256: out.PackageSHA256, Outcome: "unknown", Phase: "prepare", GapAfter: p.Manifest.CutAt, OriginalDirectory: dir}
	defer func() {
		if err != nil {
			receipt.ErrorCode = "node.restore_prepare_failed"
			_ = events.WriteJSON(filepath.Join(dir, "result.json"), receipt)
		}
	}()
	if err = events.WriteJSON(filepath.Join(dir, "result.json"), receipt); err != nil {
		return out, err
	}
	out.Package, err = events.SnapshotPackage(p)
	if err != nil {
		return out, err
	}
	before, err := events.AgentServicePID(ctx)
	if err != nil {
		return out, err
	}
	receipt.AgentPIDBefore = before
	var captured command.StateExportResult
	if before > 0 {
		payload, _ := json.Marshal(command.StateRequest{RestoreID: id, PackagePath: file})
		raw, envelope, forwardErr := forwardCommand(cfg.IPCSocketPath, command.StateImportCommand, payload)
		if forwardErr != nil {
			return out, forwardErr
		}
		if *envelope.OK {
			var response command.CommandResponse
			if err = json.Unmarshal(raw, &response); err != nil {
				return out, err
			}
			if err = json.Unmarshal(response.Data, &captured); err != nil {
				return out, err
			}
		} else {
			// A genuinely prepared target has no business running row. Every other
			// source/owner failure is retained and rejected, never called disaster.
			existing, openErr := sql.Open("sqlite", "file:"+cfg.StateDBPath+"?mode=ro")
			if openErr != nil {
				return out, openErr
			}
			running, readErr := stateslots.NewRunningConfigRepo(existing).Get()
			closeErr := existing.Close()
			if readErr != nil || closeErr != nil || running != nil {
				return out, errors.Join(readErr, closeErr, errors.New("live Node prepare failed"))
			}
		}
	}
	_, err = events.StopAgent(ctx)
	if err != nil {
		return out, err
	}
	receipt.AgentStopped = true
	receipt.HandlersDrained = true
	receipt.OwnerDrained = true
	receipt.DatabaseClosed = true
	if captured.Path != "" {
		var current events.RuntimeManifest
		if err = events.ReadJSON(filepath.Join(captured.Path, "manifest.json"), &current); err != nil {
			return out, err
		}
		currentPack := &events.RuntimePackage{Directory: captured.Path, Database: filepath.Join(captured.Path, "node.db"), Manifest: current}
		currentSnapshot, readErr := events.SnapshotPackage(currentPack)
		if readErr != nil {
			return out, readErr
		}
		out.Current = &currentSnapshot
		out.CurrentReadable = true
		out.CutAt = &captured.CutAt
		out.CoreStoppedAt = &captured.CoreStoppedAt
		out.CertificateJobsDrained = captured.CertificateJobsDrained
		receipt.GapAfter = captured.CutAt
		if err = events.PreserveCurrentFacts(ctx, currentPack.Database, p.Database); err != nil {
			return out, err
		}
	} else {
		// No live Agent remains. Stop an independently surviving Core before any
		// target files change. Raw originals are retained even when SQLite is lost.
		stopped, stopErr := xray.NewRuntimeStatusProvider().StopActive(ctx)
		if stopErr != nil || stopped.PID != 0 {
			return out, errors.Join(stopErr, errors.New("Core stop not confirmed"))
		}
		now := time.Now().UTC()
		out.CoreStoppedAt = &now
		// A previously installed readable DB can still carry current facts after
		// an Agent process failure. Do not replace those facts with an old package.
		live, readErr := core.ValidateNodeDB(ctx, cfg.StateDBPath, p.Manifest.Schema)
		if readErr == nil {
			running, getErr := stateslots.NewRunningConfigRepo(live).Get()
			if getErr != nil {
				live.Close()
				return out, getErr
			}
			if running != nil {
				source, sourceErr := deploy.ReadCurrentBundle(cfg.StateDBPath, stateslots.NewRunningConfigRepo(live), p.Manifest.Layout.Core)
				if sourceErr != nil {
					live.Close()
					return out, sourceErr
				}
				if source.NodeID != out.NodeID {
					live.Close()
					return out, errors.New("existing Node identity differs")
				}
				original := filepath.Join(dir, "readable-current.db")
				if _, err = core.BackupNodeDB(ctx, live, original); err != nil {
					live.Close()
					return out, err
				}
				snap, snapErr := nodetraffic.NewTrafficSnapshotter(out.NodeID, counters.NewCounterRepo(live)).WithRecovery(statepolicy.NewRecoveryStore(core.NewMetaRepository(live))).SnapshotTraffic()
				if snapErr != nil {
					live.Close()
					return out, snapErr
				}
				out.Current = &snap
				out.CurrentReadable = true
				if err = events.PreserveCurrentFacts(ctx, original, p.Database); err != nil {
					live.Close()
					return out, err
				}
			}
			if err = live.Close(); err != nil {
				return out, err
			}
		}
		out.CertificateJobsDrained = true // original service is proven exited above
	}
	out.Start, err = events.SnapshotPackage(p)
	if err != nil {
		return out, err
	}
	if err = events.WriteJSON(filepath.Join(dir, "candidate.json"), p); err != nil {
		return out, err
	}
	if err = events.WriteJSON(filepath.Join(dir, "preparation.json"), out); err != nil {
		return out, err
	}
	receipt.Outcome = "prepared"
	receipt.Phase = "alignment"
	receipt.CurrentPreserved = out.CurrentReadable
	if err = events.WriteJSON(filepath.Join(dir, "result.json"), receipt); err != nil {
		return out, err
	}
	return out, nil
}
func importState(ctx context.Context, cfg agent.AgentConfig, plan command.StateImportPlan) (receipt command.StateRestoreResult, err error) {
	dir, err := events.RestoreDirectory(cfg.StateDBPath, plan.RestoreID)
	if err != nil {
		return receipt, err
	}
	if err = events.ReadJSON(filepath.Join(dir, "result.json"), &receipt); err != nil {
		return receipt, err
	}
	if receipt.Outcome != "prepared" || receipt.DatabaseInstalled {
		return receipt, errors.New("original restore has already advanced; read status, do not replay")
	}
	var prep command.StatePreparation
	var p events.RuntimePackage
	if err = events.ReadJSON(filepath.Join(dir, "preparation.json"), &prep); err != nil {
		return receipt, err
	}
	if err = events.ReadJSON(filepath.Join(dir, "candidate.json"), &p); err != nil {
		return receipt, err
	}
	receipt.Outcome = "installing"
	receipt.Phase = "install"
	if err = events.WriteJSON(filepath.Join(dir, "result.json"), receipt); err != nil {
		return receipt, err
	}
	if err = events.InstallCoordinatedState(ctx, &p, prep, plan, &receipt); err != nil {
		receipt.Outcome = "partial"
		receipt.ErrorCode = "node.restore_install_failed"
		_ = events.WriteJSON(filepath.Join(dir, "result.json"), receipt)
		return receipt, err
	}
	if err = exec.CommandContext(ctx, "systemctl", "start", "xnode-agent.service").Run(); err != nil {
		receipt.Outcome = "partial"
		receipt.ErrorCode = "node.restore_agent_start_failed"
		_ = events.WriteJSON(filepath.Join(dir, "result.json"), receipt)
		return receipt, err
	}
	// Only read the original result. This bounded observation never imports or
	// restarts again when a command/acknowledgement is lost.
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if err = events.ReadJSON(filepath.Join(dir, "result.json"), &receipt); err != nil {
			return receipt, err
		}
		if receipt.Outcome == "complete" {
			return receipt, nil
		}
		if receipt.Outcome == "partial" {
			return receipt, errors.New("Node runtime restore failed")
		}
		time.Sleep(100 * time.Millisecond)
	}
	return receipt, errors.New("Node runtime result unknown; read original status")
}
