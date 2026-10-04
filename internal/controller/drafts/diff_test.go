package drafts_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
)

type diffCompiler struct {
	frozen drafts.FrozenCompilation
	err    error
}

func (p diffCompiler) CompileFrozen(context.Context, string) (drafts.FrozenCompilation, error) {
	return p.frozen, p.err
}

type diffRevisionReader struct {
	revision drafts.NodeRevision
	err      error
}

func (p diffRevisionReader) GetRevision(context.Context, string) (drafts.NodeRevision, error) {
	return p.revision, p.err
}

func diffFrozen(raw string) drafts.FrozenCompilation {
	return drafts.FrozenCompilation{
		Draft:    drafts.Draft{NodeID: "node-diff", Version: 7, LastAppliedRevision: "revision-original", Document: drafts.EmptyDocument(), UpdatedAt: time.Date(2026, 10, 4, 0, 0, 0, 123, time.UTC)},
		Compiled: compiler.CompiledNode{NodeID: "node-diff", JSON: []byte(raw)},
	}
}
func compareFrozen(t *testing.T, before, after drafts.FrozenCompilation) drafts.DraftDiff {
	t.Helper()
	revision := drafts.NodeRevision{RevisionID: "revision-original", Frozen: before, CreatedAt: time.Date(2026, 10, 3, 0, 0, 0, 234, time.UTC)}
	got, err := drafts.NewDiffService(diffCompiler{frozen: after}, diffRevisionReader{revision: revision}).DiffAgainstApplied(context.Background(), "node-diff")
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "compared" || got.Applied.RevisionID != revision.RevisionID || got.Applied.CreatedAt != revision.CreatedAt || got.Current.UpdatedAt != after.Draft.UpdatedAt {
		t.Fatal("diff provenance differs from original inputs")
	}
	return got
}

