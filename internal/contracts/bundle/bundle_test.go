package bundle

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// TestBundleRoundTrip builds a Bundle carrying the P0 Xray JSON artifact
// through the generic Core config component plus an independent
// TrafficPolicyDocument, marshals it to JSON, unmarshals it back, and asserts
// both artifacts and the manifest's core identity are recoverable.
func TestBundleRoundTrip(t *testing.T) {
	// P0 Xray JSON artifact (opaque to this package).
	xrayArtifact := json.RawMessage(`{"inbounds":[{"port":443}],"outbounds":[{"protocol":"vless"}]}`)
	// Independent TrafficPolicyDocument (opaque; does NOT rewrite any Draft).
	trafficPolicy := json.RawMessage(`{"rules":[{"match":{"inbound":"vless"},"action":"allow"}]}`)

	// Build the Bundle via NewBundle + AddComponent.
	orig := NewBundle(Manifest{
		SchemaVersion: SchemaVersionV2,
		NodeID:        "node-7",
		RevisionID:    "revision-7",
		CoreType:      "xray",
		CoreVersion:   "25.8.3",
	})
	if err := orig.AddComponent(ComponentDescriptor{
		Name:      "core-config",
		Kind:      KindCoreConfig,
		MediaType: MediaTypeCoreConfig,
		Digest:    "sha256:deadbeef",
		JSON:      xrayArtifact,
	}); err != nil {
		t.Fatalf("AddComponent(core-config): %v", err)
	}
	if err := orig.AddComponent(ComponentDescriptor{
		Name:      "traffic-policy",
		Kind:      KindTrafficPolicy,
		MediaType: MediaTypeTrafficPolicy,
		JSON:      trafficPolicy,
	}); err != nil {
		t.Fatalf("AddComponent(traffic-policy): %v", err)
	}

	// Marshal -> unmarshal round-trip.
	data, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("json.Marshal(bundle): %v", err)
	}
	var got Bundle
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("json.Unmarshal(bundle): %v", err)
	}

	// Manifest fields round-trip.
	m := got.Manifest()
	if m.SchemaVersion != SchemaVersionV2 {
		t.Errorf("SchemaVersion = %q, want %q", m.SchemaVersion, SchemaVersionV2)
	}
	if m.NodeID != "node-7" {
		t.Errorf("NodeID = %q, want %q", m.NodeID, "node-7")
	}
	if m.RevisionID != "revision-7" {
		t.Errorf("RevisionID = %q, want %q", m.RevisionID, "revision-7")
	}
	if m.CoreType != "xray" {
		t.Errorf("CoreType = %q, want %q", m.CoreType, "xray")
	}
	if m.CoreVersion != "25.8.3" {
		t.Errorf("CoreVersion = %q, want %q", m.CoreVersion, "25.8.3")
	}

	// Both opaque artifacts are recoverable and byte-for-byte equal.
	gotCore := got.CoreConfig()
	if gotCore == nil {
		t.Fatal("CoreConfig() = nil, want the Core artifact")
	}
	if !jsonEqual(gotCore, xrayArtifact) {
		t.Errorf("CoreConfig() = %s, want %s", gotCore, xrayArtifact)
	}

	gotTraffic := got.TrafficPolicy()
	if gotTraffic == nil {
		t.Fatal("TrafficPolicy() = nil, want the TrafficPolicyDocument")
	}
	if !jsonEqual(gotTraffic, trafficPolicy) {
		t.Errorf("TrafficPolicy() = %s, want %s", gotTraffic, trafficPolicy)
	}

	// Sanity: the manifest's Components list mirrors what was added.
	if len(m.Components) != 2 {
		t.Errorf("len(Manifest.Components) = %d, want 2", len(m.Components))
	}

	// The wire shape is stable JSON with the expected top-level keys.
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("unmarshal into map: %v", err)
	}
	if _, ok := raw["manifest"]; !ok {
		t.Error(`wire JSON missing top-level "manifest" key`)
	}
	if _, ok := raw["components"]; !ok {
		t.Error(`wire JSON missing top-level "components" key`)
	}
	var manifestWire map[string]json.RawMessage
	if err := json.Unmarshal(raw["manifest"], &manifestWire); err != nil {
		t.Fatalf("unmarshal manifest wire: %v", err)
	}
	if _, ok := manifestWire["core_type"]; !ok {
		t.Error(`wire manifest missing "core_type" key`)
	}
	if _, ok := manifestWire["core_version"]; !ok {
		t.Error(`wire manifest missing "core_version" key`)
	}
	if _, ok := manifestWire["revisionId"]; !ok {
		t.Error(`wire manifest missing "revisionId" key`)
	}
	if _, ok := manifestWire["slot"]; ok {
		t.Error(`wire manifest unexpectedly contains legacy "slot" key`)
	}
	if _, ok := manifestWire["switchAfterApply"]; ok {
		t.Error(`wire manifest unexpectedly contains legacy "switchAfterApply" key`)
	}
	if _, ok := manifestWire["coreType"]; ok {
		t.Error(`wire manifest unexpectedly contains legacy "coreType" key`)
	}
	if _, ok := manifestWire["coreVersion"]; ok {
		t.Error(`wire manifest unexpectedly contains legacy "coreVersion" key`)
	}
}

