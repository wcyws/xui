package install

import "os"

// DirectoryCreator implements N00-F04 CreateNodeDirectories. It owns the XUI
// node on-disk layout (see [Layout] and [layoutSpecs]) and idempotently creates
// each directory with the documented permission. A failure includes the
// offending path in Context so a permission or disk error pinpoints the path.
//
// The unit directory (/etc/systemd/system) is intentionally NOT created here:
// on a real system it already exists, and creating it would be a surprising
// mutation of the host. The unit installer validates writability at write time.
type DirectoryCreator struct {
	fs Filesystem
	// Layout is the resolved layout to create under. Zero value is the
	// production layout rooted at "/".
	Layout Layout
}

// NewDirectoryCreator builds a DirectoryCreator with OS defaults and the
// production layout.
func NewDirectoryCreator() DirectoryCreator {
	return DirectoryCreator{fs: OSFilesystem{}, Layout: Layout{}}
}

// Create creates every directory in the XUI node layout that does not already
// exist and returns a Result carrying the LayoutReport. Re-running is
// idempotent: already-existing directories are skipped and not listed in
// LayoutReport.Created. The first creation failure stops the operation and
// returns a *DomainError with code node.directory_create_failed whose Context
// carries "path".
func (c DirectoryCreator) Create() (*LayoutReport, error) {
	fs := c.fs
	if fs == nil {
		fs = OSFilesystem{}
	}
	layout := c.Layout

	report := &LayoutReport{
		Root:  layout.resolvedRoot(),
		Paths: layout.Paths(),
	}

	for _, spec := range layoutSpecs {
		path := layout.Path(spec.name)
		if fs.Exists(path) {
			continue
		}
		perm := os.FileMode(spec.perm)
		if err := fs.MkdirAll(path, perm); err != nil {
			return nil, errDirectoryCreateFailed("CreateNodeDirectories", path, err)
		}
		report.Created = append(report.Created, path)
	}
	return report, nil
}
