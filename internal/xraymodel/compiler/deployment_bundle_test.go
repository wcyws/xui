package compiler_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
)

func TestBuildDeploymentBundleMapsCompiledJSONAndPolicy(t *testing.T) {
	compiledJSON := json.RawMessage(` { "log": {"loglevel":"warning"}, "inbounds": [] } `)
	policy := json.RawMessage(` { "test_marker": "custom-opaque", "opaque": [1, null] } `)

	got, err := compiler.BuildDeploymentBundle("revision-1", compiler.CompiledNode{
		NodeID:        "node-1",
		CoreType:      "xray",
		TargetVersion: "26.7.28",
		// Config is intentionally not JSON encodable: the builder must reuse JSON.
		Config: map[string]any{"unencodable": func() {}},
		JSON:   compiledJSON,
	}, policy)
	if err != nil {
		t.Fatalf("BuildDeploymentBundle() error = %v", err)
	}
	if got == nil {
		t.Fatal("BuildDeploymentBundle() returned nil Bundle")
	}

	wantManifest := bundle.Manifest{
		SchemaVersion: bundle.SchemaVersionV2,
		NodeID:        "node-1",
		RevisionID:    "revision-1",
		CoreType:      "xray",
		CoreVersion:   "26.7.28",
		Components: []bundle.ComponentDescriptor{
			{Name: "core-config", Kind: bundle.KindCoreConfig, MediaType: bundle.MediaTypeCoreConfig, JSON: compiledJSON},
			{Name: "traffic-policy", Kind: bundle.KindTrafficPolicy, MediaType: bundle.MediaTypeTrafficPolicy, JSON: policy},
		},
	}
	if manifest := got.Manifest(); !reflect.DeepEqual(manifest, wantManifest) {
		t.Fatalf("Bundle.Manifest() = %#v, want %#v", manifest, wantManifest)
	}
	if !bytes.Equal(got.CoreConfig(), compiledJSON) {
		t.Fatalf("Bundle.CoreConfig() = %s, want %s", got.CoreConfig(), compiledJSON)
	}
	if !bytes.Equal(got.TrafficPolicy(), policy) {
		t.Fatalf("Bundle.TrafficPolicy() = %s, want %s", got.TrafficPolicy(), policy)
	}
}

func TestBuildDeploymentBundleOmitsNilPolicy(t *testing.T) {
	got, err := compiler.BuildDeploymentBundle("revision-2", compiler.CompiledNode{
		NodeID:        "node-2",
		CoreType:      "xray",
		TargetVersion: "26.7.28",
		JSON:          json.RawMessage(`{}`),
	}, nil)
	if err != nil {
		t.Fatalf("BuildDeploymentBundle() error = %v", err)
	}
	if got.TrafficPolicy() != nil {
		t.Fatalf("Bundle.TrafficPolicy() = %s, want nil", got.TrafficPolicy())
	}
	if components := got.Components(); len(components) != 1 || components[0].Kind != bundle.KindCoreConfig {
		t.Fatalf("Bundle.Components() = %#v, want only core-config", components)
	}
}

func TestBuildDeploymentBundleRejectsInvalidJSONWithoutPartialBundle(t *testing.T) {
	cases := []struct {
		name   string
		config json.RawMessage
		policy json.RawMessage
		want   string
	}{
		{name: "compiled config", config: json.RawMessage(`{"inbounds":`), want: "core-config"},
		{name: "traffic policy", config: json.RawMessage(`{}`), policy: json.RawMessage(`{"test_marker":`), want: "traffic-policy"},
		{name: "empty traffic policy", config: json.RawMessage(`{}`), policy: json.RawMessage{}, want: "traffic-policy"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := compiler.BuildDeploymentBundle("revision-invalid", compiler.CompiledNode{
				NodeID:        "node-invalid",
				CoreType:      "xray",
				TargetVersion: "26.7.28",
				JSON:          tc.config,
			}, tc.policy)
			if got != nil {
				t.Fatalf("BuildDeploymentBundle() Bundle = %#v, want nil", got)
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("BuildDeploymentBundle() error = %v, want %q cause", err, tc.want)
			}
			if errors.Unwrap(err) == nil {
				t.Fatalf("BuildDeploymentBundle() error = %v, want wrapped AddComponent cause", err)
			}
		})
	}
}
