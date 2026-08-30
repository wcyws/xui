package bootstrap

import (
	"context"
	"errors"
	"reflect"
	"strings"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/sshtransport"
)

const (
	// EventBootstrapLayout identifies the single remote layout operation.
	EventBootstrapLayout = "BOOTSTRAP_LAYOUT"
	// CodeLayoutFailed identifies a failure returned by the layout operation.
	CodeLayoutFailed derrors.Code = "bootstrap.layout_failed"

	layoutOperation = "bootstrap.InstallNodeLayout"
	layoutCommand   = "umask 022; mkdir -p -- /usr/local/bin /etc/xui /etc/xui/agent /var/lib/xui /opt/xui /run/xui /var/log/xui"

	layoutPhaseInput      = "input"
	layoutPhaseDependency = "dependencies"
	layoutPhaseRun        = "run"
)

// InstallNodeLayoutPlan is the local C07-F04 plan. NodeID is the only stable
// read-only value needed to select the persisted Node connection.
type InstallNodeLayoutPlan struct {
	NodeID string
}

// RunStreamRunner is the narrow C05-F05 seam consumed by InstallNodeLayout.
// The caller owns the connection manager and its lifecycle.
type RunStreamRunner interface {
	RunStream(context.Context, string, string, sshtransport.StreamSink) (sshtransport.CommandResult, error)
}

// LayoutInstaller runs the one C07-F04 remote layout command through a
// caller-owned C05-F05 RunStream implementation.
type LayoutInstaller struct {
	runner RunStreamRunner
}

// NewLayoutInstaller binds the caller-owned RunStream implementation.
func NewLayoutInstaller(runner RunStreamRunner) *LayoutInstaller {
	return &LayoutInstaller{runner: runner}
}

// InstallNodeLayout creates the current XUI Node layout once through one
// streamed command. Repeated calls remain idempotent because the remote
// command uses mkdir -p; no connection or remote lifecycle is owned here.
func (i *LayoutInstaller) InstallNodeLayout(ctx context.Context, plan InstallNodeLayoutPlan, sink sshtransport.StreamSink) error {
	if ctx == nil {
		return layoutError(
			derrors.CodeInvalid,
			"layout input is invalid",
			layoutPhaseInput,
			plan.NodeID,
			errors.New("context is required"),
		)
	}
	if err := ctx.Err(); err != nil {
		return context.Cause(ctx)
	}
	if plan.NodeID == "" || strings.TrimSpace(plan.NodeID) != plan.NodeID {
		return layoutError(
			derrors.CodeInvalid,
			"layout input is invalid",
			layoutPhaseInput,
			plan.NodeID,
			errors.New("node ID is required"),
		)
	}
	if sink == nil {
		return layoutError(
			derrors.CodeInvalid,
			"layout input is invalid",
			layoutPhaseInput,
			plan.NodeID,
			errors.New("stream sink is required"),
		)
	}
	if i == nil || isNilRunStreamRunner(i.runner) {
		return layoutError(
			derrors.CodeUnavailable,
			"layout operation is unavailable",
			layoutPhaseDependency,
			plan.NodeID,
			errors.New("RunStream dependency is required"),
		)
	}

	_, err := i.runner.RunStream(ctx, plan.NodeID, layoutCommand, sink)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return context.Cause(ctx)
	}
	if err == nil {
		return nil
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	return layoutError(
		CodeLayoutFailed,
		"node layout installation failed",
		layoutPhaseRun,
		plan.NodeID,
		err,
	)
}

func layoutError(code derrors.Code, message, phase, nodeID string, cause error) error {
	err := derrors.New(code, message).
		WithOp(layoutOperation).
		WithContext(
			"event", EventBootstrapLayout,
			"phase", phase,
			"node_id", nodeID,
		)
	if cause == nil {
		return err
	}
	return err.WithWrap(layoutCause{cause: cause})
}

type layoutCause struct {
	cause error
}

func (c layoutCause) Error() string { return "node layout operation failed" }

func (c layoutCause) Unwrap() error { return c.cause }

func isNilRunStreamRunner(runner RunStreamRunner) bool {
	if runner == nil {
		return true
	}
	value := reflect.ValueOf(runner)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}
