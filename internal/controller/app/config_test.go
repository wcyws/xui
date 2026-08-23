package app

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

func TestLoadControllerConfig_DefaultsWithRequiredHTTPBind(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "controller.db")
	cfg, err := LoadControllerConfig("", map[string]string{
		"XUI_CONTROLLER_DB_PATH":           dbPath,
		"XUI_CONTROLLER_HTTP_BIND_ADDRESS": "127.0.0.1",
	})
	if err != nil {
		t.Fatalf("LoadControllerConfig() error = %v", err)
	}

	if cfg.DatabasePath != dbPath || cfg.DatabaseBusyTimeout != 5*time.Second {
		t.Fatalf("database config = %#v, want path %q and 5s timeout", cfg, dbPath)
	}
	if !cfg.HTTPEnabled || cfg.HTTPBindAddress != "127.0.0.1" || cfg.HTTPPort != 80 {
		t.Fatalf("HTTP config = %#v, want enabled 127.0.0.1:80", cfg)
	}
	if cfg.HTTPSEnabled || cfg.HTTPSPort != 443 {
		t.Fatalf("HTTPS defaults = %#v, want disabled port 443", cfg)
	}
	if cfg.SecretKeyFile != "/run/secrets/xui-controller-secret-key" {
		t.Fatalf("secret key file = %q, want default path", cfg.SecretKeyFile)
	}

	db, err := OpenControllerDB(context.Background(), cfg)
	if err != nil {
		t.Fatalf("OpenControllerDB() with loaded config error = %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close loaded config database: %v", err)
	}
}

