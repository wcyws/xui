package deployment_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/deployment"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
)

func TestBuildCollectionBundleRejectsProviderFailuresWithoutPartialBundle(t *testing.T) {
	revision := drafts.NodeRevision{
		RevisionID: "revision-one",
		Frozen: drafts.FrozenCompilation{Compiled: compiler.CompiledNode{
			NodeID:             "node-one",
			CoreType:           "xray",
			TargetVersion:      "26.7.28",
			JSON:               json.RawMessage(`{}`),
			ClientIdentities:   []compiler.ClientIdentity{{ClientID: "client-one", CoreEmail: "stat@example.test"}},
			InboundBindings:    []compiler.InboundBinding{{InboundID: "in-one", Tag: "tag-one"}},
			OutboundIdentities: []compiler.OutboundIdentity{{OutboundID: "out-one", Tag: "out-tag"}},
		}},
	}
	quota := traffic.NodeQuotaPolicy{NodeID: "node-one", Mode: trafficpolicy.NodeUsageModeSumInOut}

	tests := []struct {
		name   string
		change func(*drafts.NodeRevision, *traffic.NodeQuotaPolicy)
		stage  string
		cause  string
	}{
		{"wrong node", func(_ *drafts.NodeRevision, q *traffic.NodeQuotaPolicy) { q.NodeID = "node-other" }, "build collection policy", "node-other"},
		{"missing mode", func(_ *drafts.NodeRevision, q *traffic.NodeQuotaPolicy) { q.Mode = "" }, "build collection policy", "node_usage_mode is required"},
		{"invalid mode", func(_ *drafts.NodeRevision, q *traffic.NodeQuotaPolicy) { q.Mode = "unknown" }, "build collection policy", "node_usage_mode \"unknown\" is unknown"},
		{"invalid map", func(r *drafts.NodeRevision, _ *traffic.NodeQuotaPolicy) {
			r.Frozen.Compiled.ClientIdentities[0].CoreEmail = ""
		}, "build collection policy", "client_identities[0]"},
		{"invalid core JSON", func(r *drafts.NodeRevision, _ *traffic.NodeQuotaPolicy) {
			r.Frozen.Compiled.JSON = json.RawMessage(`{"invalid":`)
		}, "build deployment bundle", "core-config"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := revision
			input.Frozen.Compiled.ClientIdentities = append([]compiler.ClientIdentity(nil), revision.Frozen.Compiled.ClientIdentities...)
			policy := quota
			tt.change(&input, &policy)
			beforeInput, beforePolicy := input, policy
			beforeInput.Frozen.Compiled.JSON = append([]byte(nil), input.Frozen.Compiled.JSON...)
			beforeInput.Frozen.Compiled.ClientIdentities = append([]compiler.ClientIdentity(nil), input.Frozen.Compiled.ClientIdentities...)
			beforeInput.Frozen.Compiled.InboundBindings = append([]compiler.InboundBinding(nil), input.Frozen.Compiled.InboundBindings...)
			beforeInput.Frozen.Compiled.OutboundIdentities = append([]compiler.OutboundIdentity(nil), input.Frozen.Compiled.OutboundIdentities...)
			got, err := deployment.BuildCollectionBundle(input, policy)
			if got != nil || err == nil || !strings.Contains(err.Error(), tt.stage) || !strings.Contains(err.Error(), tt.cause) {
				t.Fatalf("BuildCollectionBundle() = %v, %v; want nil and %q / %q", got, err, tt.stage, tt.cause)
			}
			if errors.Unwrap(err) == nil {
				t.Fatalf("BuildCollectionBundle() error = %v; provider cause was not wrapped", err)
			}
			if !reflect.DeepEqual(input, beforeInput) || policy != beforePolicy {
				t.Fatal("BuildCollectionBundle changed its inputs")
			}
		})
	}
}
