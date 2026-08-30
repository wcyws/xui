package bootstrap

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/node/install"
)

const (
	// EventBootstrapNodeState identifies the single remote Node-state operation.
	EventBootstrapNodeState = "BOOTSTRAP_NODE_STATE"
	// CodeNodeStateFailed identifies a failure after input/dependency validation.
	CodeNodeStateFailed derrors.Code = "bootstrap.node_state_failed"

	nodeStateOperation = "bootstrap.InitializeNodeState"

	nodeStateCommandPath = "/usr/local/bin/xnode"

	nodeStatePhaseInput      = "input"
	nodeStatePhaseDependency = "dependencies"
	nodeStatePhaseRun        = "run"
	nodeStatePhaseDecode     = "decode"
	nodeStatePhaseVerify     = "verify"
)

// InitializeNodeStatePlan is the private C07-F06 plan. It carries only the
// exact Controller-owned Node ID and the exact path of the already-uploaded
// agent binary on the Node.
type InitializeNodeStatePlan struct {
	NodeID      string
	AgentBinary string
}

// NodeStateInitializer runs the one C07-F06 remote init command through a
// caller-owned C05-F05 RunStream implementation.
type NodeStateInitializer struct {
	runner RunStreamRunner
}

// NewNodeStateInitializer binds the caller-owned RunStream implementation.
func NewNodeStateInitializer(runner RunStreamRunner) *NodeStateInitializer {
	return &NodeStateInitializer{runner: runner}
}

// InitializeNodeState initializes one Node's state through the existing
// xnode provider and returns its existing PM01 InitResult. The remote command
// is run exactly once; connection and remote lifecycle remain caller-owned.
func (i *NodeStateInitializer) InitializeNodeState(
	ctx context.Context,
	plan InitializeNodeStatePlan,
	sink sshtransport.StreamSink,
) (install.InitResult, error) {
	if ctx == nil {
		return install.InitResult{}, nodeStateError(
			derrors.CodeInvalid,
			"node state input is invalid",
			nodeStatePhaseInput,
			plan.NodeID,
			errors.New("context is required"),
		)
	}
	if err := ctx.Err(); err != nil {
		return install.InitResult{}, context.Cause(ctx)
	}
	if plan.NodeID == "" || strings.TrimSpace(plan.NodeID) != plan.NodeID {
		return install.InitResult{}, nodeStateError(
			derrors.CodeInvalid,
			"node state input is invalid",
			nodeStatePhaseInput,
			plan.NodeID,
			errors.New("node ID is required"),
		)
	}
	if plan.AgentBinary == "" {
		return install.InitResult{}, nodeStateError(
			derrors.CodeInvalid,
			"node state input is invalid",
			nodeStatePhaseInput,
			plan.NodeID,
			errors.New("agent binary path is required"),
		)
	}
	if sink == nil {
		return install.InitResult{}, nodeStateError(
			derrors.CodeInvalid,
			"node state input is invalid",
			nodeStatePhaseInput,
			plan.NodeID,
			errors.New("stream sink is required"),
		)
	}
	if i == nil || isNilRunStreamRunner(i.runner) {
		return install.InitResult{}, nodeStateError(
			derrors.CodeUnavailable,
			"node state operation is unavailable",
			nodeStatePhaseDependency,
			plan.NodeID,
			errors.New("RunStream dependency is required"),
		)
	}

	command := nodeStateCommand(plan)
	result, err := i.runner.RunStream(ctx, plan.NodeID, command, sink)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return install.InitResult{}, context.Cause(ctx)
	}
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return install.InitResult{}, err
		}
		return install.InitResult{}, nodeStateError(
			CodeNodeStateFailed,
			"node state initialization failed",
			nodeStatePhaseRun,
			plan.NodeID,
			err,
		)
	}
	if result.ExitCode != 0 {
		return install.InitResult{}, nodeStateError(
			CodeNodeStateFailed,
			"node state initialization failed",
			nodeStatePhaseRun,
			plan.NodeID,
			nodeStateExitError{code: result.ExitCode},
		)
	}

	var initialized install.InitResult
	if err := json.Unmarshal(result.Stdout, &initialized); err != nil {
		return install.InitResult{}, nodeStateError(
			CodeNodeStateFailed,
			"node state initialization failed",
			nodeStatePhaseDecode,
			plan.NodeID,
			err,
		)
	}
	if initialized.NodeID != plan.NodeID {
		return install.InitResult{}, nodeStateError(
			CodeNodeStateFailed,
			"node state initialization failed",
			nodeStatePhaseVerify,
			plan.NodeID,
			nodeStateNodeIDMismatch{requested: plan.NodeID, returned: initialized.NodeID},
		)
	}
	return initialized, nil
}

func nodeStateCommand(plan InitializeNodeStatePlan) string {
	return nodeStateCommandPath +
		" init --node-id " + shellSingleQuote(plan.NodeID) +
		" --agent-binary " + shellSingleQuote(plan.AgentBinary) +
		" --json"
}

func shellSingleQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}

func nodeStateError(code derrors.Code, message, phase, nodeID string, cause error) error {
	err := derrors.New(code, message).
		WithOp(nodeStateOperation).
		WithContext(
			"event", EventBootstrapNodeState,
			"phase", phase,
			"node_id", nodeID,
		)
	if cause == nil {
		return err
	}
	return err.WithWrap(nodeStateCause{cause: cause})
}

type nodeStateCause struct {
	cause error
}

func (c nodeStateCause) Error() string { return "node state operation failed" }

func (c nodeStateCause) Unwrap() error { return c.cause }

type nodeStateExitError struct {
	code int
}

func (e nodeStateExitError) Error() string { return "remote node state command failed" }

type nodeStateNodeIDMismatch struct {
	requested string
	returned  string
}

func (e nodeStateNodeIDMismatch) Error() string { return "returned Node ID does not match request" }
