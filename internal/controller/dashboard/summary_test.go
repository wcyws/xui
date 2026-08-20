package dashboard_test

import (
	"encoding/json"
	"testing"
	"time"

	dashboard "github.com/wcyws/xui/internal/controller/dashboard"
)

func TestSummaryJSONUsesFrozenReadSideFields(t *testing.T) {
	generatedAt := time.Date(2026, time.August, 20, 10, 11, 12, 123456789, time.UTC)
	observedAt := time.Date(2026, time.August, 20, 10, 0, 0, 0, time.UTC)
	summary := dashboard.Summary{
		State:       dashboard.StateReady,
		GeneratedAt: generatedAt,
		Source: dashboard.Source{
			Kind:       dashboard.SourceKindPersistedNodeSnapshots,
			ObservedAt: observedAt,
		},
	}

	got, err := json.Marshal(summary)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	want := `{"state":"ready","generated_at":"2026-08-20T10:11:12.123456789Z","source":{"kind":"persisted_node_snapshots","observed_at":"2026-08-20T10:00:00Z"}}`
	if string(got) != want {
		t.Fatalf("JSON = %s, want %s", got, want)
	}
}
