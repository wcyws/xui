package backup

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/tasks"
	"github.com/wcyws/xui/internal/controller/telemetry"
	"github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/node/events"
)

const NodeRestoreTaskKind = "node.restore"

type NodeRestorePreview struct {
	Manifest                  events.RuntimeManifest `json:"manifest"`
	PackageSHA256             string                 `json:"package_sha256"`
	TargetNodeID              string                 `json:"target_node_id"`
	Compatible                bool                   `json:"compatible"`
	MembersVerified           int                    `json:"members_verified"`
	MissingIntervalDisclosure string                 `json:"missing_interval_disclosure"`
}
type nodeUpload struct {
	directory, path, remotePath string
	pack                        *events.RuntimePackage
	preview                     NodeRestorePreview
}

func (u *nodeUpload) cleanup() error { return os.RemoveAll(u.directory) }

type ServicePackageVerifier interface {
	VerifyPackageServices(context.Context, string, []events.PackageServiceMember) error
}

type NodeRecoveryService struct {
	services    ServicePackageVerifier
	db          *sql.DB
	directory   string
	nodes       *storenodes.Repository
	clients     *storeclients.Repository
	ssh         *sshtransport.ConnectionManager
	poller      *telemetry.NodeSnapshotPoller
	ledger      *storetraffic.ContributionRepository
	eligibility *traffic.ClientEligibilityService
	creator     *tasks.TaskCreator
	store       *storetasks.Repository
	dispatcher  *tasks.Dispatcher
	admission   sync.Map
}

func NewNodeRecoveryService(db *sql.DB, nodes *storenodes.Repository, clients *storeclients.Repository, ssh *sshtransport.ConnectionManager, poller *telemetry.NodeSnapshotPoller, eligibility *traffic.ClientEligibilityService, creator *tasks.TaskCreator, store *storetasks.Repository, dispatcher *tasks.Dispatcher, services ...ServicePackageVerifier) *NodeRecoveryService {
	var seq int
	var name, path string
	_ = db.QueryRow(`PRAGMA database_list`).Scan(&seq, &name, &path)
	directory := filepath.Dir(path)
	var verifier ServicePackageVerifier
	if len(services) != 0 {
		verifier = services[0]
	}
	return &NodeRecoveryService{services: verifier, db: db, directory: directory, nodes: nodes, clients: clients, ssh: ssh, poller: poller, ledger: storetraffic.NewContributionRepository(db), eligibility: eligibility, creator: creator, store: store, dispatcher: dispatcher}
}
func (s *NodeRecoveryService) BackupNode(ctx context.Context, id string) (artifact Artifact, err error) {
	if _, err = s.nodes.Get(ctx, id); err != nil {
		return artifact, err
	}
	var exported command.StateExportResult
	defer func() {
		err = errors.Join(err, s.cleanupNodeArtifact(ctx, id, exported.Path))
		if err != nil && artifact.Path != "" {
			err = errors.Join(err, os.RemoveAll(filepath.Dir(artifact.Path)))
			artifact = Artifact{}
		}
	}()
	err = s.poller.WithRecovery(ctx, func() error {
		if err := s.run(ctx, id, "xnode state export --json", &exported); err != nil {
			return err
		}
		dir, err := os.MkdirTemp(s.directory, "node-backup-")
		if err != nil {
			return err
		}
		path := filepath.Join(dir, "node-state.tar.gz")
		if _, err := s.ssh.Download(ctx, id, exported.Path, path); err != nil {
			return errors.Join(err, os.RemoveAll(dir))
		}
		artifact = Artifact{Path: path, Filename: "node-state-" + exported.CreatedAt.Format("20060102T150405Z") + ".tar.gz", MediaType: "application/gzip"}
		return nil
	})
	return artifact, err
}

// NodeFreezeResult is the private CLI receipt consumed by DD. Path is only a
// private SSH download source; it must not be copied into an HTTP Task result.
type NodeFreezeResult struct {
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

// FreezeNode is called only by a freshly admitted DD execution. It uses the
// existing pollMu once and never enqueues or waits for a child Task. The exact
// uploaded early package and CLI request/capture originals survive failure.
func (s *NodeRecoveryService) FreezeNode(ctx context.Context, nodeID, operationID, sourceFile string, save func(NodeFreezeResult) error) (result NodeFreezeResult, err error) {
	err = s.poller.WithRecovery(ctx, func() (err error) {
		input, err := os.Open(sourceFile)
		if err != nil {
			return err
		}
		u, stageErr := s.stageNode(ctx, nodeID, input)
		err = errors.Join(stageErr, input.Close())
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, u.cleanup()) }() // retain the remote original for this attempt
		result = NodeFreezeResult{OperationID: operationID, NodeID: nodeID, SourcePackageSHA256: u.preview.PackageSHA256, Phase: "capture", Outcome: "unknown"}
		if err = save(result); err != nil {
			return err
		}
		cmd := "xnode state dd-freeze --json --id " + nodeShellQuote(operationID) + " --file " + nodeShellQuote(u.remotePath)
		var receipt NodeFreezeResult
		runErr := s.run(ctx, nodeID, cmd, &receipt)
		if runErr != nil {
			// The freeze request may have completed. Observe that same ID once;
			// neither a lost reply nor an unavailable receipt permits a replay.
			read, readErr := s.ReadNodeFreeze(ctx, nodeID, operationID, result.SourcePackageSHA256)
			if readErr != nil {
				return errors.Join(runErr, readErr)
			}
			receipt = read
		}
		if receipt.OperationID != operationID || receipt.NodeID != nodeID || receipt.SourcePackageSHA256 != result.SourcePackageSHA256 {
			return errors.New("DD freeze receipt association differs")
		}
		result = receipt
		if err = save(result); err != nil {
			return err
		}
		return result.ValidateFrozen()
	})
	return result, err
}

