package nodes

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
)

func TestNodeCreatorCreatesNodeOnceAndReturnsRepositoryEntity(t *testing.T) {
	ctx := context.Background()
	created := Node{
		ID:           "stored-node-id",
		Alias:        "stored-alias",
		Host:         "stored.example",
		SSHPort:      2222,
		CredentialID: "stored-credential-id",
		CreatedAt:    time.Date(2026, time.August, 13, 1, 2, 3, 4, time.UTC),
		UpdatedAt:    time.Date(2026, time.August, 13, 1, 3, 3, 4, time.UTC),
	}
	repository := &recordingNodeCreateRepository{created: created}
	generatorCalls := 0
	creator := newNodeCreator(repository, func() (string, error) {
		generatorCalls++
		return "generated-node-id", nil
	})
	input := CreateNodeInput{Alias: "requested-alias", Host: "requested.example", Port: 22, Credential: "credential-id"}

	got, err := creator.CreateNode(ctx, input)
	if err != nil {
		t.Fatalf("CreateNode() error = %v", err)
	}
	if !reflect.DeepEqual(got, created) {
		t.Fatalf("CreateNode() = %#v, want exact repository entity %#v", got, created)
	}
	if generatorCalls != 1 || repository.calls != 1 {
		t.Fatalf("generator/repository calls = %d/%d, want 1/1", generatorCalls, repository.calls)
	}
	if repository.ctx != ctx {
		t.Fatalf("repository context = %p, want exact %p", repository.ctx, ctx)
	}
	wantInput := Node{ID: "generated-node-id", Alias: input.Alias, Host: input.Host, SSHPort: input.Port, CredentialID: input.Credential}
	if !reflect.DeepEqual(repository.input, wantInput) {
		t.Fatalf("repository input = %#v, want %#v", repository.input, wantInput)
	}
}

func TestNodeCreatorLogsOnlyOpaqueSuccessContext(t *testing.T) {
	repository := &recordingNodeCreateRepository{created: Node{
		ID:           "opaque-stored-node",
		Alias:        "stored-secret-alias",
		Host:         "stored.secret.example",
		CredentialID: "opaque-credential",
	}}
	creator := newNodeCreator(repository, func() (string, error) { return "opaque-generated-node", nil })
	input := CreateNodeInput{Alias: "request-secret-alias", Host: "request.secret.example", Port: 22, Credential: "opaque-credential"}

	output := captureNodeLogs(t, func() {
		if _, err := creator.CreateNode(context.Background(), input); err != nil {
			t.Fatalf("CreateNode() error = %v", err)
		}
	})
	if !strings.Contains(output, "NODE_CREATED") || !strings.Contains(output, "opaque-stored-node") || !strings.Contains(output, "opaque-credential") {
		t.Fatalf("success log = %q, want event and opaque identifiers", output)
	}
	for _, forbidden := range []string{input.Alias, input.Host, repository.created.Alias, repository.created.Host} {
		if strings.Contains(output, forbidden) {
			t.Fatalf("success log exposed %q: %s", forbidden, output)
		}
	}
}

func TestNodeCreatorValidatesBeforeIDOrRepository(t *testing.T) {
	valid := CreateNodeInput{Alias: "alias", Host: "host.example", Port: 22, Credential: "credential"}
	tests := []struct {
		name  string
		ctx   context.Context
		input CreateNodeInput
		phase string
	}{
		{name: "nil context", ctx: nil, input: valid, phase: "context"},
		{name: "empty alias", ctx: context.Background(), input: CreateNodeInput{Host: valid.Host, Port: valid.Port, Credential: valid.Credential}, phase: "alias"},
		{name: "blank host", ctx: context.Background(), input: CreateNodeInput{Alias: valid.Alias, Host: " ", Port: valid.Port, Credential: valid.Credential}, phase: "host"},
		{name: "invalid port", ctx: context.Background(), input: CreateNodeInput{Alias: valid.Alias, Host: valid.Host, Port: 0, Credential: valid.Credential}, phase: "port"},
		{name: "empty credential", ctx: context.Background(), input: CreateNodeInput{Alias: valid.Alias, Host: valid.Host, Port: valid.Port}, phase: "credential"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			generatorCalls := 0
			repository := &recordingNodeCreateRepository{}
			creator := newNodeCreator(repository, func() (string, error) {
				generatorCalls++
				return "should-not-generate", nil
			})

			got, err := creator.CreateNode(tc.ctx, tc.input)
			assertNodeCreateError(t, err, derrors.CodeInvalid, tc.phase)
			if got != (Node{}) || generatorCalls != 0 || repository.calls != 0 {
				t.Fatalf("result/calls = %#v/%d/%d, want zero/0/0", got, generatorCalls, repository.calls)
			}
		})
	}
}

