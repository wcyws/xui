package slots_test

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"github.com/wcyws/xui/internal/node/slots"
	"os"
	"path/filepath"
	"testing"
)

func TestInstallVersionTrustFailuresPreserveOriginal(t *testing.T) {
	root := t.TempDir()
	marker := filepath.Join(root, "executed")
	archive := filepath.Join(root, "candidate.zip")
	f, err := os.Create(archive)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	header := &zip.FileHeader{Name: "xray", Method: zip.Deflate}
	header.SetMode(0755)
	member, err := z.CreateHeader(header)
	if err != nil {
		t.Fatal(err)
	}
	script := []byte("#!/bin/sh\ntouch '" + marker + "'\necho Xray 26.7.28\n")
	if _, err := member.Write(script); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(archive)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	digest := hex.EncodeToString(sum[:])
	bin := sha256.Sum256(script)
	in := slots.CoreInstallInput{Type: "xray", Version: "26.9.9", Root: root, Archive: archive, ArchiveSHA256: digest, BinarySHA256: hex.EncodeToString(bin[:])}
	in.ArchiveSHA256 = string(make([]byte, 64))
	_, err = slots.InstallCore(context.Background(), in)
	if err == nil {
		t.Fatal("invalid digest accepted")
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("untrusted executed")
	}
	in.ArchiveSHA256 = digest
	_, err = slots.InstallCore(context.Background(), in)
	if !errors.Is(err, slots.ErrCoreVersionMismatch) {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatal("candidate version not observed")
	}
	if _, err := os.Stat(filepath.Join(root, "opt/xui/cores/xray/26.9.9/xray")); !os.IsNotExist(err) {
		t.Fatal("wrong version published")
	}
	in.Version = "26.7.28"
	got, err := slots.InstallCore(context.Background(), in)
	if err != nil || !got.Installed {
		t.Fatal(got, err)
	}
	reuse, err := slots.InstallCore(context.Background(), in)
	if err != nil || reuse.Installed || reuse.ActualVersion != "26.7.28" {
		t.Fatal(reuse, err)
	}
	if err := os.WriteFile(got.Binary, []byte("original-conflicting"), 0755); err != nil {
		t.Fatal(err)
	}
	_, err = slots.InstallCore(context.Background(), in)
	if !errors.Is(err, slots.ErrCoreExistingConflict) {
		t.Fatal(err)
	}
	kept, _ := os.ReadFile(got.Binary)
	if string(kept) != "original-conflicting" {
		t.Fatal("overwrote old file")
	}
}
