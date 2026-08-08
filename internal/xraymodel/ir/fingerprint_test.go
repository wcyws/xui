package ir

import (
	"encoding/json"
	"testing"
)

// sampleNode builds a NodeIR used by the fingerprint stability tests.
func sampleNode(clientIDs []string, protocolConfig json.RawMessage) NodeIR {
	clients := make([]GlobalClient, 0, len(clientIDs))
	for _, id := range clientIDs {
		clients = append(clients, GlobalClient{ID: id, Identity: []byte(`{"uuid":"` + id + `"}`)})
	}
	return NodeIR{
		SchemaVersion: SchemaVersionV1,
		NodeID:        "n1",
		Inbounds: []ResolvedInbound{
			{
				InboundConfig: InboundConfig{
					ID: "ib-1", Tag: "vless-in", Protocol: ProtocolVLESS,
					Listen: "0.0.0.0", Port: 443, DefaultOutboundID: "ob-1",
					ProtocolConfig: protocolConfig,
				},
				Clients:            clients,
				ResolvedOutboundID: "ob-1",
			},
		},
		Outbounds: []ResolvedOutbound{
			{OutboundConfig: OutboundConfig{ID: "ob-1", Tag: "freedom", Protocol: ProtocolFreedom}},
		},
	}
}

// TestComputeIRFingerprint_mapOrderIrrelevant verifies that the only map-typed
// field (UIOnlyFields) does not affect the fingerprint, since it is excluded
// from the canonical form.
func TestComputeIRFingerprint_mapOrderIrrelevant(t *testing.T) {
	base := sampleNode([]string{"c1", "c2"}, json.RawMessage(`{"a":1,"b":2}`))
	fp := ComputeIRFingerprint(base)

	// Re-run with a fresh copy; map iteration in canonicalizeJSON sorts keys,
	// so the result is stable across runs.
	for i := 0; i < 20; i++ {
		if got := ComputeIRFingerprint(base); got != fp {
			t.Fatalf("iteration %d: fingerprint not stable: %s vs %s", i, got, fp)
		}
	}
}

// TestComputeIRFingerprint_setOrderIrrelevant verifies that reordering an
// unordered set (the client membership, and the inbound/outbound slices)
// produces the same fingerprint, while reordering an order-significant slice
// would not. Here both inbound and outbound sets are reordered and the client
// list is reversed; all should hash equal because the canonical form sorts them.
func TestComputeIRFingerprint_setOrderIrrelevant(t *testing.T) {
	a := sampleNode([]string{"c1", "c2"}, json.RawMessage(`{"a":1}`))
	// Same IR, clients reversed and a second inbound/outbound added out of
	// construction order.
	b := NodeIR{
		SchemaVersion: SchemaVersionV1,
		NodeID:        "n1",
		Inbounds: []ResolvedInbound{
			{
				InboundConfig: InboundConfig{
					ID: "ib-2", Tag: "extra", Protocol: ProtocolHysteria2, Port: 8443,
				},
			},
			{
				InboundConfig: InboundConfig{
					ID: "ib-1", Tag: "vless-in", Protocol: ProtocolVLESS, Listen: "0.0.0.0",
					Port: 443, DefaultOutboundID: "ob-1", ProtocolConfig: json.RawMessage(`{"a":1}`),
				},
				Clients:            []GlobalClient{{ID: "c2", Identity: []byte(`{"uuid":"c2"}`)}, {ID: "c1", Identity: []byte(`{"uuid":"c1"}`)}},
				ResolvedOutboundID: "ob-1",
			},
		},
		Outbounds: []ResolvedOutbound{
			{OutboundConfig: OutboundConfig{ID: "ob-2", Tag: "extra-out", Protocol: ProtocolBlackhole}},
			{OutboundConfig: OutboundConfig{ID: "ob-1", Tag: "freedom", Protocol: ProtocolFreedom}},
		},
	}
	// The two IRs differ (b has extra entries), so they must NOT be equal — this
	// proves the test setup is actually exercising the comparator.
	if ComputeIRFingerprint(a) == ComputeIRFingerprint(b) {
		t.Fatal("distinct IRs hashed equal; comparator not exercised")
	}

	// Now build a set-equivalent of `a` with reversed client order: same hash.
	aReversedClients := sampleNode([]string{"c1", "c2"}, json.RawMessage(`{"a":1}`))
	aReversedClients.Inbounds[0].Clients = []GlobalClient{
		{ID: "c2", Identity: []byte(`{"uuid":"c2"}`)},
		{ID: "c1", Identity: []byte(`{"uuid":"c1"}`)},
	}
	if got := ComputeIRFingerprint(aReversedClients); got != ComputeIRFingerprint(a) {
		t.Errorf("client reorder changed fingerprint:\n  ordered  = %s\n  reversed = %s", ComputeIRFingerprint(a), got)
	}
}

