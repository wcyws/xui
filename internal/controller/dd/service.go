package dd

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"sync"
	"time"

	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/backup"
	"github.com/wcyws/xui/internal/controller/bootstrap"
	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/controller/tasks"
)

const TaskKind = "node.dd"

type Options struct {
	OSVersion  string            `json:"os_version"`
	TargetDisk string            `json:"target_disk"`
	Bootstrap  bootstrap.Options `json:"bootstrap"`
	Confirm    bool              `json:"confirm"`
}

type ResumeOptions struct {
	Confirm               bool `json:"confirm"`
	ContinueWithoutBackup bool `json:"continue_without_backup,omitempty"`
}

// ParseOptions uses Bootstrap's strict nested decoder with DD's own admission rules.
func ParseOptions(raw []byte) (Options, error) {
	fields, err := object(raw)
	if err != nil || len(fields) != 4 {
		return Options{}, invalidInput()
	}
	var out Options
	if !decodeField(fields, "os_version", &out.OSVersion) || !decodeField(fields, "target_disk", &out.TargetDisk) || !decodeField(fields, "confirm", &out.Confirm) || !out.Confirm {
		return Options{}, invalidInput()
	}
	nested, err := object(fields["bootstrap"])
	if err != nil || len(nested) != 2 {
		return Options{}, invalidInput()
	}
	out.Bootstrap, err = bootstrap.ParseOptions(fields["bootstrap"])
	if err != nil || out.Bootstrap.RetryOf != "" || !validOptions(out) {
		return Options{}, invalidInput()
	}
	return out, nil
}

func ParseResumeOptions(raw []byte) (ResumeOptions, error) {
	fields, err := object(raw)
	if err != nil || (len(fields) != 1 && len(fields) != 2) {
		return ResumeOptions{}, invalidInput()
	}
	var out ResumeOptions
	if !decodeField(fields, "confirm", &out.Confirm) || !out.Confirm {
		return ResumeOptions{}, invalidInput()
	}
	if _, exists := fields["continue_without_backup"]; exists {
		if !decodeField(fields, "continue_without_backup", &out.ContinueWithoutBackup) || !out.ContinueWithoutBackup {
			return ResumeOptions{}, invalidInput()
		}
	}
	for key := range fields {
		if key != "confirm" && key != "continue_without_backup" {
			return ResumeOptions{}, invalidInput()
		}
	}
	return out, nil
}

func validOptions(o Options) bool {
	validTarget := o.Confirm && (o.OSVersion == "12" || o.OSVersion == "13") &&
		strings.HasPrefix(o.TargetDisk, "/dev/") && filepath.Clean(o.TargetDisk) == o.TargetDisk &&
		!strings.ContainsAny(o.TargetDisk, "\x00\r\n\t ")
	b := o.Bootstrap
	if !validTarget || b.RetryOf != "" || b.Core.Type != catalog.Xray {
		return false
	}
	switch b.Core.Version {
	case "26.7.28", "26.9.9":
		return true
	case "26.11.9":
		return catalog.AllowsBootstrapNodeRelease(b.Core.Type, b.Core.Version, b.NodeRelease, false)
	default:
		return false
	}
}

func object(raw []byte) (map[string]json.RawMessage, error) {
	d := json.NewDecoder(bytes.NewReader(raw))
	first, err := d.Token()
	if err != nil || first != json.Delim('{') {
		return nil, invalidInput()
	}
	fields := map[string]json.RawMessage{}
	for d.More() {
		token, err := d.Token()
		if err != nil {
			return nil, err
		}
		key, ok := token.(string)
		if !ok {
			return nil, invalidInput()
		}
		if _, found := fields[key]; found {
			return nil, invalidInput()
		}
		var value json.RawMessage
		if err := d.Decode(&value); err != nil {
			return nil, err
		}
		fields[key] = value
	}
	if _, err := d.Token(); err != nil {
		return nil, err
	}
	var tail any
	if err := d.Decode(&tail); err != io.EOF {
		return nil, invalidInput()
	}
	return fields, nil
}

