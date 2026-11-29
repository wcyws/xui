package systemops

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/controller/tasks"
)

const (
	RouteTuningApplyKind   = "node.network.route-tuning.apply"
	RouteTuningRestoreKind = "node.network.route-tuning.restore"
)

type RouteTuningApplyRequest struct {
	Input     RouteTuningInput `json:"input"`
	PreviewID string           `json:"preview_id"`
}

type RouteTuningRestorePlan struct {
	PreviewID       string           `json:"preview_id"`
	OriginalTaskID  string           `json:"original_task_id"`
	NodeID          string           `json:"node_id"`
	Alias           string           `json:"alias"`
	Address         string           `json:"address"`
	OriginalAddress string           `json:"original_address"`
	Settings        TuningValues     `json:"settings"`
	PersistencePath string           `json:"persistence_path"`
	OriginalFile    *RouteTuningFile `json:"original_file"`
}

type RouteTuningFile struct {
	State   string `json:"state"`
	Content []byte `json:"content_base64"`
}

type RouteTuningPersistence struct {
	Path   string           `json:"path"`
	Status string           `json:"status"`
	Before *RouteTuningFile `json:"before"`
	After  *RouteTuningFile `json:"after"`
}

type RouteTuningPayload struct {
	NodeID           string                 `json:"node_id"`
	Alias            string                 `json:"alias"`
	Address          string                 `json:"address"`
	HostKeyHash      string                 `json:"host_key_sha256"`
	OriginalTaskID   string                 `json:"original_task_id,omitempty"`
	Settings         TuningValues           `json:"settings"`
	Outcome          string                 `json:"outcome"`
	ExitCode         *int                   `json:"exit_code"`
	Before           *TuningObservation     `json:"before"`
	After            *TuningObservation     `json:"after"`
	Persistence      RouteTuningPersistence `json:"persistence"`
	Stages           []TuningStage          `json:"stages"`
	RuntimeAttempted bool                   `json:"runtime_attempted"`
	FileAttempted    bool                   `json:"file_attempted"`
	ErrorCode        string                 `json:"error_code,omitempty"`
}

type routeTaskReader interface {
	Get(context.Context, string) (contracttask.Task, error)
}

type routeConfirmedRunner interface {
	RunConfirmed(context.Context, string, domainnodes.SSHTrustSnapshot, string, []byte) (sshtransport.CommandResult, error)
}

type routeExecution struct {
	trust    domainnodes.SSHTrustSnapshot
	result   RouteTuningPayload
	original *RouteTuningPayload
	source   contracttask.Task
}

func (s *NetworkTuningService) routeDependencies() (domainnodes.SSHTrustReader, routeTaskReader, routeConfirmedRunner, error) {
	unavailable := derrors.New(derrors.CodeUnavailable, "线路调优执行服务不可用")
	if s == nil || s.creator == nil || s.dispatcher == nil {
		return nil, nil, nil, unavailable
	}
	trust, hasTrust := s.nodes.(domainnodes.SSHTrustReader)
	reader, hasReader := s.store.(routeTaskReader)
	runner, hasRunner := s.runner.(routeConfirmedRunner)
	if !hasTrust || !hasReader || !hasRunner {
		return nil, nil, nil, unavailable
	}
	return trust, reader, runner, nil
}

func routeNodeTrust(ctx context.Context, reader domainnodes.SSHTrustReader, node domainnodes.Node) (domainnodes.SSHTrustSnapshot, error) {
	trust, err := reader.ReadSSHTrust(ctx, node.ID)
	if err == nil && (!trust.Confirmed || trust.Key == "" || trust.Endpoint != domainnodes.NodeEndpoint(node) ||
		trust.TrustEndpoint != trust.Endpoint || trust.CredentialID != node.CredentialID) {
		err = derrors.New(derrors.CodeConflict, "请先在节点页面测试 SSH 并确认节点身份")
	}
	return trust, err
}

func (s *NetworkTuningService) ApplyRouteTuning(ctx context.Context, nodeID string, request RouteTuningApplyRequest) (contracttask.Task, error) {
	trustReader, _, _, err := s.routeDependencies()
	if err != nil {
		return contracttask.Task{}, err
	}
	plan, err := s.routeTuningPlan(ctx, request.Input)
	if err != nil {
		return contracttask.Task{}, err
	}
	if plan.ID != request.PreviewID {
		return contracttask.Task{}, derrors.New(derrors.CodeConflict, "线路输入或节点已变化，请重新预览")
	}
	for _, target := range plan.Targets {
		if target.NodeID == nodeID && target.Settings != nil {
			trust, err := routeNodeTrust(ctx, trustReader, plan.nodes[nodeID])
			if err != nil {
				return contracttask.Task{}, err
			}
			settings := make(TuningValues, len(target.Settings))
			for key, value := range target.Settings {
				settings[key] = &value
			}
			execution := routeExecution{trust: trust, result: newRoutePayload(plan.nodes[nodeID], trust, settings)}
			return s.enqueueRoute(ctx, RouteTuningApplyKind, execution)
		}
	}
	return contracttask.Task{}, invalidRoute("当前线路预览没有此节点的应用端点")
}

