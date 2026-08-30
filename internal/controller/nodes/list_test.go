package nodes_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/nodes"
)

func TestNodeListReaderMapsPersistedRowsInProviderOrderAndCallsOnce(t *testing.T) {
	ctx := context.WithValue(context.Background(), nodeListContextKey("request"), "value")
	filter := nodes.NodeFilter{}
	entities := []nodes.Node{
		{
			ID:           "node-list-alpha",
			Alias:        "alpha persisted alias",
			Host:         "alpha.persisted.example",
			SSHPort:      2222,
			CredentialID: "credential-alpha",
			CreatedAt:    time.Date(2026, time.August, 31, 1, 2, 3, 4, time.UTC),
			UpdatedAt:    time.Date(2026, time.August, 31, 1, 3, 3, 4, time.UTC),
		},
		{
			ID:           "node-list-zulu",
			Alias:        "zulu persisted alias",
			Host:         "zulu.persisted.example",
			SSHPort:      22,
			CredentialID: "credential-zulu",
			CreatedAt:    time.Date(2026, time.August, 31, 2, 2, 3, 4, time.UTC),
			UpdatedAt:    time.Date(2026, time.August, 31, 2, 3, 3, 4, time.UTC),
		},
	}
	lister := &recordingNodeLister{entities: entities}

	got, err := nodes.NewNodeListReader(lister).ListNodes(ctx, filter)
	if err != nil {
		t.Fatalf("ListNodes() error = %v", err)
	}
	want := []nodes.NodeSummary{
		{
			ID:           entities[0].ID,
			Alias:        entities[0].Alias,
			Host:         entities[0].Host,
			SSHPort:      entities[0].SSHPort,
			CredentialID: entities[0].CredentialID,
			CreatedAt:    entities[0].CreatedAt,
			UpdatedAt:    entities[0].UpdatedAt,
		},
		{
			ID:           entities[1].ID,
			Alias:        entities[1].Alias,
			Host:         entities[1].Host,
			SSHPort:      entities[1].SSHPort,
			CredentialID: entities[1].CredentialID,
			CreatedAt:    entities[1].CreatedAt,
			UpdatedAt:    entities[1].UpdatedAt,
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ListNodes() = %#v, want %#v", got, want)
	}
	if got == nil {
		t.Fatal("ListNodes() returned nil summaries for non-empty provider result")
	}
	if lister.calls != 1 {
		t.Fatalf("provider calls = %d, want 1", lister.calls)
	}
	if lister.ctx != ctx {
		t.Fatalf("provider context = %p, want exact %p", lister.ctx, ctx)
	}
	if !reflect.DeepEqual(lister.filter, filter) {
		t.Fatalf("provider filter = %#v, want exact %#v", lister.filter, filter)
	}
}

func TestNodeListReaderNegativeControlRequiresDynamicProviderRows(t *testing.T) {
	suffix := t.Name()
	createdAt := time.Now().UTC()
	entities := []nodes.Node{
		{
			ID:           fmt.Sprintf("provider-only-node-%s-a", suffix),
			Alias:        fmt.Sprintf("provider-only-alias-%s-a", suffix),
			Host:         fmt.Sprintf("provider-only-a-%s.invalid", suffix),
			SSHPort:      31001,
			CredentialID: fmt.Sprintf("provider-only-credential-%s-a", suffix),
			CreatedAt:    createdAt,
			UpdatedAt:    createdAt.Add(time.Minute),
		},
		{
			ID:           fmt.Sprintf("provider-only-node-%s-b", suffix),
			Alias:        fmt.Sprintf("provider-only-alias-%s-b", suffix),
			Host:         fmt.Sprintf("provider-only-b-%s.invalid", suffix),
			SSHPort:      31002,
			CredentialID: fmt.Sprintf("provider-only-credential-%s-b", suffix),
			CreatedAt:    createdAt.Add(2 * time.Minute),
			UpdatedAt:    createdAt.Add(3 * time.Minute),
		},
	}
	ctx := context.Background()
	lister := &recordingNodeLister{entities: entities}

	got, err := nodes.NewNodeListReader(lister).ListNodes(ctx, nodes.NodeFilter{})
	if err != nil {
		t.Fatalf("ListNodes() error = %v", err)
	}
	if lister.calls != 1 || lister.ctx != ctx {
		t.Fatalf("provider calls/context = %d/%p, want 1/%p", lister.calls, lister.ctx, ctx)
	}
	if len(got) != len(entities) {
		t.Fatalf("ListNodes() length = %d, want %d", len(got), len(entities))
	}
	for i, entity := range entities {
		if got[i].ID != entity.ID || got[i].Alias != entity.Alias || got[i].Host != entity.Host || got[i].SSHPort != entity.SSHPort || got[i].CredentialID != entity.CredentialID || got[i].CreatedAt != entity.CreatedAt || got[i].UpdatedAt != entity.UpdatedAt {
			t.Fatalf("ListNodes()[%d] = %#v, want dynamic provider projection of %#v", i, got[i], entity)
		}
	}
}

func TestNodeListReaderReturnsNonNilEmptySlice(t *testing.T) {
	lister := &recordingNodeLister{}

	got, err := nodes.NewNodeListReader(lister).ListNodes(context.Background(), nodes.NodeFilter{})
	if err != nil {
		t.Fatalf("ListNodes() error = %v", err)
	}
	if got == nil {
		t.Fatal("ListNodes() returned nil empty slice")
	}
	if len(got) != 0 {
		t.Fatalf("ListNodes() length = %d, want 0", len(got))
	}
	if lister.calls != 1 {
		t.Fatalf("provider calls = %d, want 1", lister.calls)
	}
}

func TestNodeListReaderPreservesProviderErrorIdentityAndCause(t *testing.T) {
	cause := errors.New("node list provider cause")
	providerErr := derrors.New("nodes.repo_list_failed", "node repository list failed").
		WithOp("storenodes.Repository.List").
		WithWrap(cause)
	lister := &recordingNodeLister{err: providerErr}

	got, err := nodes.NewNodeListReader(lister).ListNodes(context.Background(), nodes.NodeFilter{})
	if got != nil {
		t.Fatalf("ListNodes() summaries = %#v, want nil on provider failure", got)
	}
	if err != providerErr {
		t.Fatalf("ListNodes() error = %p, want exact provider error %p", err, providerErr)
	}
	if !errors.Is(err, cause) {
		t.Fatalf("ListNodes() error = %v, want provider cause %v", err, cause)
	}
	if lister.calls != 1 {
		t.Fatalf("provider calls = %d, want 1", lister.calls)
	}
}

func TestNodeListReaderPassesCanceledContextThroughProviderChain(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	lister := &recordingNodeLister{returnContextError: true}

	got, err := nodes.NewNodeListReader(lister).ListNodes(ctx, nodes.NodeFilter{})
	if got != nil {
		t.Fatalf("ListNodes() summaries = %#v, want nil on canceled provider", got)
	}
	if err != context.Canceled {
		t.Fatalf("ListNodes() error = %p (%v), want exact provider context.Canceled %p", err, err, context.Canceled)
	}
	if lister.calls != 1 {
		t.Fatalf("provider calls = %d, want 1", lister.calls)
	}
	if lister.ctx != ctx {
		t.Fatalf("provider context = %p, want exact %p", lister.ctx, ctx)
	}
}

func TestNodeListReaderHandlesNilDependencies(t *testing.T) {
	var typedNil *recordingNodeLister
	for _, tc := range []struct {
		name   string
		reader *nodes.NodeListReader
	}{
		{name: "nil receiver", reader: nil},
		{name: "nil dependency", reader: nodes.NewNodeListReader(nil)},
		{name: "typed nil dependency", reader: nodes.NewNodeListReader(typedNil)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.reader.ListNodes(context.Background(), nodes.NodeFilter{})
			if got != nil {
				t.Fatalf("ListNodes() summaries = %#v, want nil", got)
			}
			if err == nil {
				t.Fatal("ListNodes() error = nil, want unavailable failure")
			}
			var domainErr *derrors.DomainError
			if !errors.As(err, &domainErr) {
				t.Fatalf("ListNodes() error = %T, want *DomainError", err)
			}
			if domainErr.Code != derrors.CodeUnavailable || domainErr.Op != "nodes.NodeListReader.ListNodes" {
				t.Fatalf("domain error = code %q/op %q, want %q/%q", domainErr.Code, domainErr.Op, derrors.CodeUnavailable, "nodes.NodeListReader.ListNodes")
			}
		})
	}
}

type recordingNodeLister struct {
	entities           []nodes.Node
	err                error
	returnContextError bool
	calls              int
	ctx                context.Context
	filter             nodes.NodeFilter
}

func (l *recordingNodeLister) List(ctx context.Context, filter nodes.NodeFilter) ([]nodes.Node, error) {
	if l == nil {
		panic("typed-nil lister must not be called")
	}
	l.calls++
	l.ctx = ctx
	l.filter = filter
	if l.returnContextError {
		return nil, ctx.Err()
	}
	return l.entities, l.err
}

type nodeListContextKey string
