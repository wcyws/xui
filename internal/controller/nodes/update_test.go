package nodes_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"reflect"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/nodes"
)

func TestNodeUpdaterMergesPresentFieldsAndPreservesAbsentFields(t *testing.T) {
	ctx := context.WithValue(context.Background(), struct{}{}, "caller")
	current := nodes.Node{
		ID:           "node-update-merge",
		Alias:        "current-alias",
		Host:         "current.example",
		SSHPort:      22,
		CredentialID: "current-credential",
		CreatedAt:    time.Date(2026, time.August, 1, 2, 3, 4, 0, time.UTC),
		UpdatedAt:    time.Date(2026, time.August, 1, 2, 4, 4, 0, time.UTC),
	}
	alias := "replacement-alias"
	committed := current
	committed.Alias = alias
	committed.UpdatedAt = current.UpdatedAt.Add(time.Minute)
	repository := &recordingNodeUpdaterRepository{current: current, updated: committed}
	closer := &recordingNodeConnectionCloser{}

	got, err := nodes.NewNodeUpdater(repository, closer).UpdateNode(ctx, current.ID, nodes.UpdateNodePatch{Alias: &alias})
	if err != nil {
		t.Fatalf("UpdateNode() error = %v", err)
	}
	if !reflect.DeepEqual(got, committed) {
		t.Fatalf("UpdateNode() = %#v, want %#v", got, committed)
	}
	wantInput := current
	wantInput.Alias = alias
	if !reflect.DeepEqual(repository.updateInput, wantInput) {
		t.Fatalf("repository Update input = %#v, want %#v", repository.updateInput, wantInput)
	}
	if repository.getCalls != 1 || repository.updateCalls != 1 || closer.calls != 0 {
		t.Fatalf("dependency calls = get %d, update %d, close %d; want 1, 1, 0", repository.getCalls, repository.updateCalls, closer.calls)
	}
	if repository.getContext != ctx || repository.updateContext != ctx {
		t.Fatalf("repository contexts = %p/%p, want exact %p", repository.getContext, repository.updateContext, ctx)
	}
}

func TestNodeUpdaterRejectsEmptyPatchBeforeProviders(t *testing.T) {
	repository := &recordingNodeUpdaterRepository{}
	closer := &recordingNodeConnectionCloser{}

	got, err := nodes.NewNodeUpdater(repository, closer).UpdateNode(
		context.Background(),
		"node-update-empty-patch",
		nodes.UpdateNodePatch{},
	)
	if !reflect.DeepEqual(got, nodes.Node{}) {
		t.Fatalf("UpdateNode() = %#v, want zero node", got)
	}
	if !errors.Is(err, derrors.ErrInvalid) {
		t.Fatalf("UpdateNode() error = %v, want invalid error", err)
	}
	if repository.getCalls != 0 || repository.updateCalls != 0 || closer.calls != 0 {
		t.Fatalf("dependency calls = get %d, update %d, close %d; want 0, 0, 0", repository.getCalls, repository.updateCalls, closer.calls)
	}
}

func TestNodeUpdaterDoesNotCloseForExplicitSameValues(t *testing.T) {
	current := nodes.Node{
		ID:           "node-update-same",
		Alias:        "same-alias",
		Host:         "same.example",
		SSHPort:      2222,
		CredentialID: "same-credential",
	}
	alias := current.Alias
	host := current.Host
	port := current.SSHPort
	credential := current.CredentialID
	repository := &recordingNodeUpdaterRepository{current: current, updated: current}
	closer := &recordingNodeConnectionCloser{}

	got, err := nodes.NewNodeUpdater(repository, closer).UpdateNode(context.Background(), current.ID, nodes.UpdateNodePatch{
		Alias:        &alias,
		Host:         &host,
		SSHPort:      &port,
		CredentialID: &credential,
	})
	if err != nil {
		t.Fatalf("UpdateNode() error = %v", err)
	}
	if !reflect.DeepEqual(got, current) || !reflect.DeepEqual(repository.updateInput, current) {
		t.Fatalf("same-value result/input = %#v/%#v, want %#v", got, repository.updateInput, current)
	}
	if repository.getCalls != 1 || repository.updateCalls != 1 || closer.calls != 0 {
		t.Fatalf("dependency calls = get %d, update %d, close %d; want 1, 1, 0", repository.getCalls, repository.updateCalls, closer.calls)
	}
}