func TestNodeCreatorStopsDependenciesBeforeIDGeneration(t *testing.T) {
	input := CreateNodeInput{Alias: "alias", Host: "host.example", Port: 22, Credential: "credential"}
	t.Run("nil receiver", func(t *testing.T) {
		got, err := (*NodeCreator)(nil).CreateNode(context.Background(), input)
		assertNodeCreateError(t, err, derrors.CodeUnavailable, "dependencies")
		if got != (Node{}) {
			t.Fatalf("CreateNode() = %#v, want zero Node", got)
		}
	})
	t.Run("nil repository", func(t *testing.T) {
		generatorCalls := 0
		creator := newNodeCreator(nil, func() (string, error) {
			generatorCalls++
			return "should-not-generate", nil
		})
		got, err := creator.CreateNode(context.Background(), input)
		assertNodeCreateError(t, err, derrors.CodeUnavailable, "dependencies")
		if got != (Node{}) || generatorCalls != 0 {
			t.Fatalf("result/generator calls = %#v/%d, want zero/0", got, generatorCalls)
		}
	})
	t.Run("typed nil repository", func(t *testing.T) {
		var typedNil *recordingNodeCreateRepository
		generatorCalls := 0
		creator := newNodeCreator(typedNil, func() (string, error) {
			generatorCalls++
			return "should-not-generate", nil
		})
		got, err := creator.CreateNode(context.Background(), input)
		assertNodeCreateError(t, err, derrors.CodeUnavailable, "dependencies")
		if got != (Node{}) || generatorCalls != 0 {
			t.Fatalf("result/generator calls = %#v/%d, want zero/0", got, generatorCalls)
		}
	})
	t.Run("missing generator", func(t *testing.T) {
		repository := &recordingNodeCreateRepository{}
		creator := newNodeCreator(repository, nil)
		got, err := creator.CreateNode(context.Background(), input)
		assertNodeCreateError(t, err, derrors.CodeUnavailable, "dependencies")
		if got != (Node{}) || repository.calls != 0 {
			t.Fatalf("result/repository calls = %#v/%d, want zero/0", got, repository.calls)
		}
	})
}

func TestNodeCreatorPreservesIDAndRepositoryFailures(t *testing.T) {
	idCause := errors.New("node id generator sentinel")
	idCalls := 0
	repository := &recordingNodeCreateRepository{}
	got, err := newNodeCreator(repository, func() (string, error) {
		idCalls++
		return "", idCause
	}).CreateNode(context.Background(), validNodeCreateInput())
	if got != (Node{}) || err != idCause || idCalls != 1 || repository.calls != 0 {
		t.Fatalf("ID failure result/error/id calls/repository calls = %#v/%v/%d/%d, want zero/exact cause/1/0", got, err, idCalls, repository.calls)
	}

	repository = &recordingNodeCreateRepository{}
	got, err = newNodeCreator(repository, func() (string, error) { return " ", nil }).CreateNode(context.Background(), validNodeCreateInput())
	assertNodeCreateError(t, err, derrors.CodeInternal, "id_generation")
	if got != (Node{}) || repository.calls != 0 {
		t.Fatalf("invalid generated ID result/calls = %#v/%d, want zero/0", got, repository.calls)
	}

	repositoryCause := errors.New("node repository sentinel")
	repository = &recordingNodeCreateRepository{err: repositoryCause}
	got, err = newNodeCreator(repository, func() (string, error) { return "generated-id", nil }).CreateNode(context.Background(), validNodeCreateInput())
	if got != (Node{}) || err != repositoryCause || repository.calls != 1 {
		t.Fatalf("repository failure result/error/calls = %#v/%v/%d, want zero/exact cause/1", got, err, repository.calls)
	}

	hiddenCause := errors.New("failed to persist alias=private-alias host=private.example")
	got, err = newNodeCreator(&recordingNodeCreateRepository{err: hiddenCause}, func() (string, error) { return "generated-id", nil }).CreateNode(context.Background(), CreateNodeInput{Alias: "private-alias", Host: "private.example", Port: 22, Credential: "credential"})
	if got != (Node{}) || err == nil || !errors.Is(err, hiddenCause) {
		t.Fatalf("hidden repository failure result/error = %#v/%v, want zero and preserved cause", got, err)
	}
	if strings.Contains(err.Error(), "private-alias") || strings.Contains(err.Error(), "private.example") {
		t.Fatalf("hidden repository error exposed request fields: %v", err)
	}
}

func validNodeCreateInput() CreateNodeInput {
	return CreateNodeInput{Alias: "alias", Host: "host.example", Port: 22, Credential: "credential"}
}

func assertNodeCreateError(t *testing.T, err error, wantCode derrors.Code, wantPhase string) {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want code %q", wantCode)
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error = %v, want *DomainError", err)
	}
	if domainErr.Code != wantCode || domainErr.Op != operationCreate {
		t.Fatalf("domain error = code %q/op %q, want %q/%q", domainErr.Code, domainErr.Op, wantCode, operationCreate)
	}
	wantContext := []derrors.KeyValue{{Key: "event", Value: EventNodeCreate}, {Key: "phase", Value: wantPhase}}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("domain context = %#v, want %#v", domainErr.Context, wantContext)
	}
}

func captureNodeLogs(t *testing.T, fn func()) string {
	t.Helper()
	previous := slog.Default()
	var buffer bytes.Buffer
	slog.SetDefault(slog.New(slog.NewTextHandler(&buffer, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previous) })
	fn()
	return buffer.String()
}

type recordingNodeCreateRepository struct {
	ctx     context.Context
	input   Node
	created Node
	err     error
	calls   int
}

func (r *recordingNodeCreateRepository) Create(ctx context.Context, input Node) (Node, error) {
	r.ctx = ctx
	r.input = input
	r.calls++
	if r.err != nil {
		return Node{}, r.err
	}
	return r.created, nil
}