func TestLoadControllerConfig_FocusedPrecedenceAndValidation(t *testing.T) {
	jsonDir := t.TempDir()
	jsonPath := filepath.Join(jsonDir, "controller.json")
	if err := os.WriteFile(jsonPath, []byte(`{
		"database": {"path": "/json/controller.db", "busy_timeout": "7s"},
		"http": {"enabled": true, "bind_address": "127.0.0.1", "port": 8080},
		"https": {"enabled": true, "bind_address": "::1", "port": 8443, "certificate_file": "/json/cert.pem", "private_key_file": "/json/key.pem"},
		"secret_codec": {"key_file": "/json/secret-key"}
	}`), 0o600); err != nil {
		t.Fatalf("write JSON config: %v", err)
	}

	dbPath := filepath.Join(t.TempDir(), "controller.db")
	cases := []struct {
		name      string
		path      string
		env       map[string]string
		want      ControllerConfig
		wantError bool
		wantPhase string
		wantCause bool
	}{
		{
			name: "JSON overridden by environment",
			path: jsonPath,
			env: map[string]string{
				envDatabasePath:         dbPath,
				envDatabaseBusyTimeout:  "9s",
				envHTTPBindAddress:      "0.0.0.0",
				envHTTPPort:             "18080",
				envHTTPSEnabled:         "false",
				envHTTPSBindAddress:     "127.0.0.1:8443",
				envHTTPSCertificateFile: "/does/not/exist/cert.pem",
				envHTTPSPrivateKeyFile:  "/does/not/exist/key.pem",
				envSecretKeyFile:        "/env/secret-key",
			},
			want: ControllerConfig{
				DatabasePath:         dbPath,
				DatabaseBusyTimeout:  9 * time.Second,
				HTTPEnabled:          true,
				HTTPBindAddress:      "0.0.0.0",
				HTTPPort:             18080,
				HTTPSEnabled:         false,
				HTTPSPort:            8443,
				SecretKeyFile:        "/env/secret-key",
				HTTPSBindAddress:     "127.0.0.1:8443",
				HTTPSCertificateFile: "/does/not/exist/cert.pem",
				HTTPSPrivateKeyFile:  "/does/not/exist/key.pem",
			},
		},
		{
			name: "environment-only load",
			env: map[string]string{
				envDatabasePath:         dbPath,
				envDatabaseBusyTimeout:  "2500ms",
				envHTTPEnabled:          "false",
				envHTTPPort:             "8080",
				envHTTPSEnabled:         "true",
				envHTTPSBindAddress:     "localhost",
				envHTTPSPort:            "9443",
				envHTTPSCertificateFile: "/tmp/cert.pem",
				envHTTPSPrivateKeyFile:  "/tmp/key.pem",
				envSecretKeyValue:       "encoded-secret-value",
			},
			want: ControllerConfig{
				DatabasePath:         dbPath,
				DatabaseBusyTimeout:  2500 * time.Millisecond,
				HTTPEnabled:          false,
				HTTPPort:             8080,
				HTTPSEnabled:         true,
				HTTPSBindAddress:     "localhost",
				HTTPSPort:            9443,
				HTTPSCertificateFile: "/tmp/cert.pem",
				HTTPSPrivateKeyFile:  "/tmp/key.pem",
				SecretKeyFile:        defaultSecretKeyFile,
				SecretKeyValue:       "encoded-secret-value",
			},
		},
		{
			name: "both transports disabled",
			env: map[string]string{
				envDatabasePath: dbPath,
				envHTTPEnabled:  "false",
				envHTTPSEnabled: "false",
			},
			wantError: true,
			wantPhase: "validation",
		},
		{
			name: "malformed present environment value",
			env: map[string]string{
				envDatabasePath:        dbPath,
				envHTTPBindAddress:     "127.0.0.1",
				envHTTPPort:            "not-a-port",
				envHTTPSPort:           "443",
				envHTTPSEnabled:        "false",
				envDatabaseBusyTimeout: "5s",
			},
			wantError: true,
			wantPhase: "environment",
			wantCause: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := LoadControllerConfig(tc.path, tc.env)
			if tc.wantError {
				assertConfigFailure(t, err, tc.wantPhase)
				if tc.wantCause {
					var numErr *strconv.NumError
					if !errors.As(err, &numErr) {
						t.Fatalf("errors.As() = false for %T: %v", err, err)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("LoadControllerConfig() error = %v", err)
			}
			if got != tc.want {
				t.Fatalf("LoadControllerConfig() = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestLoadControllerConfig_EmitsLoadedEventWithoutSecret(t *testing.T) {
	var output bytes.Buffer
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&output, nil)))
	t.Cleanup(func() { slog.SetDefault(previousLogger) })

	dbPath := filepath.Join(t.TempDir(), "controller.db")
	secret := "encoded-secret-value-that-must-not-be-logged"
	if _, err := LoadControllerConfig("", map[string]string{
		envDatabasePath:        dbPath,
		envHTTPBindAddress:     "127.0.0.1",
		envSecretKeyValue:      secret,
		envDatabaseBusyTimeout: "5s",
	}); err != nil {
		t.Fatalf("LoadControllerConfig() error = %v", err)
	}

	got := output.String()
	if strings.Count(got, "msg="+EventAppConfigLoaded) != 1 {
		t.Fatalf("loaded event count in %q, want 1", got)
	}
	if strings.Contains(got, secret) {
		t.Fatalf("loaded event leaked secret: %q", got)
	}
	for _, want := range []string{"config_path=", "database_path=" + dbPath, "http_listen_address=127.0.0.1:80", "enabled_transports=http"} {
		if !strings.Contains(got, want) {
			t.Fatalf("loaded event = %q, missing %q", got, want)
		}
	}
}

func assertConfigFailure(t *testing.T, err error, wantPhase string) {
	t.Helper()
	if err == nil {
		t.Fatal("LoadControllerConfig() error = nil")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error type = %T, want *errors.DomainError: %v", err, err)
	}
	if domainErr.Code != CodeAppConfigFailed {
		t.Fatalf("error code = %q, want %q", domainErr.Code, CodeAppConfigFailed)
	}
	if got := configErrorContext(domainErr, "event"); got != EventAppConfigFailed {
		t.Fatalf("error event = %q, want %q", got, EventAppConfigFailed)
	}
	if got := configErrorContext(domainErr, "phase"); got != wantPhase {
		t.Fatalf("error phase = %q, want %q", got, wantPhase)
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