// ReadNodeFreeze only reads the exact original CLI receipt; no export, prepare,
// writer, cleanup, service action or import is reachable through this method.
func (s *NodeRecoveryService) ReadNodeFreeze(ctx context.Context, nodeID, operationID, sourceSHA256 string) (result NodeFreezeResult, err error) {
	err = s.run(ctx, nodeID, "xnode state dd-freeze-status --json --id "+nodeShellQuote(operationID), &result)
	if err != nil {
		return result, err
	}
	if result.OperationID != operationID || result.NodeID != nodeID || result.SourcePackageSHA256 != sourceSHA256 {
		return NodeFreezeResult{}, errors.New("DD freeze original association differs")
	}
	return result, nil
}

func (result NodeFreezeResult) ValidateFrozen() error {
	if result.Outcome != "frozen" || result.Phase != "complete" || !filepath.IsAbs(result.Path) || len(result.PackageSHA256) != 64 || result.CutAt == nil || result.CutAt.IsZero() || result.CoreStoppedAt == nil || result.CoreStoppedAt.IsZero() || !result.CertificateJobsDrained || result.AgentPIDBefore <= 0 || !result.AgentStopped || !result.HandlersDrained || !result.OwnerDrained || !result.DatabaseClosed {
		return errors.New("final complete package and original Agent stop are not confirmed")
	}
	return nil
}

