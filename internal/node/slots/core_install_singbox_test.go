package slots_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/node/slots"
)

func TestInstallOfficialSingBox1143(t *testing.T) {
	archive := os.Getenv("SINGBOX_1143_ARCHIVE")
	if archive == "" || runtime.GOARCH != "amd64" {
		t.Skip("SINGBOX_1143_ARCHIVE requires the official Linux amd64 archive")
	}
	const archiveHash = "e2bdf179c15a3652955dc44867e33ca0965c9c9b91b34267dcc5a5d639a5feee"
	const binaryHash = "768d31fa7f68debc067bb4626539498a1e8751d36a7b99e1a54bee6a23815f93"
	root := t.TempDir()
	path := filepath.Join(root, "opt/xui/cores/sing-box/1.14.3/sing-box")
	input := slots.CoreInstallInput{Type: "sing-box", Version: "1.14.3", Root: root, Archive: archive, ArchiveSHA256: archiveHash, BinarySHA256: binaryHash}
	installed, err := slots.InstallCore(t.Context(), input)
	if err != nil || !installed.Installed || installed.Binary != path || installed.ActualVersion != "1.14.3" || installed.ArchiveSHA256 != archiveHash || installed.SHA256 != binaryHash {
		t.Fatalf("new installation: %+v, %v", installed, err)
	}
	binary, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(binary)
	if hex.EncodeToString(sum[:]) != binaryHash {
		t.Fatal("published file is not the official executable")
	}
	output, err := exec.CommandContext(context.Background(), path, "version").Output()
	if err != nil || !strings.HasPrefix(string(output), "sing-box version 1.14.3\n") {
		t.Fatalf("published executable version: %s, %v", output, err)
	}
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	reused, err := slots.InstallCore(t.Context(), input)
	if err != nil || reused.Installed || reused.ActualVersion != "1.14.3" || reused.SHA256 != binaryHash || reused.Binary != path {
		t.Fatalf("same-version reuse: %+v, %v", reused, err)
	}
	after, err := os.Stat(path)
	if err != nil || !os.SameFile(before, after) || !before.ModTime().Equal(after.ModTime()) {
		t.Fatalf("reuse replaced the trusted file: %v", err)
	}
	// The selected archive digest is still mandatory even with a trusted file.
	input.Archive = filepath.Join(root, "untrusted.tar.gz")
	if err := os.WriteFile(input.Archive, []byte("not an official archive"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := slots.InstallCore(t.Context(), input); !errors.Is(err, slots.ErrCoreArchiveDigestMismatch) {
		t.Fatalf("untrusted archive was not rejected: %v", err)
	}
}
