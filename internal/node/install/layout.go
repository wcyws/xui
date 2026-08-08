package install

import "path/filepath"

// This file centralizes the XUI Node on-disk layout. Every Function resolves
// paths through [Layout] so the layout has a single source of truth, the
// permission of each directory is declared next to its path, and tests can
// relocate the whole tree under a temp root by setting Layout.Root.
//
// The layout follows FHS conventions (mirroring what common Linux install
// scripts such as XTLS/Xray-install use): binaries under /usr/local/bin,
// configuration under /etc/<app>, persistent state under /var/lib/<app>,
// runtime/sockets under /run/<app>, and logs under /var/log/<app>. systemd
// units go to /etc/systemd/system. The XUI-specific names and the agent config
// subdir are XUI's own design.

// dirSpec describes one directory in the XUI Node layout.
type dirSpec struct {
	// name is the logical name exposed in LayoutReport.Paths ("bin", "etc", ...).
	name string
	// rel is the path relative to Layout.Root ("/usr/local/bin" etc.). Storing
	// the absolute default as a relative-from-root keeps a single Root override
	// working for tests and for non-root installs.
	rel string
	// perm is the permission bits the directory is created with.
	perm uint32
}

// layoutSpecs is the authoritative, ordered list of directories the installer
// creates (N00-F04) and references (every other Function). Order matters: it is
// the order directories appear in LayoutReport.Created and the canonical order
// used by CLI output.
var layoutSpecs = []dirSpec{
	{name: "bin", rel: "/usr/local/bin", perm: 0o755},
	{name: "etc", rel: "/etc/xui", perm: 0o755},
	{name: "etc/agent", rel: "/etc/xui/agent", perm: 0o755},
	{name: "var", rel: "/var/lib/xui", perm: 0o755},
	{name: "opt", rel: "/opt/xui", perm: 0o755},
	{name: "run", rel: "/run/xui", perm: 0o755},
	{name: "log", rel: "/var/log/xui", perm: 0o755},
}

// unitDirRel is the systemd unit directory (relative to root). It is listed in
// the environment Paths but NOT created by CreateNodeDirectories on the
// assumption that, on a real system, /etc/systemd/system already exists. The
// unit installer verifies writability at write time.
const unitDirRel = "/etc/systemd/system"

// Layout is the resolved XUI Node layout. Zero value is the production layout
// rooted at "/". Tests set Root to a temp directory to relocate the whole tree.
type Layout struct {
	// Root is the filesystem root the layout is rooted under. Default "/".
	Root string
}

// resolve joins the layout root with an absolute rel path. rel must begin with
// "/"; when Root is "/" or empty this returns rel unchanged.
func (l Layout) resolve(rel string) string {
	root := l.resolvedRoot()
	if root == "/" {
		return rel
	}
	return filepath.Join(root, rel)
}

// resolvedRoot returns the effective root represented by a Layout. An empty
// Root is the production layout and therefore resolves to "/".
func (l Layout) resolvedRoot() string {
	if l.Root == "" {
		return "/"
	}
	return l.Root
}

// Path returns the absolute path for a logical layout name. It panics for an
// unknown name: the set of names is fixed and compiler-checked at the call
// sites, so an unknown name is a programmer error.
func (l Layout) Path(name string) string {
	if name == "units" {
		return l.resolve(unitDirRel)
	}
	for _, s := range layoutSpecs {
		if s.name == name {
			return l.resolve(s.rel)
		}
	}
	panic("install: unknown layout name: " + name)
}

// Paths returns a map of every logical name to its absolute path, including the
// "units" entry. The order of insertion matches layoutSpecs then units.
func (l Layout) Paths() map[string]string {
	m := make(map[string]string, len(layoutSpecs)+1)
	for _, s := range layoutSpecs {
		m[s.name] = l.resolve(s.rel)
	}
	m["units"] = l.resolve(unitDirRel)
	return m
}

// AgentBinaryPath returns the target path for the xnode-agent binary.
func (l Layout) AgentBinaryPath() string { return filepath.Join(l.Path("bin"), "xnode-agent") }

// XnodeBinaryPath returns the target path for the xnode binary.
func (l Layout) XnodeBinaryPath() string { return filepath.Join(l.Path("bin"), "xnode") }
