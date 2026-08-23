package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/app"
)

func TestParseConfigPath(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    string
		wantErr bool
	}{
		{name: "empty", want: ""},
		{name: "config", args: []string{"-config", "controller.json"}, want: "controller.json"},
		{name: "unknown flag", args: []string{"-unknown"}, wantErr: true},
		{name: "missing path", args: []string{"-config"}, wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseConfigPath(test.args)
			if test.wantErr {
				if err == nil {
					t.Fatal("parseConfigPath() error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatalf("parseConfigPath() error = %v", err)
			}
			if got != test.want {
				t.Fatalf("parseConfigPath() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestRunFailsClosedBeforeDatabaseWhenEmbeddedIndexIsMissing(t *testing.T) {
	if _, err := app.LoadEmbeddedSPA(); err == nil {
		t.Skip("generated SPA staging is present")
	}

	databasePath := filepath.Join(t.TempDir(), "controller.db")
	err := runController(context.Background(), nil, []string{
		"XUI_CONTROLLER_HTTP_BIND_ADDRESS=127.0.0.1",
		"XUI_CONTROLLER_DB_PATH=" + databasePath,
		"XUI_CONTROLLER_SECRET_KEY=AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=",
	})
	if err == nil {
		t.Fatal("runController() error = nil, want missing embedded index failure")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("runController() error = %T, want *DomainError", err)
	}
	if domainErr.Code != app.CodeAppConfigFailed {
		t.Fatalf("runController() code = %q, want %q", domainErr.Code, app.CodeAppConfigFailed)
	}
	if got := configErrorContext(domainErr, "phase"); got != "spa_embed" {
		t.Fatalf("runController() phase = %q, want spa_embed", got)
	}
	if _, err := os.Stat(databasePath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("database stat error = %v, want database to remain unopened", err)
	}
}

func configErrorContext(err *derrors.DomainError, key string) string {
	for _, pair := range err.Context {
		if pair.Key == key {
			return pair.Value
		}
	}
	return ""
}
