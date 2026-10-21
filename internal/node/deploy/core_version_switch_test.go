package deploy

import (
	"context"
	"github.com/wcyws/xui/internal/node/xray"
	"os"
	"path/filepath"
	"testing"
)

// The independent fixed official members exercise hash-before-exec at the
// actual loaded legacy path. Full apply/oldpair recovery is the real runner.
func TestTrustedLoadedPairDoesNotRequirePathMigration(t *testing.T) {
	for _, version := range []string{"26.7.28", "26.9.9"} {
		name := "XRAY_BINARY"
		if version == "26.9.9" {
			name = "XRAY_NEW_BINARY"
		}
		binary := os.Getenv(name)
		if binary == "" {
			t.Fatal(name + " must name this run's verified official member")
		}
		pair := xray.ConfiguredCore{Binary: binary, ConfigPath: filepath.Join(t.TempDir(), "unique.json")}
		got, err := xray.VerifyInstalledCore(context.Background(), pair, version)
		if err != nil || got.Core != pair || got.Version != version || got.SHA256 == "" {
			t.Fatal(got, err)
		}
		other := "26.9.9"
		if version == other {
			other = "26.7.28"
		}
		if _, err := xray.VerifyInstalledCore(context.Background(), pair, other); err == nil {
			t.Fatal("mismatched target accepted")
		}
	}
	root := t.TempDir()
	marker := filepath.Join(root, "executed")
	bad := filepath.Join(root, "untrusted")
	if err := os.WriteFile(bad, []byte("#!/bin/sh\ntouch '"+marker+"'\necho Xray 26.9.9\n"), 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := xray.VerifyInstalledCore(context.Background(), xray.ConfiguredCore{Binary: bad, ConfigPath: "/unique/config"}, "26.9.9"); err == nil {
		t.Fatal("untrusted pair accepted")
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("untrusted pair executed")
	}
}