func TestNodeUpdaterClosesConnectionOnceForEachChangedConnectionField(t *testing.T) {
	current := nodes.Node{
		ID:           "node-update-connection",
		Alias:        "connection-alias",
		Host:         "connection.example",
		SSHPort:      22,
		CredentialID: "connection-credential",
	}
	tests := []struct {
		name       string
		patch      func() nodes.UpdateNodePatch
		wantUpdate nodes.Node
	}{
		{
			name: "host",
			patch: func() nodes.UpdateNodePatch {
				value := "replacement.example"
				return nodes.UpdateNodePatch{Host: &value}
			},
			wantUpdate: func() nodes.Node {
				want := current
				want.Host = "replacement.example"
				return want
			}(),
		},
		{
			name: "ssh port",
			patch: func() nodes.UpdateNodePatch {
				value := 2222
				return nodes.UpdateNodePatch{SSHPort: &value}
			},
			wantUpdate: func() nodes.Node {
				want := current
				want.SSHPort = 2222
				return want
			}(),
		},
		{
			name: "credential",
			patch: func() nodes.UpdateNodePatch {
				value := "replacement-credential"
				return nodes.UpdateNodePatch{CredentialID: &value}
			},
			wantUpdate: func() nodes.Node {
				want := current
				want.CredentialID = "replacement-credential"
				return want
			}(),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repository := &recordingNodeUpdaterRepository{current: current, updated: tc.wantUpdate}
			closer := &recordingNodeConnectionCloser{}

			got, err := nodes.NewNodeUpdater(repository, closer).UpdateNode(context.Background(), current.ID, tc.patch())
			if err != nil {
				t.Fatalf("UpdateNode() error = %v", err)
			}
			if !reflect.DeepEqual(got, tc.wantUpdate) || !reflect.DeepEqual(repository.updateInput, tc.wantUpdate) {
				t.Fatalf("result/input = %#v/%#v, want %#v", got, repository.updateInput, tc.wantUpdate)
			}
			if closer.calls != 1 || closer.nodeID != current.ID {
				t.Fatalf("CloseConnection() = calls %d, node %q; want 1, %q", closer.calls, closer.nodeID, current.ID)
			}
		})
	}
}

func TestNodeUpdaterReturnsExactProviderErrorsAndStopsBeforeClose(t *testing.T) {
	current := nodes.Node{
		ID:           "node-update-errors",
		Alias:        "error-alias",
		Host:         "error.example",
		SSHPort:      22,
		CredentialID: "error-credential",
	}
	host := "replacement.example"
	patch := nodes.UpdateNodePatch{Host: &host}

	getErr := errors.New("node get provider sentinel")
	getRepository := &recordingNodeUpdaterRepository{current: current, getErr: getErr}
	getCloser := &recordingNodeConnectionCloser{}
	got, err := nodes.NewNodeUpdater(getRepository, getCloser).UpdateNode(context.Background(), current.ID, patch)
	if !reflect.DeepEqual(got, nodes.Node{}) || err != getErr {
		t.Fatalf("Get failure result/error = %#v/%v, want zero/exact %v", got, err, getErr)
	}
	if getRepository.getCalls != 1 || getRepository.updateCalls != 0 || getCloser.calls != 0 {
		t.Fatalf("Get failure calls = get %d, update %d, close %d; want 1, 0, 0", getRepository.getCalls, getRepository.updateCalls, getCloser.calls)
	}

	updateErr := errors.New("node update provider sentinel")
	updateRepository := &recordingNodeUpdaterRepository{current: current, updateErr: updateErr}
	updateCloser := &recordingNodeConnectionCloser{}
	got, err = nodes.NewNodeUpdater(updateRepository, updateCloser).UpdateNode(context.Background(), current.ID, patch)
	if !reflect.DeepEqual(got, nodes.Node{}) || err != updateErr {
		t.Fatalf("Update failure result/error = %#v/%v, want zero/exact %v", got, err, updateErr)
	}
	if updateRepository.getCalls != 1 || updateRepository.updateCalls != 1 || updateCloser.calls != 0 {
		t.Fatalf("Update failure calls = get %d, update %d, close %d; want 1, 1, 0", updateRepository.getCalls, updateRepository.updateCalls, updateCloser.calls)
	}
}

