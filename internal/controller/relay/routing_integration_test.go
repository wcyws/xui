package relay_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
)

// Adapted from PM's independent public CompilePreview RED. Conditions without
// an inbound selector cannot establish that every selected-entry destination
// takes the Relay, even when the first rule's outbound is the correct Relay.
func TestRelayConditionalRuleCannotHideDirectEntry(t *testing.T) {
	for _, relayEnabled := range []bool{true, false} {
		for field, condition := range map[string]any{
			"domain": []any{"full:subset.invalid"},
			"ip":     []any{"192.0.2.0/24"},
			"port":   "443",
		} {
			name := field
			if !relayEnabled {
				name += "-ordinary"
			}
			t.Run(name, func(t *testing.T) {
				f := newRelayFixture(t)
				ctx := context.Background()
				outbound := "direct"
				if relayEnabled {
					link, err := f.service.CreateRelayLink(ctx, relayInput())
					if err != nil {
						t.Fatal(err)
					}
					outbound = link.Link.SourceOutboundID
				}
				frozen, err := f.preview.CompileFrozen(ctx, "source")
				if err != nil {
					t.Fatal(err)
				}
				var config map[string]any
				if err := json.Unmarshal(frozen.Compiled.JSON, &config); err != nil {
					t.Fatal(err)
				}
				routing := config["routing"].(map[string]any)
				routing["rules"] = []any{
					routing["rules"].([]any)[0],
					map[string]any{"type": "field", field: condition, "outboundTag": outbound},
					map[string]any{"type": "field", "inboundTag": []any{"ordinary-entry"}, "outboundTag": "direct"},
				}
				patch, err := json.Marshal(map[string]any{"routing": routing})
				if err != nil {
					t.Fatal(err)
				}
				d := f.document(t, "source")
				d.Document.RawPatch = drafts.RawPatch{Present: true, Value: patch}
				d.Version++
				if _, err := f.docs.Save(ctx, d); err != nil {
					t.Fatal(err)
				}
				artifact, err := f.preview.CompilePreview(ctx, "source")
				if !relayEnabled {
					if err != nil || len(artifact.JSON) == 0 {
						t.Fatal("ordinary advanced routing changed", err)
					}
					return
				}
				if err == nil || len(artifact.JSON) != 0 {
					t.Fatal("conditional Relay route hid later direct route")
				}
				for cause := err; cause != nil; cause = errors.Unwrap(cause) {
					if domain, ok := cause.(*derrors.DomainError); ok && domain.Code == compiler.CodeApplyRawPatch {
						for _, entry := range domain.Context {
							if entry.Key == "path" && entry.Value == "/routing/rules/1" {
								return
							}
						}
					}
				}
				t.Fatal("missing exact conditional rule error path", err)
			})
		}
	}
}