// jsonEqual compares two opaque JSON payloads by normalizing them through a
// generic decode, so formatting/key-order differences do not cause failures.
func jsonEqual(a, b json.RawMessage) bool {
	var xa, xb any
	if err := json.Unmarshal(a, &xa); err != nil {
		return false
	}
	if err := json.Unmarshal(b, &xb); err != nil {
		return false
	}
	return deepEqual(xa, xb)
}

// deepEqual is a small recursive equal for the generic JSON value shapes
// produced by unmarshaling into `any`.
func deepEqual(a, b any) bool {
	switch av := a.(type) {
	case map[string]any:
		bv, ok := b.(map[string]any)
		if !ok || len(av) != len(bv) {
			return false
		}
		for k, v := range av {
			if !deepEqual(v, bv[k]) {
				return false
			}
		}
		return true
	case []any:
		bv, ok := b.([]any)
		if !ok || len(av) != len(bv) {
			return false
		}
		for i := range av {
			if !deepEqual(av[i], bv[i]) {
				return false
			}
		}
		return true
	default:
		return a == b
	}
}

// TestBundleReplaceKind verifies that adding a second component of the same
// well-known Kind replaces the first, keeping the one-Core/one-Traffic
// invariant tight.
func TestBundleReplaceKind(t *testing.T) {
	b := NewBundle(Manifest{
		SchemaVersion: SchemaVersionV2,
		NodeID:        "n",
		RevisionID:    "revision-1",
		CoreType:      "xray",
		CoreVersion:   "25.8.3",
	})
	first := json.RawMessage(`{"v":1}`)
	second := json.RawMessage(`{"v":2}`)
	if err := b.AddComponent(ComponentDescriptor{Name: "core", Kind: KindCoreConfig, JSON: first}); err != nil {
		t.Fatal(err)
	}
	if err := b.AddComponent(ComponentDescriptor{Name: "core-2", Kind: KindCoreConfig, JSON: second}); err != nil {
		t.Fatal(err)
	}
	if got := b.CoreConfig(); !jsonEqual(got, second) {
		t.Errorf("CoreConfig() = %s, want %s (replacement)", got, second)
	}
	if comps := b.Components(); len(comps) != 1 {
		t.Errorf("Components() has %d entries, want 1 after replace", len(comps))
	}
}

// TestBundleAddComponentErrors verifies AddComponent rejects invalid payloads.
func TestBundleAddComponentErrors(t *testing.T) {
	b := NewBundle(Manifest{SchemaVersion: SchemaVersionV2, NodeID: "n", RevisionID: "revision-1"})
	cases := []struct {
		name string
		d    ComponentDescriptor
		want string
	}{
		{"nil payload", ComponentDescriptor{Name: "x", Kind: KindCoreConfig, JSON: nil}, "nil"},
		{"empty kind", ComponentDescriptor{Name: "x", Kind: "", JSON: json.RawMessage(`{}`)}, "empty"},
		{"invalid json", ComponentDescriptor{Name: "x", Kind: KindCoreConfig, JSON: json.RawMessage(`{not-json`)}, "not valid JSON"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := b.AddComponent(tc.d)
			if err == nil {
				t.Fatalf("AddComponent(%s) err = nil, want non-nil", tc.name)
			}
			if !contains(err.Error(), tc.want) {
				t.Errorf("AddComponent(%s) err = %q, want substring %q", tc.name, err.Error(), tc.want)
			}
		})
	}
}

// TestBundleManifestDefensiveCopy verifies Manifest() returns a copy so the
// caller cannot mutate the Bundle's internal state.
func TestBundleManifestDefensiveCopy(t *testing.T) {
	b := NewBundle(Manifest{SchemaVersion: SchemaVersionV2, NodeID: "n", RevisionID: "revision-1"})
	if err := b.AddComponent(ComponentDescriptor{Name: "core", Kind: KindCoreConfig, JSON: json.RawMessage(`{}`)}); err != nil {
		t.Fatal(err)
	}
	m1 := b.Manifest()
	m1.Components[0].Name = "tampered"
	m2 := b.Manifest()
	if got := m2.Components[0].Name; got == "tampered" {
		t.Error("Manifest() did not return a defensive copy; internal state mutated")
	}
}

// TestApplyResultAddStage verifies the AddStage helper appends and chains.
func TestApplyResultAddStage(t *testing.T) {
	r := &ApplyResult{
		NodeID:            "n",
		RevisionID:        "revision-2",
		RunningRevisionID: "",
		CoreType:          "xray",
		RuntimeState:      RuntimeStateUnknown,
		Status:            StatusRunning,
	}
	r.AddStage(StageResult{Name: StageValidate, Status: StatusSucceeded}).
		AddStage(StageResult{Name: StageRestore, Status: StatusSkipped, Detail: map[string]string{"reason": "not-required"}})

	if len(r.Stages) != 2 {
		t.Fatalf("len(Stages) = %d, want 2", len(r.Stages))
	}
	if r.Stages[0].Name != StageValidate || r.Stages[0].Status != StatusSucceeded {
		t.Errorf("stage[0] = %+v", r.Stages[0])
	}
	if r.Stages[1].Name != StageRestore || r.Stages[1].Status != StatusSkipped {
		t.Errorf("stage[1] = %+v", r.Stages[1])
	}
}

