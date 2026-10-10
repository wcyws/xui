package templates

import (
	"encoding/json"
	"github.com/wcyws/xui/internal/controller/drafts"
	"testing"
)

func TestUnconfiguredNodeUsesPersistedEmptyState(t *testing.T) {
	for _, raw := range []drafts.RawPatch{{}, {Value: json.RawMessage("null")}, {Value: json.RawMessage("  null \n")}, {Value: json.RawMessage(" \n")}} {
		d := drafts.Draft{Version: 17, Document: drafts.EmptyDocument()}
		d.Document.RawPatch = raw
		if !unconfiguredNode(d) {
			t.Fatal("empty target version incorrectly rejected")
		}
	}
	for _, edit := range []func(*drafts.Draft){func(d *drafts.Draft) { d.Document.RawPatch.Present = true }, func(d *drafts.Draft) { d.Document.RawPatch.Value = json.RawMessage(`{}`) }, func(d *drafts.Draft) { d.Document.Core.APIAddress = "address" }, func(d *drafts.Draft) { d.LastAppliedRevision = "applied" }, func(d *drafts.Draft) { d.Document.Inbounds = []drafts.InboundConfig{{}} }} {
		d := drafts.Draft{Document: drafts.EmptyDocument()}
		edit(&d)
		if unconfiguredNode(d) {
			t.Fatal("configured target accepted")
		}
	}
}
