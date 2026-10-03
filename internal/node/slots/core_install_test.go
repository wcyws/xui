package slots_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/node/slots"
)

func TestInstallCoreVerifiesArchiveBeforeExecution(t *testing.T) {
	root := t.TempDir()
	archive := filepath.Join(root, "untrusted.zip")
	os.WriteFile(archive, []byte("not an executable or archive"), 0600)
	_, err := slots.InstallCore(context.Background(), slots.CoreInstallInput{Root: root, Type: "xray", Version: "26.7.28", Archive: archive, ArchiveSHA256: strings.Repeat("0", 64)})
	if err == nil || !strings.Contains(err.Error(), "digest_mismatch") {
		t.Fatalf("wrong digest: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "opt/xui")); !os.IsNotExist(err) {
		t.Fatal("unverified asset entered installation")
	}
}
func TestInstallOfficialCore(t *testing.T) {
	archive := os.Getenv("XRAY_ARCHIVE")
	if archive == "" {
		t.Skip("XRAY_ARCHIVE required")
	}
	root := t.TempDir()
	in := slots.CoreInstallInput{Root: root, Type: "xray", Version: "26.7.28", Archive: archive, ArchiveSHA256: "8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40"}
	out, err := slots.InstallCore(context.Background(), in)
	if err != nil || !out.Installed {
		t.Fatalf("install: %+v %v", out, err)
	}
	next, err := slots.InstallCore(context.Background(), in)
	if err != nil || next.Installed || next.SHA256 != out.SHA256 {
		t.Fatalf("repeat: %+v %v", next, err)
	}
	if err := os.WriteFile(out.Binary, []byte("other"), 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := slots.InstallCore(context.Background(), in); err == nil {
		t.Fatal("replaced changed binary")
	}
}
