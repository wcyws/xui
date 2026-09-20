package drafts

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

func TestRevisionServiceCreatesOneRevisionFromTheCompleteFrozenValue(t *testing.T) {
	ctx := context.WithValue(context.Background(), revisionServiceTestKey("request"), "same-context")
	frozen := FrozenCompilation{
		Draft: Draft{NodeID: "node-1", Version: 7},
	}
	want := NodeRevision{
		RevisionID: "persisted-revision",
		Frozen:     frozen,
		CreatedAt:  time.Date(2026, 9, 20, 8, 0, 0, 0, time.UTC),
	}
	writer := &revisionServiceWriter{result: want}
	generated := 0
	service := newRevisionService(writer, func() (string, error) {
		generated++
		return "generated-revision", nil
	})

	got, err := service.CreateRevision(ctx, frozen)
	if err != nil {
		t.Fatalf("CreateRevision() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("CreateRevision() = %#v, want writer result %#v", got, want)
	}
	if generated != 1 || writer.calls != 1 {
		t.Fatalf("calls = generator:%d writer:%d, want 1/1", generated, writer.calls)
	}
	if writer.ctx != ctx {
		t.Fatal("CreateRevision() did not pass the original context")
	}
	wantInput := NodeRevision{RevisionID: "generated-revision", Frozen: frozen}
	if !reflect.DeepEqual(writer.input, wantInput) {
		t.Fatalf("writer input = %#v, want %#v", writer.input, wantInput)
	}
	if !writer.input.CreatedAt.IsZero() {
		t.Fatalf("writer input CreatedAt = %v, want zero value", writer.input.CreatedAt)
	}
}

func TestRevisionServiceReturnsGeneratorFailureWithoutWriting(t *testing.T) {
	cause := errors.New("revision ID generation failed")
	writer := &revisionServiceWriter{}
	generated := 0
	service := newRevisionService(writer, func() (string, error) {
		generated++
		return "", cause
	})

	got, err := service.CreateRevision(context.Background(), FrozenCompilation{})
	if !reflect.DeepEqual(got, NodeRevision{}) || !errors.Is(err, cause) {
		t.Fatalf("CreateRevision() = (%#v, %v), want zero result and cause", got, err)
	}
	if generated != 1 || writer.calls != 0 {
		t.Fatalf("calls = generator:%d writer:%d, want 1/0", generated, writer.calls)
	}
}

func TestRevisionServiceReturnsWriterFailureWithoutChangingCause(t *testing.T) {
	cause := errors.New("revision persistence failed")
	writer := &revisionServiceWriter{
		result: NodeRevision{
			RevisionID: "partial-revision",
			Frozen:     FrozenCompilation{Draft: Draft{NodeID: "partial-node", Version: 1}},
			CreatedAt:  time.Date(2026, 9, 20, 8, 1, 0, 0, time.UTC),
		},
		err: cause,
	}
	generated := 0
	service := newRevisionService(writer, func() (string, error) {
		generated++
		return "generated-revision", nil
	})

	got, err := service.CreateRevision(context.Background(), FrozenCompilation{})
	if !reflect.DeepEqual(got, NodeRevision{}) || err != cause {
		t.Fatalf("CreateRevision() = (%#v, %v), want zero result and exact writer error", got, err)
	}
	if generated != 1 || writer.calls != 1 {
		t.Fatalf("calls = generator:%d writer:%d, want 1/1", generated, writer.calls)
	}
}

func TestRevisionServiceRejectsUnavailableDependencies(t *testing.T) {
	got, err := NewRevisionService(nil).CreateRevision(context.Background(), FrozenCompilation{})
	if !reflect.DeepEqual(got, NodeRevision{}) {
		t.Fatalf("CreateRevision() result = %#v, want zero result", got)
	}
	if !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("CreateRevision() error = %v, want unavailable", err)
	}
}

type revisionServiceTestKey string

type revisionServiceWriter struct {
	calls  int
	ctx    context.Context
	input  NodeRevision
	result NodeRevision
	err    error
}

func (w *revisionServiceWriter) CreateRevision(ctx context.Context, input NodeRevision) (NodeRevision, error) {
	w.calls++
	w.ctx = ctx
	w.input = input
	return w.result, w.err
}
