package traffic_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	trafficpolicy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/app"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
)

func TestRepositoryNodeQuotaRoundTripReplaceAndReopen(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "controller.db")
	db := openMigratedControllerDB(t, dbPath)
	repository := storetraffic.NewRepository(db)

	wants := []controllertraffic.NodeQuotaPolicy{
		{NodeID: "node-a", QuotaBytes: 0, Mode: trafficpolicy.NodeUsageModeMaxInOut},
		{NodeID: "node-b", QuotaBytes: 42, Mode: trafficpolicy.NodeUsageModeSumInOut},
		{NodeID: "node-c", QuotaBytes: 7, Mode: trafficpolicy.NodeUsageModeOutboundOnly},
	}
	for _, want := range wants {
		got, err := repository.PutNodeQuota(ctx, want)
		if err != nil {
			t.Fatalf("PutNodeQuota(%#v) error = %v", want, err)
		}
		if got != want {
			t.Fatalf("PutNodeQuota(%#v) = %#v, want %#v", want, got, want)
		}
		got, err = repository.GetNodeQuota(ctx, want.NodeID)
		if err != nil {
			t.Fatalf("GetNodeQuota(%q) error = %v", want.NodeID, err)
		}
		if got != want {
			t.Fatalf("GetNodeQuota(%q) = %#v, want %#v", want.NodeID, got, want)
		}
	}

	replacement := controllertraffic.NodeQuotaPolicy{
		NodeID:     "node-a",
		QuotaBytes: 99,
		Mode:       trafficpolicy.NodeUsageModeOutboundOnly,
	}
	if got, err := repository.PutNodeQuota(ctx, replacement); err != nil {
		t.Fatalf("replacement PutNodeQuota() error = %v", err)
	} else if got != replacement {
		t.Fatalf("replacement PutNodeQuota() = %#v, want %#v", got, replacement)
	}
	if got, err := repository.GetNodeQuota(ctx, replacement.NodeID); err != nil {
		t.Fatalf("GetNodeQuota(%q) after replacement error = %v", replacement.NodeID, err)
	} else if got != replacement {
		t.Fatalf("GetNodeQuota(%q) after replacement = %#v, want %#v", replacement.NodeID, got, replacement)
	}
	if got, err := repository.GetNodeQuota(ctx, "node-b"); err != nil {
		t.Fatalf("GetNodeQuota(node-b) after node-a replacement error = %v", err)
	} else if got != wants[1] {
		t.Fatalf("GetNodeQuota(node-b) after node-a replacement = %#v, want %#v", got, wants[1])
	}

	invalidPolicies := []controllertraffic.NodeQuotaPolicy{
		{NodeID: replacement.NodeID, QuotaBytes: replacement.QuotaBytes, Mode: trafficpolicy.NodeUsageMode("invalid")},
		{NodeID: replacement.NodeID, QuotaBytes: -1, Mode: replacement.Mode},
	}
	for _, invalid := range invalidPolicies {
		got, err := repository.PutNodeQuota(ctx, invalid)
		if !errors.Is(err, derrors.ErrInvalid) {
			t.Fatalf("PutNodeQuota(%#v) error = %v, want invalid domain error", invalid, err)
		}
		if got != (controllertraffic.NodeQuotaPolicy{}) {
			t.Fatalf("PutNodeQuota(%#v) result = %#v, want zero result", invalid, got)
		}
		if got, err := repository.GetNodeQuota(ctx, replacement.NodeID); err != nil {
			t.Fatalf("GetNodeQuota(%q) after invalid replacement error = %v", replacement.NodeID, err)
		} else if got != replacement {
			t.Fatalf("GetNodeQuota(%q) after invalid replacement = %#v, want %#v", replacement.NodeID, got, replacement)
		}
	}

	missing, err := repository.GetNodeQuota(ctx, "missing-node")
	if !errors.Is(err, derrors.ErrNotFound) || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("GetNodeQuota(missing-node) error = %v, want not-found with sql.ErrNoRows", err)
	}
	if missing != (controllertraffic.NodeQuotaPolicy{}) {
		t.Fatalf("GetNodeQuota(missing-node) result = %#v, want zero result", missing)
	}
	if missing, err = repository.GetNodeQuota(ctx, "missing-node"); !errors.Is(err, sql.ErrNoRows) || missing != (controllertraffic.NodeQuotaPolicy{}) {
		t.Fatalf("repeated GetNodeQuota(missing-node) = %#v, %v, want unchanged missing row", missing, err)
	}

	canceled, cancel := context.WithCancel(ctx)
	cancel()
	got, err := repository.PutNodeQuota(canceled, replacement)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled PutNodeQuota() error = %v, want context.Canceled", err)
	}
	if got != (controllertraffic.NodeQuotaPolicy{}) {
		t.Fatalf("canceled PutNodeQuota() result = %#v, want zero result", got)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close first database: %v", err)
	}
	reopened := openMigratedControllerDB(t, dbPath)
	repository = storetraffic.NewRepository(reopened)
	for _, want := range []controllertraffic.NodeQuotaPolicy{replacement, wants[1], wants[2]} {
		got, err := repository.GetNodeQuota(ctx, want.NodeID)
		if err != nil {
			t.Fatalf("reopened GetNodeQuota(%q) error = %v", want.NodeID, err)
		}
		if got != want {
			t.Fatalf("reopened GetNodeQuota(%q) = %#v, want %#v", want.NodeID, got, want)
		}
	}
	if err := reopened.Close(); err != nil {
		t.Fatalf("close reopened database: %v", err)
	}
	got, err = repository.GetNodeQuota(ctx, replacement.NodeID)
	if got != (controllertraffic.NodeQuotaPolicy{}) {
		t.Fatalf("closed-db GetNodeQuota() result = %#v, want zero result", got)
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) || domainErr.Err == nil {
		t.Fatalf("closed-db GetNodeQuota() error = %T %v, want retained database cause", err, err)
	}
	if !errors.Is(err, domainErr.Err) {
		t.Fatalf("closed-db error does not retain cause %v: %v", domainErr.Err, err)
	}
}

func openMigratedControllerDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{
		DatabasePath:        path,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	report, err := app.RunControllerMigrations(context.Background(), db)
	if err != nil {
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}
	if report.CurrentVersion != 2010 {
		t.Fatalf("RunControllerMigrations() current version = %d, want 2010", report.CurrentVersion)
	}
	return db
}