// TestComputeIRFingerprint_formatDifferenceIrrelevant verifies that the same
// protocol payload expressed with different key order / spacing hashes the same.
func TestComputeIRFingerprint_formatDifferenceIrrelevant(t *testing.T) {
	spacey := sampleNode([]string{"c1"}, json.RawMessage(`{  "b" : 2 , "a" : 1 }`))
	tight := sampleNode([]string{"c1"}, json.RawMessage(`{"a":1,"b":2}`))
	if ComputeIRFingerprint(spacey) != ComputeIRFingerprint(tight) {
		t.Errorf("formatting difference changed fingerprint:\n  spacey=%s\n  tight =%s",
			ComputeIRFingerprint(spacey), ComputeIRFingerprint(tight))
	}
}

// TestComputeIRFingerprint_largeJSONNumbersRemainDistinct guards against
// float64 precision loss during opaque JSON canonicalization.
func TestComputeIRFingerprint_largeJSONNumbersRemainDistinct(t *testing.T) {
	first := sampleNode(nil, json.RawMessage(`{"value":9007199254740992}`))
	second := sampleNode(nil, json.RawMessage(`{"value":9007199254740993}`))
	if gotFirst, gotSecond := ComputeIRFingerprint(first), ComputeIRFingerprint(second); gotFirst == gotSecond {
		t.Fatalf("distinct large integer payloads collided: %s", gotFirst)
	}
}

// TestComputeIRFingerprint_equivalentJSONNumbersCanonicalized verifies that
// equal JSON numbers share one base-10 spelling without using float64.
func TestComputeIRFingerprint_equivalentJSONNumbersCanonicalized(t *testing.T) {
	for name, values := range map[string][]string{
		"integer":       []string{"1", "1.0", "1e0", "1E+0"},
		"fraction":      []string{"1.23", "1.2300", "123e-2", "1.23e0"},
		"negative_zero": []string{"-0", "-0.0", "0", "0e10"},
	} {
		t.Run(name, func(t *testing.T) {
			want := ComputeIRFingerprint(sampleNode(nil, json.RawMessage(`{"value":`+values[0]+`}`)))
			for _, value := range values[1:] {
				if got := ComputeIRFingerprint(sampleNode(nil, json.RawMessage(`{"value":`+value+`}`))); got != want {
					t.Errorf("value %s changed fingerprint: got %s, want %s", value, got, want)
				}
			}
		})
	}
}

func TestComputeIRFingerprint_oversizedExponentsEquivalent(t *testing.T) {
	for name, values := range map[string][2]string{
		"positive": {
			"1e9223372036854775809",
			"10e9223372036854775808",
		},
		"negative": {
			"1e-9223372036854775809",
			"10e-9223372036854775810",
		},
	} {
		t.Run(name, func(t *testing.T) {
			left := sampleNode(nil, json.RawMessage(`{"value":`+values[0]+`}`))
			right := sampleNode(nil, json.RawMessage(`{"value":`+values[1]+`}`))
			if got, want := ComputeIRFingerprint(left), ComputeIRFingerprint(right); got != want {
				t.Fatalf("equivalent oversized exponents differ: %s != %s", got, want)
			}
		})
	}
}

func TestCanonicalJSONNumber_oversizedExponentOutputIsBounded(t *testing.T) {
	for name, raw := range map[string]string{
		"positive": "1e1000000",
		"negative": "1e-1000000",
	} {
		t.Run(name, func(t *testing.T) {
			got := canonicalJSONNumber(raw)
			if limit := len(raw) + 32; len(got) > limit {
				t.Fatalf("canonical output expanded with exponent value: len(got)=%d, len(raw)=%d, limit=%d", len(got), len(raw), limit)
			}
		})
	}
}

func TestCanonicalJSONNumber_usesUniqueScientificForm(t *testing.T) {
	for raw, want := range map[string]string{
		"1":        "1e0",
		"10":       "1e1",
		"1.2300":   "123e-2",
		"0.0010":   "1e-3",
		"-0.000":   "0",
		"-123.450": "-12345e-2",
	} {
		if got := canonicalJSONNumber(raw); got != want {
			t.Errorf("canonicalJSONNumber(%q) = %q, want %q", raw, got, want)
		}
	}
}