// TestApplyResultRoundTrip verifies an ApplyResult survives JSON round-trip.
func TestApplyResultRoundTrip(t *testing.T) {
	cases := []struct {
		name         string
		runtimeState RuntimeState
		runningID    string
		status       Status
		stages       []StageResult
	}{
		{
			name:         "applied",
			runtimeState: RuntimeStateApplied,
			runningID:    "revision-2",
			status:       StatusSucceeded,
			stages: []StageResult{
				{Name: StageCheckConfig, Status: StatusSucceeded},
				{Name: StageApplyConfig, Status: StatusSucceeded},
				{Name: StageReconcileLimits, Status: StatusSucceeded},
				{Name: StageRecord, Status: StatusSucceeded},
			},
		},
		{
			name:         "unchanged",
			runtimeState: RuntimeStateUnchanged,
			runningID:    "revision-1",
			status:       StatusFailed,
			stages: []StageResult{
				{Name: StageCheckConfig, Status: StatusSucceeded},
				{Name: StageApplyConfig, Status: StatusFailed, Error: "apply failed", Detail: map[string]string{"reason": "old-config-running"}},
				{Name: StageRestore, Status: StatusSkipped, Detail: map[string]string{"reason": "unchanged"}},
				{Name: StageRecord, Status: StatusFailed, Error: "apply failed"},
			},
		},
		{
			name:         "restored",
			runtimeState: RuntimeStateRestored,
			runningID:    "revision-1",
			status:       StatusFailed,
			stages: []StageResult{
				{Name: StageCheckConfig, Status: StatusSucceeded},
				{Name: StageApplyConfig, Status: StatusFailed, Error: "apply failed"},
				{Name: StageRestore, Status: StatusSucceeded, Detail: map[string]string{"running_revision_id": "revision-1"}},
				{Name: StageRecord, Status: StatusFailed, Error: "apply failed"},
			},
		},
		{
			name:         "unavailable",
			runtimeState: RuntimeStateUnavailable,
			status:       StatusFailed,
			stages: []StageResult{
				{Name: StageCheckConfig, Status: StatusFailed, Error: "core unavailable", Detail: map[string]string{"reason": "service-unavailable"}},
				{Name: StageRecord, Status: StatusFailed, Error: "core unavailable"},
			},
		},
		{
			name:         "unknown",
			runtimeState: RuntimeStateUnknown,
			status:       StatusRunning,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := &ApplyResult{
				NodeID:            "n",
				RevisionID:        "revision-2",
				RunningRevisionID: tc.runningID,
				CoreType:          "xray",
				RuntimeState:      tc.runtimeState,
				Status:            tc.status,
				Stages:            tc.stages,
			}

			data, err := json.Marshal(r)
			if err != nil {
				t.Fatal(err)
			}
			var wire map[string]json.RawMessage
			if err := json.Unmarshal(data, &wire); err != nil {
				t.Fatal(err)
			}
			if _, ok := wire["slot"]; ok {
				t.Error(`wire unexpectedly contains legacy "slot" key`)
			}
			if strings.Contains(string(data), "stage-slot") || strings.Contains(string(data), `"switch"`) {
				t.Errorf("wire contains removed stage vocabulary: %s", data)
			}

			var got ApplyResult
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if got.NodeID != r.NodeID || got.RevisionID != r.RevisionID ||
				got.RunningRevisionID != r.RunningRevisionID || got.CoreType != r.CoreType ||
				got.RuntimeState != r.RuntimeState || got.Status != r.Status {
				t.Errorf("header round-trip mismatch: %+v vs %+v", got, r)
			}
			if !reflect.DeepEqual(got.Stages, r.Stages) {
				t.Errorf("stage round-trip mismatch: %+v", got.Stages)
			}
		})
	}
}

// TestNewBundleManifestComponentsCleared verifies NewBundle does not leak any
// pre-populated Manifest.Components (the payload bytes live on the Bundle).
func TestNewBundleManifestComponentsCleared(t *testing.T) {
	pre := Manifest{
		SchemaVersion: SchemaVersionV2,
		NodeID:        "n",
		RevisionID:    "revision-1",
		Components:    []ComponentDescriptor{{Name: "stale", Kind: KindCoreConfig, JSON: json.RawMessage(`{}`)}},
	}
	b := NewBundle(pre)
	if m := b.Manifest(); len(m.Components) != 0 {
		t.Errorf("NewBundle leaked %d pre-populated components, want 0", len(m.Components))
	}
}

// contains is a tiny substring helper used by the error-message assertions.
func contains(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})())
}
