package ir

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// TestGolden_NormalizeAndValidate is the golden/round-trip fixture required by
// the catalog ("必要时 golden/round-trip"). It freezes:
//
//   - the normalized draft produced by NormalizeDraft from a representative
//     input (testdata/normalize_input.json -> testdata/normalize_golden.json);
//   - the ValidationReport produced by ValidateGraph on a representative
//     resolved IR (testdata/validate_golden.json).
//
// If the output shape changes intentionally, run:
//
//	IR_UPDATE_GOLDEN=1 go test ./internal/xraymodel/ir -run TestGolden
//
// to regenerate the golden files, then review the diff.
func TestGolden_NormalizeAndValidate(t *testing.T) {
	update := updateGolden()

	// --- Normalize golden ----------------------------------------------------
	raw, err := os.ReadFile(filepath.Join("testdata", "normalize_input.json"))
	if err != nil {
		t.Fatalf("read input: %v", err)
	}
	var draft NodeDraft
	if err := json.Unmarshal(raw, &draft); err != nil {
		t.Fatalf("unmarshal input: %v", err)
	}
	res := NormalizeDraft(draft)
	if res.IsErr() {
		t.Fatalf("NormalizeDraft: %v", res.Err())
	}
	got := res.Value()

	goldenPath := filepath.Join("testdata", "normalize_golden.json")
	gotBytes, err := json.MarshalIndent(got, "", "  ")
	if err != nil {
		t.Fatalf("marshal normalized: %v", err)
	}
	gotBytes = append(gotBytes, '\n')

	if update {
		if err := os.WriteFile(goldenPath, gotBytes, 0o644); err != nil {
			t.Fatalf("write golden: %v", err)
		}
	} else {
		want, err := os.ReadFile(goldenPath)
		if err != nil {
			t.Fatalf("read golden (run with -update to create): %v", err)
		}
		if string(gotBytes) != string(want) {
			t.Errorf("normalize golden mismatch (-want +got):\n--- want ---\n%s\n--- got ---\n%s", want, gotBytes)
		}
	}

	// --- Validate golden -----------------------------------------------------
	// Build a resolved IR that exercises several finding types.
	resolved := ResolvedIR{
		SchemaVersion: SchemaVersionV1,
		NodeID:        "n-golden",
		Inbounds: []ResolvedInbound{
			{InboundConfig: InboundConfig{ID: "ib-1", Tag: "dup-tag", Protocol: ProtocolVLESS, Port: 443}},
			{InboundConfig: InboundConfig{ID: "ib-2", Tag: "dup-tag", Protocol: ProtocolVLESS, Port: 443}},
		},
		Outbounds: []ResolvedOutbound{
			{OutboundConfig: OutboundConfig{ID: "ob-1", Tag: "freedom", Protocol: ProtocolFreedom}},
		},
	}
	report := ValidateGraph(resolved)
	reportPath := filepath.Join("testdata", "validate_golden.json")
	reportBytes, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		t.Fatalf("marshal report: %v", err)
	}
	reportBytes = append(reportBytes, '\n')
	if update {
		if err := os.WriteFile(reportPath, reportBytes, 0o644); err != nil {
			t.Fatalf("write golden: %v", err)
		}
	} else {
		want, err := os.ReadFile(reportPath)
		if err != nil {
			t.Fatalf("read golden (run with -update to create): %v", err)
		}
		if string(reportBytes) != string(want) {
			t.Errorf("validate golden mismatch (-want +got):\n--- want ---\n%s\n--- got ---\n%s", want, reportBytes)
		}
	}
}

// updateGolden reports whether the test was run with IR_UPDATE_GOLDEN=1, to
// regenerate the golden fixtures.
func updateGolden() bool { return os.Getenv("IR_UPDATE_GOLDEN") == "1" }