func (s *NetworkTuningService) PreviewRouteRestore(ctx context.Context, nodeID, originalID string) (RouteTuningRestorePlan, error) {
	plan, _, err := s.routeRestorePlan(ctx, nodeID, originalID)
	return plan, err
}

func (s *NetworkTuningService) RestoreRouteTuning(ctx context.Context, nodeID, originalID, previewID string) (contracttask.Task, error) {
	plan, execution, err := s.routeRestorePlan(ctx, nodeID, originalID)
	if err != nil {
		return contracttask.Task{}, err
	}
	if plan.PreviewID != previewID {
		return contracttask.Task{}, derrors.New(derrors.CodeConflict, "恢复依据或节点身份已变化，请重新核对")
	}
	return s.enqueueRoute(ctx, RouteTuningRestoreKind, execution)
}

func (s *NetworkTuningService) routeRestorePlan(ctx context.Context, nodeID, originalID string) (RouteTuningRestorePlan, routeExecution, error) {
	trustReader, reader, _, err := s.routeDependencies()
	if err != nil {
		return RouteTuningRestorePlan{}, routeExecution{}, err
	}
	t, err := reader.Get(ctx, originalID)
	if err != nil {
		return RouteTuningRestorePlan{}, routeExecution{}, err
	}
	original, ok := routeOriginal(t, nodeID)
	if !ok {
		return RouteTuningRestorePlan{}, routeExecution{}, derrors.New(derrors.CodeConflict, "此记录没有本节点线路应用的完整前态")
	}
	node, err := s.nodes.Get(ctx, nodeID)
	if err != nil {
		return RouteTuningRestorePlan{}, routeExecution{}, err
	}
	trust, err := routeNodeTrust(ctx, trustReader, node)
	if err != nil {
		return RouteTuningRestorePlan{}, routeExecution{}, err
	}
	if hashRouteHostKey(trust.Key) != original.HostKeyHash {
		return RouteTuningRestorePlan{}, routeExecution{}, derrors.New(derrors.CodeConflict, "节点 SSH 主机密钥与原应用不同，请核对原节点身份")
	}
	if err := s.checkLaterRouteTuning(ctx, nodeID, t, nil); err != nil {
		return RouteTuningRestorePlan{}, routeExecution{}, err
	}
	result := newRoutePayload(node, trust, original.Before.Values)
	result.OriginalTaskID = originalID
	plan := RouteTuningRestorePlan{
		OriginalTaskID: originalID, NodeID: nodeID, Alias: node.Alias, Address: result.Address, OriginalAddress: original.Address,
		Settings: result.Settings, OriginalFile: original.Persistence.Before, PersistencePath: RouteTuningPersistencePath,
	}
	plan.PreviewID, err = routeReviewID(struct {
		Task  contracttask.Task
		Node  domainnodes.Node
		Trust domainnodes.SSHTrustSnapshot
	}{t, node, trust})
	return plan, routeExecution{trust: trust, original: &original, result: result, source: t}, err
}

func routeOriginal(t contracttask.Task, nodeID string) (RouteTuningPayload, bool) {
	var result RouteTuningPayload
	if t.Kind != RouteTuningApplyKind || t.NodeID == nil || *t.NodeID != nodeID ||
		(t.Status != contracttask.StatusSuccess && t.Status != contracttask.StatusFailed) ||
		json.Unmarshal(t.Payload, &result) != nil {
		return result, false
	}
	valid := result.NodeID == nodeID && result.OriginalTaskID == "" && result.RuntimeAttempted && result.HostKeyHash != "" &&
		result.Persistence.Path == RouteTuningPersistencePath && routeUsableFile(result.Persistence.Before) &&
		result.Before != nil && result.Before.Complete && routeCompleteValues(result.Before.Values) && routeCompleteValues(result.Settings)
	return result, valid
}

func (s *NetworkTuningService) checkLaterRouteTuning(ctx context.Context, nodeID string, original contracttask.Task, restore *contracttask.Task) error {
	for _, kind := range []string{RouteTuningApplyKind, NetworkTuningTaskKind} {
		items, err := s.store.List(ctx, contracttask.TaskFilter{NodeID: nodeID, Kind: kind})
		if err != nil {
			return err
		}
		for _, item := range items {
			if item.ID == original.ID || item.CreatedAt.Before(original.CreatedAt) || restore != nil && item.CreatedAt.After(restore.CreatedAt) {
				continue
			}
			if routeCouldHaveWritten(item) {
				return derrors.New(derrors.CodeConflict, "该节点有后续网络调优，请先核对对应任务")
			}
		}
	}
	return nil
}

