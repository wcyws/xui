package install_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/node/install"
)

func TestBootstrapOwnershipConflictRetryAndUnknown(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "run"), 0755); err != nil {
		t.Fatal(err)
	}
	o, err := install.BeginBootstrap(root, "task-1", "", "node-1", "plan-1")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "usr/local/bin/xnode")
	os.MkdirAll(filepath.Dir(path), 0755)
	if err := os.WriteFile(path, []byte("verified-executable"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := o.RecordFile("/usr/local/bin/xnode"); err != nil {
		t.Fatal(err)
	}
	o.Close()
	if _, err := install.BeginBootstrap(root, "task-2", "", "node-1", "plan-1"); err == nil {
		t.Fatal("ordinary POST reused marker")
	}
	o, err = install.BeginBootstrap(root, "task-2", "task-1", "node-1", "plan-1")
	if err != nil {
		t.Fatal(err)
	}
	o.Started = true
	if err := o.Save(); err != nil {
		t.Fatal(err)
	}
	o.Close()
	if _, err := install.BeginBootstrap(root, "task-3", "task-1", "node-1", "plan-1"); err == nil || !strings.Contains(err.Error(), "unknown") {
		t.Fatalf("replayed started install: %v", err)
	}
	data, _ := os.ReadFile(path)
	if string(data) != "verified-executable" {
		t.Fatal("existing executable changed")
	}
}
func TestBootstrapOwnershipRejectsExistingBusiness(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "run"), 0755)
	path := filepath.Join(root, "etc/xui/core/config.json")
	os.MkdirAll(filepath.Dir(path), 0755)
	os.WriteFile(path, []byte("existing-business"), 0600)
	if _, err := install.BeginBootstrap(root, "task-1", "", "node-1", "plan-1"); err == nil {
		t.Fatal("accepted existing business config")
	}
	data, _ := os.ReadFile(path)
	if string(data) != "existing-business" {
		t.Fatal("changed business config")
	}
	if _, err := os.Stat(filepath.Join(root, "var/lib/xui/bootstrap-input.json")); !os.IsNotExist(err) {
		t.Fatal("wrote ownership over existing installation")
	}
}

func TestBootstrapRetryBeforeMarkerKeepsOriginalAssociation(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "run"), 0755); err != nil {
		t.Fatal(err)
	}
	owner, err := install.BeginBootstrap(root, "second-task", "first-task", "node", "plan")
	if err != nil {
		t.Fatal(err)
	}
	owner.Close()
	owner, err = install.BeginBootstrap(root, "third-task", "first-task", "node", "plan")
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	if owner.TaskID != "first-task" {
		t.Fatalf("lost retry root: %s", owner.TaskID)
	}
}

func TestSingBoxBootstrapRejectsUnownedInstallationsUnderLock(t *testing.T) {
	for _, version := range []string{"1.14.4", "1.14.5"} {
		t.Run(version, func(t *testing.T) {
			root := t.TempDir()
			binary := "/opt/xui/cores/sing-box/" + version + "/sing-box"
			full := filepath.Join(root, binary)
			for _, dir := range []string{filepath.Join(root, "run"), filepath.Dir(full)} {
				if err := os.MkdirAll(dir, 0755); err != nil {
					t.Fatal(err)
				}
			}
			paths := install.BootstrapCorePaths("sing-box", "1.14.5")
			owner, err := install.BeginBootstrap(root, "original", "", "juniper", "plan", paths...)
			if err != nil {
				t.Fatal(err)
			}
			owner.Close()
			if err := os.WriteFile(full, []byte("unowned"), 0755); err != nil {
				t.Fatal(err)
			}
			owner, err = install.BeginBootstrap(root, "retry", "original", "juniper", "plan", paths...)
			if err == nil {
				owner.Close()
				t.Fatal("retry accepted an unowned executable")
			}
			if !strings.Contains(err.Error(), "existing_installation_conflict: "+binary) {
				t.Fatal(err)
			}
		})
	}
}