func decodeField(fields map[string]json.RawMessage, key string, out any) bool {
	value, exists := fields[key]
	return exists && !bytes.Equal(bytes.TrimSpace(value), []byte("null")) && json.Unmarshal(value, out) == nil
}

func invalidInput() error { return derrors.New(derrors.CodeInvalid, "invalid DD confirmation") }

// Transport is the existing authenticated manager, including exact-generation
// eviction. DD adds no dialer, credential store or host-key policy.
type Transport interface {
	bootstrap.CommandRunner
	CloseConnection(string) error
	Download(context.Context, string, string, string) (sshtransport.TransferResult, error)
}

type Step struct {
	ID          string     `json:"id"`
	Attempted   bool       `json:"attempted"`
	Completed   bool       `json:"completed"`
	Outcome     string     `json:"outcome"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

type Attempts struct {
	Capture   Step `json:"capture"`
	Freeze    Step `json:"freeze"`
	Prepare   Step `json:"prepare"`
	Reboot    Step `json:"reboot"`
	Bootstrap Step `json:"bootstrap"`
	Restore   Step `json:"restore"`
}

// BootstrapContinuation records the one explicitly admitted pre-CLI
// continuation separately from the original Bootstrap attempt and receipt.
// Its persisted presence is a fact, never permission to run after restart.
type BootstrapContinuation struct {
	PreviousTaskID string            `json:"previous_task_id"`
	Attempt        Step              `json:"attempt"`
	Result         *bootstrap.Result `json:"result,omitempty"`
}

type Target struct {
	NodeID       string `json:"node_id"`
	Endpoint     string `json:"endpoint"`
	CredentialID string `json:"credential_id"`
	OSVersion    string `json:"os_version"`
	Architecture string `json:"architecture"`
	Disk         string `json:"disk"`
	DiskID       string `json:"disk_id"`
	RootDevice   string `json:"root_device"`
	BootID       string `json:"boot_id"`
	Firmware     string `json:"firmware"`
}

type PackageSummary struct {
	SHA256        string              `json:"sha256"`
	NodeID        string              `json:"node_id"`
	Architecture  string              `json:"architecture"`
	CoreVersion   string              `json:"core_version"`
	CLIVersion    string              `json:"cli_version"`
	AgentVersion  string              `json:"agent_version"`
	RevisionID    string              `json:"revision_id"`
	Members       int                 `json:"members"`
	Services      int                 `json:"services"`
	CreatedAt     time.Time           `json:"created_at"`
	CutAt         time.Time           `json:"cut_at"`
	CoreStoppedAt time.Time           `json:"core_stopped_at"`
	Dependencies  []DependencySummary `json:"dependencies"`
}

type DependencySummary struct {
	Name   string `json:"name"`
	SHA256 string `json:"sha256"`
	Mode   uint32 `json:"mode"`
}

type ManagementSummary struct {
	PlanID         string                     `json:"plan_id"`
	NodeRelease    string                     `json:"node_release"`
	SourceCommit   string                     `json:"source_commit"`
	MetadataCommit string                     `json:"metadata_commit"`
	ReleaseID      int64                      `json:"release_id"`
	CLI            map[string]bootstrap.Asset `json:"cli"`
	Agent          map[string]bootstrap.Asset `json:"agent"`
	Core           map[string]bootstrap.Asset `json:"core"`
}

type FinalSystem struct {
	InstallationID  string `json:"installation_id"`
	NodeID          string `json:"node_id"`
	OSVersion       string `json:"os_version"`
	Architecture    string `json:"architecture"`
	Disk            string `json:"disk"`
	BootID          string `json:"boot_id"`
	InstallerCommit string `json:"installer_commit"`
}

type Verification struct {
	RequestID  string    `json:"request_id"`
	CorePID    int       `json:"core_pid"`
	CoreBootID string    `json:"core_boot_id"`
	RevisionID string    `json:"revision_id"`
	ObservedAt time.Time `json:"observed_at"`
}

// Result is the only public projection. Private plans, packages, credentials,
// Node original directories and installer streams never enter a Task.
type Result struct {
	NodeID                 string                 `json:"node_id"`
	RootTaskID             string                 `json:"root_task_id"`
	PreviousTaskID         string                 `json:"previous_task_id,omitempty"`
	InstallationID         string                 `json:"installation_id"`
	Options                Options                `json:"options"`
	Outcome                string                 `json:"outcome"`
	Phase                  string                 `json:"phase"`
	Attempts               Attempts               `json:"attempts"`
	Target                 Target                 `json:"target"`
	Installer              Reference              `json:"installer"`
	Management             ManagementSummary      `json:"management"`
	Preparation            *PreparedInstaller     `json:"preparation,omitempty"`
	EarlyPackage           *PackageSummary        `json:"early_package,omitempty"`
	FinalPackage           *PackageSummary        `json:"final_package,omitempty"`
	Freeze                 *FreezeSummary         `json:"freeze,omitempty"`
	FinalSystem            *FinalSystem           `json:"final_system,omitempty"`
	Bootstrap              *bootstrap.Result      `json:"bootstrap,omitempty"`
	BootstrapContinuation  *BootstrapContinuation `json:"bootstrap_continuation,omitempty"`
	ManagementConfirmation *BootstrapContinuation `json:"management_confirmation,omitempty"`
	Restore                *RestoreSummary        `json:"restore,omitempty"`
	Verification           *Verification          `json:"verification,omitempty"`
	WithoutBackup          bool                   `json:"continue_without_backup"`
	Continuation           string                 `json:"continuation"`
	ErrorCode              string                 `json:"error_code,omitempty"`
	MissingInterval        string                 `json:"missing_interval"`
}

type record struct {
	RootTaskID             string                    `json:"root_task_id"`
	LatestTaskID           string                    `json:"latest_task_id"`
	InstallationID         string                    `json:"installation_id"`
	Initial                bootstrap.Plan            `json:"initial_management"`
	Management             *ManagementPlan           `json:"management,omitempty"`
	EarlyPath              string                    `json:"early_path,omitempty"`
	FinalPath              string                    `json:"final_path,omitempty"`
	Trust                  nodes.SSHTrustSnapshot    `json:"trust"`
	Result                 Result                    `json:"result"`
	Bootstrap              *bootstrap.Result         `json:"bootstrap_result,omitempty"`
	BootstrapContinuation  *BootstrapContinuation    `json:"bootstrap_continuation,omitempty"`
	ManagementConfirmation *BootstrapContinuation    `json:"management_confirmation,omitempty"`
	Restore                *backup.NodeRestoreResult `json:"restore_result,omitempty"`
	PreparationAttempted   bool                      `json:"restore_preparation_attempted"`
	ImportAttempted        bool                      `json:"import_attempted"`
	Artifacts              *installerArtifacts       `json:"installer_artifacts,omitempty"`
}

type admission struct {
	plan                  *record
	resume                bool
	bootstrapContinuation bool
	confirmExisting       bool
}

type Service struct {
	directory  string
	nodes      bootstrap.NodeReader
	auth       sshtransport.ConnectionAuthResolver
	trust      nodes.SSHTrustReader
	resolver   bootstrap.ReleaseResolver
	transport  Transport
	management *bootstrap.Service
	recovery   *backup.NodeRecoveryService
	creator    *tasks.TaskCreator
	store      bootstrap.TaskStore
	dispatcher *tasks.Dispatcher
	pending    sync.Map
	active     sync.Map
}

// NewService locates private material beside the caller-owned SQLite. It owns
// no DB connection, schema, credential key, task repository or dispatcher.
func NewService(db *sql.DB, nodeReader bootstrap.NodeReader, auth sshtransport.ConnectionAuthResolver, trust nodes.SSHTrustReader, resolver bootstrap.ReleaseResolver, transport Transport, management *bootstrap.Service, recovery *backup.NodeRecoveryService, creator *tasks.TaskCreator, store bootstrap.TaskStore, dispatcher *tasks.Dispatcher) (*Service, error) {
	var sequence int
	var name, path string
	if err := db.QueryRow("PRAGMA database_list").Scan(&sequence, &name, &path); err != nil {
		return nil, err
	}
	if path == "" {
		return nil, errors.New("DD requires a file-backed Controller DB")
	}
	return &Service{directory: filepath.Dir(path), nodes: nodeReader, auth: auth, trust: trust, resolver: resolver, transport: transport, management: management, recovery: recovery, creator: creator, store: store, dispatcher: dispatcher}, nil
}

func (s *Service) recordedResolver(r *record) bootstrap.ReleaseResolver {
	return bootstrap.ResolverForRecordedRelease(s.resolver, r.Initial.Release.Tag, r.Initial.Release.ID)
}

func (s *Service) StartDD(ctx context.Context, nodeID string, options Options) (contracttask.Task, error) {
	if !validOptions(options) {
		return contracttask.Task{}, invalidInput()
	}
	if _, busy := s.active.LoadOrStore(nodeID, true); busy {
		return contracttask.Task{}, derrors.New(derrors.CodeConflict, "this Node already has an admitted DD task")
	}
	accepted := false
	defer func() {
		if !accepted {
			s.active.Delete(nodeID)
		}
	}()
	if err := s.checkNewStart(ctx, nodeID); err != nil {
		return contracttask.Task{}, err
	}
	node, trust, err := s.currentNode(ctx, nodeID, nil)
	if err != nil {
		return contracttask.Task{}, err
	}
	plan, err := bootstrap.BuildReinstallPlan(ctx, nodeID, options.Bootstrap, s.resolver)
	if err != nil {
		return contracttask.Task{}, err
	}
	target, err := s.readTarget(ctx, node, options.TargetDisk)
	if err != nil {
		return contracttask.Task{}, err
	}
	if err := s.checkInstallerCredential(ctx, node.CredentialID); err != nil {
		return contracttask.Task{}, err
	}
	id, err := newInstallationID()
	if err != nil {
		return contracttask.Task{}, err
	}
	r := &record{InstallationID: id, Initial: plan, Trust: trust, Result: Result{NodeID: nodeID, InstallationID: id, Options: options, Target: target, Installer: installerReference(), Management: ManagementSummary{PlanID: plan.ID, NodeRelease: plan.Release.Tag, SourceCommit: plan.Release.Commit, MetadataCommit: plan.Release.MetadataCommit, ReleaseID: plan.Release.ID, CLI: plan.Release.CLI, Agent: plan.Release.Agent, Core: plan.CoreAssets}, Outcome: "queued", Phase: "capture", Continuation: "explicit_confirmation_required", MissingInterval: missingInterval}}
	task, err := s.enqueue(ctx, r, false)
	accepted = err == nil
	return task, err
}

func packageSummary(plan ManagementPlan) *PackageSummary {
	m := plan.Manifest
	out := &PackageSummary{SHA256: plan.PackageSHA256, NodeID: m.NodeID, Architecture: m.Architecture, CoreVersion: m.CoreVersion, CLIVersion: m.CLIVersion, AgentVersion: m.AgentVersion, RevisionID: m.RevisionID, Members: len(m.Members), Services: len(m.Services), CreatedAt: m.CreatedAt, CutAt: m.CutAt, CoreStoppedAt: m.CoreStoppedAt, Dependencies: []DependencySummary{}}
	for _, entry := range m.Entries {
		if entry.Purpose == "dependency" {
			out.Dependencies = append(out.Dependencies, DependencySummary{Name: filepath.Base(entry.Path), SHA256: entry.SHA256, Mode: entry.Mode})
		}
	}
	return out
}

func (s *Service) HandleTask(ctx context.Context, task contracttask.Task) error {
	value, ok := s.pending.LoadAndDelete(task.ID)
	if !ok {
		return errors.Join(errors.New("original DD admission is unavailable"), s.interruptedTask(ctx, task))
	}
	a := value.(admission)
	defer s.active.Delete(a.plan.Result.NodeID)
	return s.execute(ctx, a)
}

const missingInterval = "The early backup is not the final disk-erasure cut. The final frozen package records the last collection and actual Core/Agent stop separately. Unrecorded changes between those points cannot be reconstructed. Recovery retains current central identity, Binding, B and accounting; backup-time local A, counters, cycle and reset progress may resume when newer facts are lost."