func routeCouldHaveWritten(t contracttask.Task) bool {
	if t.Status == contracttask.StatusQueued || t.Status == contracttask.StatusRunning {
		return true
	}
	if t.Kind == RouteTuningApplyKind {
		var value RouteTuningPayload
		return json.Unmarshal(t.Payload, &value) != nil || value.RuntimeAttempted
	}
	// The original preset writes only after saving Before. An interruption can
	// leave that pre-write payload as the last durable observation.
	var value TuningPayload
	return json.Unmarshal(t.Payload, &value) != nil || value.Before != nil && value.Before.Complete
}

func hashRouteHostKey(key string) string {
	hash := sha256.Sum256([]byte(key))
	return hex.EncodeToString(hash[:])
}

func newRoutePayload(node domainnodes.Node, trust domainnodes.SSHTrustSnapshot, settings TuningValues) RouteTuningPayload {
	return RouteTuningPayload{
		NodeID: node.ID, Alias: node.Alias, Address: domainnodes.NodeEndpoint(node), HostKeyHash: hashRouteHostKey(trust.Key),
		Settings: settings, Outcome: "queued", Stages: []TuningStage{},
		Persistence: RouteTuningPersistence{Path: RouteTuningPersistencePath, Status: "not_attempted"},
	}
}

func (s *NetworkTuningService) enqueueRoute(ctx context.Context, kind string, execution routeExecution) (contracttask.Task, error) {
	raw, err := json.Marshal(execution.result)
	if err != nil {
		return contracttask.Task{}, err
	}
	return s.dispatcher.Enqueue(func() (contracttask.Task, error) {
		t, err := s.creator.CreateTask(ctx, kind, &execution.result.NodeID, raw)
		if err == nil {
			s.admission.Store(t.ID, execution)
		}
		return t, err
	})
}

func (s *NetworkTuningService) HandleRouteTask(ctx context.Context, t contracttask.Task) error {
	accepted, ok := s.admission.LoadAndDelete(t.ID)
	if !ok {
		return errors.New("route tuning was not accepted by this process")
	}
	execution, ok := accepted.(routeExecution)
	if !ok || t.NodeID == nil || *t.NodeID != execution.result.NodeID ||
		execution.original == nil && t.Kind != RouteTuningApplyKind ||
		execution.original != nil && t.Kind != RouteTuningRestoreKind {
		return errors.New("route tuning does not match the accepted task")
	}
	result := &execution.result
	cause := s.executeRouteTuning(ctx, t, &execution)
	if ctx.Err() != nil {
		result.Outcome, result.ErrorCode = "unknown", "route.process_interrupted"
		cause = errors.Join(cause, context.Cause(ctx))
	}
	finalCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	_, logErr := tasks.NewFeedback(s.store).AppendLog(finalCtx, t.ID, contracttask.StreamSystem, contracttask.SourceNetworkTuning,
		"线路调优结果："+result.Outcome+"。运行值与持久文件以各自回读为准。")
	if logErr != nil {
		result.ErrorCode = "route.feedback_failed"
	}
	return errors.Join(cause, logErr, s.persistRoute(finalCtx, t.ID, result, result.Outcome))
}

func (s *NetworkTuningService) persistRoute(ctx context.Context, id string, result *RouteTuningPayload, phase string) error {
	raw, err := json.Marshal(result)
	if err != nil {
		return err
	}
	progress := 0
	if result.Outcome == "applied" || result.Outcome == "restored" {
		progress = 100
	}
	return s.store.UpdatePayload(ctx, id, raw, phase, progress)
}

func (s *NetworkTuningService) RecoverInterruptedRouteTuning(ctx context.Context) error {
	for _, kind := range []string{RouteTuningApplyKind, RouteTuningRestoreKind} {
		for _, status := range []contracttask.Status{contracttask.StatusQueued, contracttask.StatusRunning} {
			tasks, err := s.store.List(ctx, contracttask.TaskFilter{Kind: kind, Status: status})
			if err != nil {
				return err
			}
			for _, t := range tasks {
				var result RouteTuningPayload
				if err := json.Unmarshal(t.Payload, &result); err != nil {
					return err
				}
				result.Outcome, result.ErrorCode = "unknown", "route.process_interrupted"
				if err := s.persistRoute(ctx, t.ID, &result, "unknown"); err != nil {
					return err
				}
				if _, err := s.store.UpdateStatus(ctx, t.ID, contracttask.StatusFailed, "unknown", 0); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func routeMatches(current, target TuningValues) bool {
	for _, key := range routeTuningKeys {
		if !routeSameValue(current[key], target[key]) {
			return false
		}
	}
	return true
}

func routeSameValue(left, right *string) bool {
	return left != nil && right != nil && slices.Equal(strings.Fields(*left), strings.Fields(*right))
}

func routeUsableFile(file *RouteTuningFile) bool {
	return file != nil && (file.State == "absent" && len(file.Content) == 0 ||
		file.State == "owned" && (string(file.Content) == routeTuningMarker || bytes.HasPrefix(file.Content, []byte(routeTuningMarker+"\n"))))
}

func routeSameFile(a, b *RouteTuningFile) bool {
	return a != nil && b != nil && a.State == b.State && bytes.Equal(a.Content, b.Content)
}
