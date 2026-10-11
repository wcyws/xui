package app

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"reflect"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/nodes"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
)

type invalidationListFunc func(context.Context, nodes.NodeFilter) ([]nodes.Node, error)

func (f invalidationListFunc) List(ctx context.Context, filter nodes.NodeFilter) ([]nodes.Node, error) {
	return f(ctx, filter)
}

type invalidationCloseFunc func(string) error

func (f invalidationCloseFunc) CloseConnection(id string) error { return f(id) }

func TestWireCredentialInvalidationContinuesAndUnbinds(t *testing.T) {
	lists := 0
	source := credentials.NewChangeEvents(invalidationListFunc(func(context.Context, nodes.NodeFilter) ([]nodes.Node, error) {
		lists++
		return []nodes.Node{{ID: "node-z", CredentialID: "c"}, {ID: "other", CredentialID: "else"}, {ID: "node-a", CredentialID: "c"}}, nil
	}))
	first, second := errors.New("private first cause"), errors.New("private second cause")
	var called []string
	var logs bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	unbind := WireCredentialInvalidation(source, invalidationCloseFunc(func(id string) error {
		called = append(called, id)
		if id == "node-z" {
			return first
		}
		return second
	}))
	err := source.CredentialChanged(context.Background(), "c")
	if !errors.Is(err, first) || !errors.Is(err, second) || !reflect.DeepEqual(called, []string{"node-z", "node-a"}) {
		t.Fatal("close continuation/order/causes")
	}
	if !strings.Contains(logs.String(), "phase=close_connection") || !strings.Contains(logs.String(), "node-z") || strings.Contains(logs.String(), first.Error()) {
		t.Fatal("warning identity/safety")
	}
	unbind()
	if err := source.CredentialChanged(context.Background(), "c"); err != nil || lists != 1 || len(called) != 2 {
		t.Fatal("old binding used")
	}
}

// A real SQLite commit followed by cancellation exercises the original request
// context at the List boundary. Only the transaction's post-commit cancellation
// is controlled; persistence, updater, codec and Node List are real providers.
func TestCredentialInvalidationCommittedMappingFailure(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	controller, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { closeControllerConnectionManager(controller) })
	created, err := controller.Services.CredentialCreator.CreateCredential(context.Background(), credentials.CreateCredentialInput{Name: "saved-map-failure", Type: credentials.CredentialKindPassword, Username: "secret-user", Secret: []byte("old-secret")})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	tx := invalidationCancelTx{tx: storecore.NewTransactor(db), cancel: cancel}
	repo := storecredentials.NewRepository(db, tx)
	source := credentials.NewChangeEvents(controller.nodeRepository)
	closed := 0
	WireCredentialInvalidation(source, invalidationCloseFunc(func(string) error { closed++; return nil }))
	recorder := &invalidationLogHandler{}
	old := slog.Default()
	slog.SetDefault(slog.New(recorder))
	t.Cleanup(func() { slog.SetDefault(old) })
	updatedSecret := []byte("new-secret")
	updater := credentials.NewCredentialUpdaterWithChanges(repo, deps.SecretCodec, source)
	view, err := updater.UpdateCredential(ctx, created.ID, credentials.CredentialUpdatePatch{Secret: &updatedSecret})
	if err != nil || view.ID != created.ID || closed != 0 {
		t.Fatal("committed mapping failure was reported as failed save or called close", err)
	}
	persisted, err := controller.Services.CredentialReader.GetCredential(context.Background(), created.ID)
	if err != nil || view != persisted {
		t.Fatal("actual committed view lost", err)
	}
	causeFound := false
	for _, record := range recorder.records {
		if record.Message != credentials.EventCredentialInvalidation {
			continue
		}
		phase := ""
		var cause error
		record.Attrs(func(a slog.Attr) bool {
			if a.Key == "phase" {
				phase = a.Value.String()
			}
			if a.Key == "cause" {
				cause, _ = a.Value.Any().(error)
			}
			return true
		})
		if phase == "list_nodes" && errors.Is(cause, context.Canceled) {
			causeFound = true
		}
	}
	if !causeFound {
		t.Fatal("real canceled List cause missing from warning")
	}
}

type invalidationCancelTx struct {
	tx     *storecore.Transactor
	cancel context.CancelFunc
}

func (t invalidationCancelTx) WithTx(ctx context.Context, f func(*sql.Tx) error) error {
	err := t.tx.WithTx(ctx, f)
	if err == nil {
		t.cancel()
	}
	return err
}

type invalidationLogHandler struct{ records []slog.Record }

func (h *invalidationLogHandler) Enabled(context.Context, slog.Level) bool { return true }
func (h *invalidationLogHandler) Handle(_ context.Context, r slog.Record) error {
	h.records = append(h.records, r.Clone())
	return nil
}
func (h *invalidationLogHandler) WithAttrs([]slog.Attr) slog.Handler { return h }
func (h *invalidationLogHandler) WithGroup(string) slog.Handler      { return h }