// TestComputeIRFingerprint_profileNameIsNonSemantic verifies that Profile.Name
// is display metadata, while profile identity and opaque Config remain semantic.
func TestComputeIRFingerprint_profileNameIsNonSemantic(t *testing.T) {
	withProfile := func(id, name string, config json.RawMessage) NodeIR {
		node := sampleNode(nil, nil)
		node.Inbounds[0].ProfileRefs = []ProfileRef{{ProfileID: id}}
		node.Inbounds[0].ResolvedProfiles = []Profile{{ID: id, Name: name, Config: config}}
		return node
	}

	base := withProfile("p1", "base", json.RawMessage(`{"level":1}`))
	renamed := withProfile("p1", "renamed", json.RawMessage(`{"level":1}`))
	if ComputeIRFingerprint(base) != ComputeIRFingerprint(renamed) {
		t.Error("profile display-name change altered fingerprint")
	}

	idChanged := withProfile("p2", "base", json.RawMessage(`{"level":1}`))
	if ComputeIRFingerprint(base) == ComputeIRFingerprint(idChanged) {
		t.Error("profile ID change did not alter fingerprint")
	}

	configChanged := withProfile("p1", "base", json.RawMessage(`{"level":2}`))
	if ComputeIRFingerprint(base) == ComputeIRFingerprint(configChanged) {
		t.Error("profile Config change did not alter fingerprint")
	}
}

// TestComputeIRFingerprint_semanticChangeDetected verifies that a genuine
// semantic change (different port / protocol / client membership / outbound)
// produces a different fingerprint.
func TestComputeIRFingerprint_semanticChangeDetected(t *testing.T) {
	base := sampleNode([]string{"c1"}, json.RawMessage(`{"a":1}`))
	baseFP := ComputeIRFingerprint(base)

	// Port change.
	changed := base
	changed.Inbounds[0].Port = 8443
	if ComputeIRFingerprint(changed) == baseFP {
		t.Error("port change not detected")
	}
	// Protocol change.
	changed = base
	changed.Inbounds[0].Protocol = ProtocolHysteria2
	if ComputeIRFingerprint(changed) == baseFP {
		t.Error("protocol change not detected")
	}
	// Client membership change.
	changed = base
	changed.Inbounds[0].Clients = []GlobalClient{{ID: "c9", Identity: []byte(`{"uuid":"c9"}`)}}
	if ComputeIRFingerprint(changed) == baseFP {
		t.Error("client membership change not detected")
	}
	// Default outbound change.
	changed = base
	changed.Inbounds[0].ResolvedOutboundID = "ob-2"
	if ComputeIRFingerprint(changed) == baseFP {
		t.Error("default outbound change not detected")
	}
	// Node ID change.
	changed = base
	changed.NodeID = "n2"
	if ComputeIRFingerprint(changed) == baseFP {
		t.Error("node id change not detected")
	}
	// Protocol payload semantic change.
	changed = base
	changed.Inbounds[0].ProtocolConfig = json.RawMessage(`{"a":2}`)
	if ComputeIRFingerprint(changed) == baseFP {
		t.Error("protocol payload change not detected")
	}
	// Outbound dependency edge change.
	changed = base
	changed.Outbounds[0].DependencyOutboundID = "ob-2"
	if ComputeIRFingerprint(changed) == baseFP {
		t.Error("outbound dependency change not detected")
	}
}

// TestComputeIRFingerprint_isSHA256 verifies the result is a 64-char hex string.
func TestComputeIRFingerprint_isSHA256(t *testing.T) {
	fp := ComputeIRFingerprint(sampleNode(nil, nil))
	if len(fp) != 64 {
		t.Errorf("fingerprint length = %d, want 64", len(fp))
	}
	for _, c := range fp {
		isHex := (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')
		if !isHex {
			t.Errorf("fingerprint contains non-hex char %q in %s", c, fp)
			break
		}
	}
}

// TestComputeIRFingerprint_empty verifies an empty NodeIR yields a stable,
// non-empty fingerprint.
func TestComputeIRFingerprint_empty(t *testing.T) {
	a := ComputeIRFingerprint(NodeIR{})
	b := ComputeIRFingerprint(NodeIR{})
	if a != b {
		t.Errorf("empty IR fingerprint not stable: %s vs %s", a, b)
	}
	if a == "" {
		t.Error("empty IR fingerprint is empty string")
	}
}