func TestNodeUpdaterReturnsPersistedNodeAndWarningWhenCloseFails(t *testing.T) {
	current := nodes.Node{
		ID:           "node-update-close-warning",
		Alias:        "warning-alias",
		Host:         "old.secret.example",
		SSHPort:      22,
		CredentialID: "old-secret-credential",
	}
	host := "new.secret.example"
	committed := current
	committed.Host = host
	committed.UpdatedAt = current.UpdatedAt.Add(time.Minute)
	closeErr := errors.New("close provider sentinel")
	repository := &recordingNodeUpdaterRepository{current: current, updated: committed}
	closer := &recordingNodeConnectionCloser{err: closeErr}

	logs := captureNodeUpdateLogs(t, func() {
		got, err := nodes.NewNodeUpdater(repository, closer).UpdateNode(context.Background(), current.ID, nodes.UpdateNodePatch{Host: &host})
		if err != nil {
			t.Fatalf("UpdateNode() error = %v, want nil after persisted close failure", err)
		}
		if !reflect.DeepEqual(got, committed) {
			t.Fatalf("UpdateNode() = %#v, want persisted %#v", got, committed)
		}
	})
	for _, want := range []string{
		"NODE_UPDATE_CONNECTION_CLOSE_FAILED",
		"op=nodes.NodeUpdater.UpdateNode",
		"phase=close_connection",
		current.ID,
		closeErr.Error(),
	} {
		if !strings.Contains(logs, want) {
			t.Fatalf("warning logs = %q, want %q", logs, want)
		}
	}
	for _, forbidden := range []string{current.Host, committed.Host, current.CredentialID, current.Alias} {
		if strings.Contains(logs, forbidden) {
			t.Fatalf("warning logs exposed %q: %s", forbidden, logs)
		}
	}
	if closer.calls != 1 || closer.nodeID != current.ID {
		t.Fatalf("CloseConnection() = calls %d, node %q; want 1, %q", closer.calls, closer.nodeID, current.ID)
	}
}

func captureNodeUpdateLogs(t *testing.T, fn func()) string {
	t.Helper()
	previous := slog.Default()
	var output bytes.Buffer
	slog.SetDefault(slog.New(slog.NewTextHandler(&output, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previous) })
	fn()
	return output.String()
}

type recordingNodeUpdaterRepository struct {
	current       nodes.Node
	updated       nodes.Node
	getErr        error
	updateErr     error
	getContext    context.Context
	updateContext context.Context
	updateInput   nodes.Node
	getCalls      int
	updateCalls   int
}

func (r *recordingNodeUpdaterRepository) Get(ctx context.Context, _ string) (nodes.Node, error) {
	r.getContext = ctx
	r.getCalls++
	if r.getErr != nil {
		return nodes.Node{}, r.getErr
	}
	return r.current, nil
}

func (r *recordingNodeUpdaterRepository) Update(ctx context.Context, input nodes.Node) (nodes.Node, error) {
	r.updateContext = ctx
	r.updateInput = input
	r.updateCalls++
	if r.updateErr != nil {
		return nodes.Node{}, r.updateErr
	}
	return r.updated, nil
}

type recordingNodeConnectionCloser struct {
	nodeID string
	calls  int
	err    error
}

func (c *recordingNodeConnectionCloser) CloseConnection(nodeID string) error {
	c.nodeID = nodeID
	c.calls++
	return c.err
}
