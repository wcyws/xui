package telemetry

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestProxyProbeSourceBudget(t *testing.T) {
	binary, digest := probeExecutionFixture(t, "exit 7")
	temp := t.TempDir()
	t.Setenv("TMPDIR", temp)
	t.Run("source timeout", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		defer cancel()
		calls := 0
		got := executeProxyProbe(ctx, binary, "26.11.9", digest, func(ctx context.Context, _ ProbeSelection, _ int) (ProbeInput, error) {
			calls++
			<-ctx.Done()
			return ProbeInput{RevisionID: "fixture-revision", Config: []byte("private fixture")}, nil
		}, ProbeSelection{})
		if calls != 1 || got.State != "unavailable" || got.Reason != "source_timeout" || got.RevisionID != "fixture-revision" || len(got.Config) != 0 {
			t.Fatalf("calls=%d state=%s reason=%s revision=%s config bytes=%d", calls, got.State, got.Reason, got.RevisionID, len(got.Config))
		}
	})
	t.Run("source cancelled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		got := executeProxyProbe(ctx, binary, "26.11.9", digest, func(context.Context, ProbeSelection, int) (ProbeInput, error) {
			cancel()
			return ProbeInput{RevisionID: "fixture-revision"}, context.Canceled
		}, ProbeSelection{})
		if got.State != "unavailable" || got.Reason != "source_cancelled" || got.RevisionID != "fixture-revision" {
			t.Fatalf("state=%s reason=%s revision=%s", got.State, got.Reason, got.RevisionID)
		}
	})
	if entries, err := os.ReadDir(temp); err != nil || len(entries) != 0 {
		t.Fatal("client temporary configuration was retained", err)
	}
}

func TestProxyProbeSeparatesClientExitAndReadinessDeadline(t *testing.T) {
	for _, test := range []struct{ name, action, want string }{
		{"premature exit", "exit 7", "client_start_failed"},
		{"no readiness", "exec sleep 20", "client_start_timeout"},
	} {
		t.Run(test.name, func(t *testing.T) {
			binary, digest := probeExecutionFixture(t, test.action)
			temp := t.TempDir()
			t.Setenv("TMPDIR", temp)
			ctx, cancel := context.WithTimeout(context.Background(), 750*time.Millisecond)
			defer cancel()
			got := executeProxyProbe(ctx, binary, "26.11.9", digest, func(context.Context, ProbeSelection, int) (ProbeInput, error) {
				return ProbeInput{RevisionID: "fixture-revision", Config: []byte("private fixture")}, nil
			}, ProbeSelection{})
			if got.State != "unavailable" || got.Reason != test.want || got.RevisionID != "fixture-revision" || len(got.Config) != 0 {
				t.Fatalf("state=%s reason=%s revision=%s config bytes=%d", got.State, got.Reason, got.RevisionID, len(got.Config))
			}
			if entries, err := os.ReadDir(temp); err != nil || len(entries) != 0 {
				t.Fatal("client temporary configuration was retained", err)
			}
		})
	}
}

func probeExecutionFixture(t *testing.T, action string) (string, string) {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "xray")
	raw := []byte("#!/bin/sh\nif [ \"$1\" = version ]; then printf 'Xray 26.11.9 fixture\\n'; exit 0; fi\n" + action + "\n")
	if err := os.WriteFile(binary, raw, 0700); err != nil {
		t.Fatal(err)
	}
	return binary, fmt.Sprintf("%x", sha256.Sum256(raw))
}
