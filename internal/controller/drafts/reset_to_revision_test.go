package drafts

import (
	"context"
	"errors"
	"reflect"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

type restoreReader struct {
	revision NodeRevision
	err      error
	seenID   string
	seenCtx  context.Context
}

func (r *restoreReader) GetRevision(ctx context.Context, id string) (NodeRevision, error) {
	r.seenID = id
	r.seenCtx = ctx
	return r.revision, r.err
}

type restorePatcher struct {
	patch    Patch
	calls    int
	err      error
	saved    Draft
	seenNode string
}

func (p *restorePatcher) PatchDraft(_ context.Context, nodeID string, patch Patch) (Draft, error) {
	p.calls++
	p.patch = patch
	p.seenNode = nodeID
	return p.saved, p.err
}

func TestResetOnlyFourGroupsExactIDsAndOriginalErrors(t *testing.T) {
	ctx := context.WithValue(context.Background(), struct{}{}, "original-context")
	reader := &restoreReader{revision: NodeRevision{Frozen: FrozenCompilation{Draft: Draft{NodeID: " node ", Version: 77, Document: EmptyDocument()}}}}
	reader.revision.Frozen.Compiled.NodeID = " node "
	reader.revision.Frozen.Draft.Document.SchemaVersion = "historical-schema"
	patcher := &restorePatcher{saved: Draft{NodeID: " node ", Version: 3, Document: EmptyDocument()}}
	saved, err := NewResetService(reader, patcher).ResetDraftToRevision(ctx, " node ", " opaque ")
	if err != nil || !reflect.DeepEqual(saved, patcher.saved) || reader.seenID != " opaque " || reader.seenCtx != ctx || patcher.seenNode != " node " || patcher.calls != 1 {
		t.Fatal("exact IDs/context/saved result lost")
	}
	if patcher.patch.Inbounds == nil || patcher.patch.Outbounds == nil || patcher.patch.Core == nil || patcher.patch.RawPatch == nil {
		t.Fatal("all four groups must replace even empty values")
	}
	reader.revision.Frozen.Compiled.NodeID = "different"
	_, err = NewResetService(reader, patcher).ResetDraftToRevision(ctx, " node ", " opaque ")
	if !errors.Is(err, derrors.ErrConflict) || patcher.calls != 1 {
		t.Fatal("wrong node must not write")
	}
	cause := errors.New("original reader")
	reader.err = cause
	_, err = NewResetService(reader, patcher).ResetDraftToRevision(ctx, " node ", " opaque ")
	if err != cause || patcher.calls != 1 {
		t.Fatal("reader failure must remain original")
	}
	reader.err = nil
	reader.revision.Frozen.Compiled.NodeID = " node "
	patcher.err = cause
	saved, err = NewResetService(reader, patcher).ResetDraftToRevision(ctx, " node ", " opaque ")
	if err != cause || !reflect.DeepEqual(saved, Draft{}) {
		t.Fatal("save failure must return zero and original error")
	}
}