// DownloadFrozenNode retrieves an already completed original archive. The DD
// caller owns its private destination and must bind the verified complete
// package to its management plan before any installer or boot step.
func (s *NodeRecoveryService) DownloadFrozenNode(ctx context.Context, result NodeFreezeResult, destination string) error {
	if err := result.ValidateFrozen(); err != nil {
		return err
	}
	f, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if _, err := s.ssh.Download(ctx, result.NodeID, result.Path, destination); err != nil {
		return err
	}
	digest, err := fileSHA256(ctx, destination)
	if err != nil {
		return err
	}
	if digest != result.PackageSHA256 {
		return errors.New("downloaded final DD package digest differs")
	}
	return nil
}
func (s *NodeRecoveryService) PreviewNodeRestore(ctx context.Context, id string, input io.Reader) (preview NodeRestorePreview, err error) {
	u, err := s.stageNode(ctx, id, input)
	if err != nil {
		return NodeRestorePreview{}, err
	}
	defer func() { err = errors.Join(err, s.cleanupNodeUpload(ctx, id, u)) }()
	return u.preview, nil
}
func (s *NodeRecoveryService) cleanupNodeArtifact(ctx context.Context, id, path string) error {
	if path == "" {
		return nil
	}
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	var result struct {
		Removed bool `json:"removed"`
	}
	if err := s.run(cleanup, id, "xnode state cleanup --json --file "+nodeShellQuote(path), &result); err != nil {
		return err
	}
	if !result.Removed {
		return errors.New("Node request artifact cleanup not confirmed")
	}
	return nil
}
func (s *NodeRecoveryService) cleanupNodeUpload(ctx context.Context, id string, u *nodeUpload) error {
	return errors.Join(s.cleanupNodeArtifact(ctx, id, u.remotePath), u.cleanup())
}
func (s *NodeRecoveryService) stageNode(ctx context.Context, id string, input io.Reader) (*nodeUpload, error) {
	if _, err := s.nodes.Get(ctx, id); err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp(s.directory, ".node-restore-")
	if err != nil {
		return nil, err
	}
	u := &nodeUpload{directory: dir, path: filepath.Join(dir, "original.tar.gz")}
	fail := func(err error) (*nodeUpload, error) {
		return nil, errors.Join(derrors.New(derrors.CodeInvalid, "Node package preflight failed").WithWrap(err), s.cleanupNodeUpload(ctx, id, u))
	}
	if err := saveUploadedFile(contextReader{ctx, input}, u.path); err != nil {
		return fail(err)
	}
	f, err := os.Open(u.path)
	if err != nil {
		return fail(err)
	}
	u.pack, err = events.StageRuntimePackage(ctx, f, dir)
	err = errors.Join(err, f.Close())
	if err != nil {
		return fail(err)
	}
	if err := events.ValidateContents(ctx, u.pack); err != nil {
		return fail(err)
	}
	if u.pack.Manifest.NodeID != id {
		return fail(errors.New("selected package Node identity differs"))
	}
	if err := s.verifyMembers(ctx, id, u.pack.Manifest.Members, u.pack.Manifest.Services); err != nil {
		return fail(err)
	}
	digest, err := fileSHA256(ctx, u.path)
	if err != nil {
		return fail(err)
	}
	var inbox struct {
		Path string `json:"path"`
	}
	if err := s.run(ctx, id, "xnode state inbox --json", &inbox); err != nil {
		return fail(err)
	}
	u.remotePath = filepath.Join(inbox.Path, "selected.tar.gz")
	if _, err := s.ssh.Upload(ctx, id, u.path, u.remotePath); err != nil {
		return fail(err)
	}
	var remote events.RuntimeManifest
	if err := s.run(ctx, id, "xnode state preview --json --file "+nodeShellQuote(u.remotePath), &remote); err != nil {
		return fail(err)
	}
	if remote.NodeID != id || remote.Format != events.NodePackageFormat {
		return fail(errors.New("Node target preview association differs"))
	}
	u.preview = NodeRestorePreview{Manifest: u.pack.Manifest, PackageSHA256: digest, TargetNodeID: id, Compatible: true, MembersVerified: len(u.pack.Manifest.Members), MissingIntervalDisclosure: "Readable current local counters, A, cycle and reset progress are preserved. If they are lost, recovery resumes the package's time-point state: later unrecorded usage, rule edits and resets cannot be reconstructed and may allow extra usage or restrict again. Current central identity, Binding, B and accounting remain. The last collection cut and Core stop are separate; no seamless wall-clock accounting is claimed. The previous instance must be stopped before replacement business starts."}
	return u, nil
}
func (s *NodeRecoveryService) verifyMembers(ctx context.Context, nodeID string, members []events.PackageMember, services ...[]events.PackageServiceMember) error {
	bindings, err := s.clients.ListBindingsByNode(ctx, nodeID)
	if err != nil {
		return err
	}
	byID := map[string]clients.NodeClientBinding{}
	for _, b := range bindings {
		byID[b.ClientID] = b
	}
	for _, m := range members {
		current, err := s.clients.Get(ctx, m.ClientID)
		if err != nil {
			return err
		}
		b, found := byID[m.ClientID]
		if !found || !b.Enabled {
			return errors.New("package member is no longer bound and enabled")
		}
		hasInbound := false
		for _, id := range b.InboundIDs {
			if id == m.InboundID {
				hasInbound = true
				break
			}
		}
		if !hasInbound {
			return errors.New("package member inbound is no longer bound")
		}
		auth := current.VLESSUUID
		if m.Protocol == "hysteria" {
			auth = current.HY2Auth
		}
		hash := sha256.Sum256([]byte(auth))
		if m.StatIdentity != current.XrayUserStatIdentity || m.AuthenticationSHA256 != hex.EncodeToString(hash[:]) {
			return errors.New("package member authentication is incompatible with current identity")
		}
		if _, err := s.eligibility.GetClientEligibility(ctx, m.ClientID, time.Now()); err != nil {
			return err
		}
	}
	if len(services) != 0 && len(services[0]) != 0 {
		if s.services == nil {
			return errors.New("current Relay service verifier is unavailable")
		}
		return s.services.VerifyPackageServices(ctx, nodeID, services[0])
	}
	return nil
}

// ValidatePackageMembers is DD's read-only current-qualification seam. It uses
// the same complete member/service checks as preview and first restoration.
func (s *NodeRecoveryService) ValidatePackageMembers(ctx context.Context, nodeID string, manifest events.RuntimeManifest) error {
	return s.verifyMembers(ctx, nodeID, manifest.Members, manifest.Services)
}
func nodeShellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'" }
func (s *NodeRecoveryService) run(ctx context.Context, nodeID, cmd string, out any) error {
	result, runErr := s.ssh.Run(ctx, nodeID, cmd, nil)
	parseErr := decodeNodeState(result.Stdout, out)
	if runErr != nil || result.ExitCode != 0 {
		return errors.Join(runErr, parseErr, errors.New("Node state command did not complete"))
	}
	return parseErr
}
func decodeNodeState(raw []byte, out any) error {
	var response command.CommandResponse
	if err := json.Unmarshal(raw, &response); err != nil {
		return err
	}
	if response.Type != command.ResponseType || response.RequestID == "" || !response.OK {
		return errors.New("Node state response failed or unassociated")
	}
	return json.Unmarshal(response.Data, out)
}
