package install

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

func TestDirectoryCreator_Create_NewDirectories(t *testing.T) {
	fs := newMemFS(t)
	// The filesystem is the relocation boundary; use the production layout
	// (root "/"), which memFS relocates under its temp root.
	c := DirectoryCreator{fs: fs, Layout: Layout{}}

	report, err := c.Create()
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}
	// All seven layout directories created.
	if len(report.Created) != len(layoutSpecs) {
		t.Errorf("Created count = %d, want %d (%v)", len(report.Created), len(layoutSpecs), report.Created)
	}
	if report.Root != "/" {
		t.Errorf("Root = %q, want production root /", report.Root)
	}
	// Paths exposed.
	for _, name := range []string{"bin", "etc", "etc/agent", "var", "opt", "run", "log", "units"} {
		if _, ok := report.Paths[name]; !ok {
			t.Errorf("Paths missing %q", name)
		}
	}
	if report.Paths["opt"] != "/opt/xui" {
		t.Errorf("Paths[opt] = %q, want /opt/xui", report.Paths["opt"])
	}
	// Each directory exists on disk, relocated under the temp root.
	for _, spec := range layoutSpecs {
		if !fs.Exists(spec.rel) {
			t.Errorf("directory %s (%s) was not created", spec.name, spec.rel)
		}
	}
}

func TestDirectoryCreator_Create_CustomRootIsReported(t *testing.T) {
	root := t.TempDir()
	c := DirectoryCreator{fs: OSFilesystem{}, Layout: Layout{Root: root}}

	report, err := c.Create()
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}
	if report.Root != root {
		t.Errorf("Root = %q, want %q", report.Root, root)
	}
	wantOpt := filepath.Join(root, "opt/xui")
	if report.Paths["opt"] != wantOpt {
		t.Errorf("Paths[opt] = %q, want %q", report.Paths["opt"], wantOpt)
	}
	if info, err := os.Stat(wantOpt); err != nil || !info.IsDir() {
		t.Errorf("custom opt directory missing or not a directory: info=%v err=%v", info, err)
	}
}

func TestDirectoryCreator_Create_Idempotent(t *testing.T) {
	fs := newMemFS(t)
	c := DirectoryCreator{fs: fs, Layout: Layout{}}

	if _, err := c.Create(); err != nil {
		t.Fatalf("first Create error: %v", err)
	}
	report, err := c.Create()
	if err != nil {
		t.Fatalf("second Create error: %v", err)
	}
	if len(report.Created) != 0 {
		t.Errorf("second run Created = %v, want empty (idempotent)", report.Created)
	}
}

func TestDirectoryCreator_Create_FailureIncludesPath(t *testing.T) {
	fs := newMemFS(t)
	// Inject a mkdir failure on the "var" directory (var/lib/xui).
	fs.failMkdir = "/var/lib/xui"
	c := DirectoryCreator{fs: fs, Layout: Layout{}}

	report, err := c.Create()
	if err == nil {
		t.Fatalf("Create succeeded, want error; report=%+v", report)
	}
	var de *derrors.DomainError
	if !errors.As(err, &de) {
		t.Fatalf("error is not *DomainError: %T", err)
	}
	if de.Code != "node.directory_create_failed" {
		t.Errorf("Code = %q, want node.directory_create_failed", de.Code)
	}
	// Context must carry the offending path.
	var pathVal string
	for _, kv := range de.Context {
		if kv.Key == "path" {
			pathVal = kv.Value
		}
	}
	if pathVal == "" {
		t.Fatalf("error Context missing path: %+v", de.Context)
	}
	// The path should be the production path of the failing dir.
	if pathVal != "/var/lib/xui" {
		t.Errorf("path = %q, want /var/lib/xui", pathVal)
	}
}