func TestDiffJSONPrecisionPresencePointersAndPosition(t *testing.T) {
	before := diffFrozen(`{"a/b~c":{"n":9007199254740993123,"decimal":2.370},"array":[1,2,3],"gone":null,"nil":0,"same":{"z":false,"a":1}}`)
	after := diffFrozen(`{"same":{"a":1,"z":false},"nil":null,"added":null,"array":[2,1],"a/b~c":{"n":9007199254740993124,"decimal":2.37}}`)
	got := compareFrozen(t, before, after)
	want := []drafts.Change{
		{Operation: "replace", Path: "/a~1b~0c/decimal", Before: json.RawMessage("2.370"), After: json.RawMessage("2.37")},
		{Operation: "replace", Path: "/a~1b~0c/n", Before: json.RawMessage("9007199254740993123"), After: json.RawMessage("9007199254740993124")},
		{Operation: "add", Path: "/added", After: json.RawMessage("null")},
		{Operation: "replace", Path: "/array/0", Before: json.RawMessage("1"), After: json.RawMessage("2")},
		{Operation: "replace", Path: "/array/1", Before: json.RawMessage("2"), After: json.RawMessage("1")},
		{Operation: "remove", Path: "/array/2", Before: json.RawMessage("3")},
		{Operation: "remove", Path: "/gone", Before: json.RawMessage("null")},
		{Operation: "replace", Path: "/nil", Before: json.RawMessage("0"), After: json.RawMessage("null")},
	}
	if !reflect.DeepEqual(got.JSONChanges, want) || len(got.BusinessChanges) != 0 || !*got.Changed {
		t.Fatal("JSON changes lost precision, presence, order, or paths")
	}
	raw, err := json.Marshal(got.JSONChanges[2])
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"operation":"add","path":"/added","after":null}` {
		t.Fatal("absent and null were not retained on the wire")
	}
	root := compareFrozen(t, diffFrozen(`{}`), diffFrozen(`false`))
	if len(root.JSONChanges) != 1 || root.JSONChanges[0].Path != "" || string(root.JSONChanges[0].After) != "false" {
		t.Fatal("root type change is not a replacement")
	}
	appendResult := compareFrozen(t, diffFrozen(`[0]`), diffFrozen(`[0,false,null]`))
	if len(appendResult.JSONChanges) != 2 || appendResult.JSONChanges[0].Path != "/1" || appendResult.JSONChanges[1].Path != "/2" {
		t.Fatal("array additions did not retain positions")
	}
}

func TestDiffBusinessStableObjectsSourceOnlyChangesAndIgnoredMetadata(t *testing.T) {
	before, after := diffFrozen(`{"same":true}`), diffFrozen(`{ "same": true }`)
	before.Draft.Document.Inbounds = []drafts.InboundConfig{{ID: "one", Tag: "old"}, {ID: "two", Tag: "same"}, {ID: "removed"}}
	after.Draft.Document.Inbounds = []drafts.InboundConfig{{ID: "two", Tag: "same"}, {ID: "one", Tag: "new"}, {ID: "added", Port: 99}}
	before.Draft.Document.Outbounds = []drafts.OutboundConfig{{}}
	before.Draft.Document.Outbounds[0].ID = "out"
	after.Draft.Document.Outbounds = before.Draft.Document.Outbounds
	before.Bindings = []clients.NodeClientBinding{{NodeID: "node-diff", ClientID: "client", InboundIDs: []string{"one", "two"}, Enabled: true}}
	after.Bindings = []clients.NodeClientBinding{{NodeID: "node-diff", ClientID: "client", InboundIDs: []string{"two", "one"}, Enabled: false, UpdatedAt: time.Now()}}
	before.Clients = []clients.GlobalClient{{ID: "client", Name: "old"}, {ID: "other", Name: "same"}}
	after.Clients = []clients.GlobalClient{{ID: "other", Name: "same", UpdatedAt: time.Now()}, {ID: "client", Name: "new", CreatedAt: time.Now()}}
	got := compareFrozen(t, before, after)
	if !*got.Changed || len(got.JSONChanges) != 0 {
		t.Fatal("source-only changes were hidden")
	}
	seen := map[string]drafts.BusinessChange{}
	for _, change := range got.BusinessChanges {
		seen[change.Section+":"+change.ObjectID+":"+change.Path] = change
	}
	for _, key := range []string{"inbounds:one:/tag", "inbounds:added:", "inbounds:removed:", "inbounds::/order", "bindings:client:/Enabled", "bindings:client:/InboundIDs/0", "bindings:client:/InboundIDs/1", "clients:client:/Name"} {
		if _, ok := seen[key]; !ok {
			t.Fatal("missing business change", key)
		}
	}
	if len(got.BusinessChanges) != 8 {
		t.Fatal("metadata or collection read order created extra changes")
	}
	if string(seen["inbounds::/order"].Before) != `["one","two","removed"]` || string(seen["inbounds::/order"].After) != `["two","one","added"]` {
		t.Fatal("object order was lost")
	}
	// Versions, timestamps, applied ID and Client/Binding read order are not edits.
	after = before
	after.Draft.Version++
	after.Draft.UpdatedAt = time.Now()
	after.Clients = []clients.GlobalClient{before.Clients[1], before.Clients[0]}
	got = compareFrozen(t, before, after)
	if *got.Changed || len(got.BusinessChanges) != 0 || len(got.JSONChanges) != 0 {
		t.Fatal("metadata reported as configuration changes")
	}
	for _, pair := range []struct{ before, after drafts.RawPatch }{
		{drafts.RawPatch{Value: json.RawMessage("null")}, drafts.RawPatch{Present: true, Value: json.RawMessage("null")}},
		{drafts.RawPatch{Present: true, Value: json.RawMessage("null")}, drafts.RawPatch{Present: true, Value: json.RawMessage(`{"big":9007199254740993123}`)}},
	} {
		old, next := diffFrozen(`{}`), diffFrozen(`{}`)
		old.Draft.Document.RawPatch = pair.before
		next.Draft.Document.RawPatch = pair.after
		if result := compareFrozen(t, old, next); !*result.Changed || len(result.BusinessChanges) == 0 {
			t.Fatal("raw patch state change hidden")
		}
	}
}

func TestDiffStatesAndFailures(t *testing.T) {
	current := diffFrozen(`{}`)
	current.Draft.LastAppliedRevision = ""
	got, err := drafts.NewDiffService(diffCompiler{frozen: current}, diffRevisionReader{err: errors.New("must not read")}).DiffAgainstApplied(context.Background(), "node-diff")
	if err != nil || got.Status != "no_applied_revision" || got.Applied != nil || got.Changed != nil || got.BusinessChanges == nil || got.JSONChanges == nil {
		t.Fatal("no applied revision must be explicitly incomparable")
	}
	current.Draft.LastAppliedRevision = "revision-original"
	cause := errors.New("original compiler failure")
	for _, tc := range []struct {
		name     string
		compiler diffCompiler
		reader   diffRevisionReader
		want     error
	}{
		{"compiler", diffCompiler{err: cause}, diffRevisionReader{}, cause},
		{"missing", diffCompiler{frozen: current}, diffRevisionReader{err: derrors.ErrNotFound}, derrors.ErrNotFound},
		{"wrong-node", diffCompiler{frozen: current}, diffRevisionReader{revision: drafts.NodeRevision{Frozen: diffFrozen(`{}`)}}, nil},
		{"bad-json", diffCompiler{frozen: current}, diffRevisionReader{revision: drafts.NodeRevision{Frozen: diffFrozen(`{"bad":`)}}, nil},
		{"bad-projection", diffCompiler{frozen: current}, diffRevisionReader{revision: drafts.NodeRevision{Frozen: diffFrozen(`{}`)}}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "wrong-node" {
				tc.reader.revision.Frozen.Compiled.NodeID = "other"
			}
			if tc.name == "bad-projection" {
				tc.reader.revision.Frozen.Draft.Document.RawPatch.Value = json.RawMessage(`invalid`)
			}
			got, err := drafts.NewDiffService(tc.compiler, tc.reader).DiffAgainstApplied(context.Background(), "node-diff")
			if err == nil || !reflect.DeepEqual(got, drafts.DraftDiff{}) {
				t.Fatal("failure must return error and zero diff")
			}
			if tc.want != nil && !errors.Is(err, tc.want) {
				t.Fatal("original provider cause lost")
			}
			if tc.name == "wrong-node" && !errors.Is(err, derrors.ErrConflict) {
				t.Fatal("wrong history must conflict")
			}
		})
	}
}
