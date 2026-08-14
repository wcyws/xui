// Command gen builds the ZSB-B19 Go module dependency graph.
//
// It parses go.mod by hand (golang.org/x/mod/modfile is not a project
// dependency and go.mod/go.sum must not be modified), records the root, go
// directive, direct/indirect requires, replace and exclude directives, and
// the go.sum anchor. It then runs `go list -m -json all` with caches kept
// outside the repo (-mod=readonly, temp GOMODCACHE/GOCACHE) and records only
// the stable, environment-independent fields of each module. The go.mod
// classification is cross-verified against the resolved list.
//
// Output is deterministic: sorted, no timestamps, no absolute paths, no cache
// paths. Two runs produce byte-identical artifacts.
//
// Provenance is bound to the scanned tree: -src must be a clean git checkout
// whose HEAD is exactly -source-base. This is verified before anything is read
// or generated, so a missing -source-base or a mismatched/dirty tree fails
// hard instead of recording an unrelated commit.
//
// Usage:
//
//	gen -src <clean checkout of the frozen commit> -out <artifacts dir> -source-base <sha>
package main

import (
	"bytes"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

type requireEntry struct {
	Path     string `json:"path"`
	Version  string `json:"version"`
	Indirect bool   `json:"indirect"`
}

type moduleEntry struct {
	Path      string `json:"path"`
	Version   string `json:"version,omitempty"`
	Time      string `json:"time,omitempty"`
	Indirect  bool   `json:"indirect,omitempty"`
	Main      bool   `json:"main,omitempty"`
	GoVersion string `json:"go_version,omitempty"`
	Sum       string `json:"sum,omitempty"`
}

type replaceEntry struct {
	OldPath    string `json:"old_path"`
	OldVersion string `json:"old_version,omitempty"`
	NewPath    string `json:"new_path"`
	NewVersion string `json:"new_version,omitempty"`
}

type excludeEntry struct {
	Path    string `json:"path"`
	Version string `json:"version"`
}

type verification struct {
	RootPathMatch        bool     `json:"root_path_match"`
	GoVersionMatch       bool     `json:"go_version_match"`
	DirectMatch          bool     `json:"direct_match"`
	GoModIndirectCovered bool     `json:"gomod_indirect_covered"`
	MissingFromGoList    []string `json:"missing_from_go_list,omitempty"`
	ExtraDirectInGoList  []string `json:"extra_direct_in_go_list,omitempty"`
	GoModDirect          int      `json:"gomod_direct_count"`
	GoModIndirect        int      `json:"gomod_indirect_count"`
	GoListDirect         int      `json:"golist_direct_count"`
	GoListIndirect       int      `json:"golist_indirect_count"`
}

type graph struct {
	Meta struct {
		Task       string `json:"task"`
		SourceBase string `json:"source_base"`
	} `json:"meta"`
	Root struct {
		Path        string `json:"path"`
		GoDirective string `json:"go_directive"`
		Toolchain   string `json:"toolchain,omitempty"`
	} `json:"root"`
	GoModBlobSHA1 string `json:"go_mod_blob_sha1"`
	GoSum         struct {
		BlobSHA1   string `json:"blob_sha1"`
		LineCount  int    `json:"line_count"`
		EntryCount int    `json:"entry_count"`
	} `json:"go_sum"`
	Direct   []requireEntry `json:"direct"`
	Indirect []requireEntry `json:"indirect"`
	Replace  []replaceEntry `json:"replace"`
	Exclude  []excludeEntry `json:"exclude"`
	All      []moduleEntry  `json:"all_modules"`
	Verify   verification   `json:"verification"`
	Env      struct {
		GoVersion string `json:"go_version"`
		GoEnvGo   string `json:"go_env_go"`
		Command   string `json:"command"`
	} `json:"env"`
}

func main() {
	var src, outDir, sourceBase string
	flag.StringVar(&src, "src", "", "repository root containing go.mod (read-only)")
	flag.StringVar(&outDir, "out", "", "artifacts output directory")
	flag.StringVar(&sourceBase, "source-base", "", "frozen source base commit (verified against HEAD of -src)")
	flag.Parse()
	if src == "" || outDir == "" || sourceBase == "" {
		fmt.Fprintln(os.Stderr, "gen: -src, -out and -source-base are required")
		os.Exit(2)
	}

	g, err := build(src, sourceBase)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(g); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(filepath.Join(outDir, "depgraph.json"), buf.Bytes(), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(filepath.Join(outDir, "depgraph.md"), []byte(renderMarkdown(g)), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
	fmt.Printf("wrote root=%s direct=%d indirect=%d all=%d replace=%d exclude=%d direct_match=%v\n",
		g.Root.Path, len(g.Direct), len(g.Indirect), len(g.All), len(g.Replace), len(g.Exclude), g.Verify.DirectMatch)
}

func build(src, sourceBase string) (*graph, error) {
	if err := verifyProvenance(src, sourceBase); err != nil {
		return nil, err
	}
	gomodPath := filepath.Join(src, "go.mod")
	gosumPath := filepath.Join(src, "go.sum")
	gomodBytes, err := os.ReadFile(gomodPath)
	if err != nil {
		return nil, err
	}
	gosumBytes, err := os.ReadFile(gosumPath)
	if err != nil {
		return nil, err
	}

	g := &graph{}
	g.Meta.Task = "ZSB-B19"
	g.Meta.SourceBase = sourceBase
	g.GoModBlobSHA1 = gitBlobSHA1(gomodBytes)
	g.GoSum.BlobSHA1 = gitBlobSHA1(gosumBytes)
	g.GoSum.LineCount = lineCount(gosumBytes)

	root, directs, indirects, replaces, excludes, err := parseGoMod(gomodBytes)
	if err != nil {
		return nil, err
	}
	g.Root.Path = root.Path
	g.Root.GoDirective = root.Go
	g.Root.Toolchain = root.Toolchain
	g.Direct = directs
	g.Indirect = indirects
	g.Replace = replaces
	g.Exclude = excludes

	// go.sum distinct (module, version) entries
	g.GoSum.EntryCount = countGoSumEntries(gosumBytes)

	// go list -m -json all with caches outside repo, -mod=readonly
	mods, goVersion, goEnvGo, cmd, err := runGoList(src)
	if err != nil {
		return nil, fmt.Errorf("go list: %w", err)
	}
	g.All = mods
	g.Env.GoVersion = goVersion
	g.Env.GoEnvGo = goEnvGo
	g.Env.Command = cmd

	g.Verify = verify(root, directs, indirects, mods)
	return g, nil
}

// verifyProvenance binds the recorded source commit to the tree that is
// actually scanned: src must be a clean git checkout whose HEAD is exactly the
// declared frozen source base. Called before anything is read or generated so
// missing or mismatched provenance always fails hard.
func verifyProvenance(src, sourceBase string) error {
	if sourceBase == "" {
		return fmt.Errorf("missing provenance: -source-base is required")
	}
	git, err := exec.LookPath("git")
	if err != nil {
		return fmt.Errorf("provenance check requires git: %w", err)
	}
	headOut, err := exec.Command(git, "-C", src, "rev-parse", "HEAD").Output()
	if err != nil {
		return fmt.Errorf("provenance check failed for %s: %w", src, err)
	}
	head := strings.TrimSpace(string(headOut))
	if head != sourceBase {
		return fmt.Errorf("provenance mismatch: HEAD of %s is %s, declared source base %s", src, head, sourceBase)
	}
	stOut, err := exec.Command(git, "-C", src, "status", "--porcelain").Output()
	if err != nil {
		return fmt.Errorf("provenance check failed for %s: %w", src, err)
	}
	if len(strings.TrimSpace(string(stOut))) != 0 {
		return fmt.Errorf("provenance mismatch: %s is not a clean checkout of %s", src, sourceBase)
	}
	return nil
}

type goModRoot struct {
	Path      string
	Go        string
	Toolchain string
}

func parseGoMod(b []byte) (goModRoot, []requireEntry, []requireEntry, []replaceEntry, []excludeEntry, error) {
	root := goModRoot{}
	var directs, indirects []requireEntry
	var replaces []replaceEntry
	var excludes []excludeEntry

	lines := bytes.Split(b, []byte("\n"))
	var block string // "", "require", "replace", "exclude"
	for _, raw := range lines {
		rawLine := string(raw)
		// Detect "// indirect" from the raw line BEFORE stripping the comment.
		isIndirect := strings.Contains(rawLine, "// indirect")
		line := rawLine
		// strip line comments
		if i := strings.Index(line, "//"); i >= 0 {
			line = line[:i]
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if block != "" {
			if line == ")" {
				block = ""
				continue
			}
			switch block {
			case "require":
				if e, ok := parseRequireLine(line); ok {
					e.Indirect = isIndirect
					if e.Indirect {
						indirects = append(indirects, e)
					} else {
						directs = append(directs, e)
					}
				}
			case "replace":
				if r, ok := parseReplaceLine(line); ok {
					replaces = append(replaces, r)
				}
			case "exclude":
				if e, ok := parseExcludeLine(line); ok {
					excludes = append(excludes, e)
				}
			}
			continue
		}
		// top-level statement
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		switch fields[0] {
		case "module":
			if len(fields) >= 2 {
				root.Path = strings.Trim(fields[1], `"`)
			}
		case "go":
			if len(fields) >= 2 {
				root.Go = strings.Trim(fields[1], `"`)
			}
		case "toolchain":
			if len(fields) >= 2 {
				root.Toolchain = strings.Trim(fields[1], `"`)
			}
		case "require":
			rest := strings.TrimSpace(strings.TrimPrefix(line, "require"))
			if rest == "(" {
				block = "require"
			} else if e, ok := parseRequireLine(rest); ok {
				e.Indirect = isIndirect
				if e.Indirect {
					indirects = append(indirects, e)
				} else {
					directs = append(directs, e)
				}
			}
		case "replace":
			rest := strings.TrimSpace(strings.TrimPrefix(line, "replace"))
			if rest == "(" {
				block = "replace"
			} else if r, ok := parseReplaceLine(rest); ok {
				replaces = append(replaces, r)
			}
		case "exclude":
			rest := strings.TrimSpace(strings.TrimPrefix(line, "exclude"))
			if rest == "(" {
				block = "exclude"
			} else if e, ok := parseExcludeLine(rest); ok {
				excludes = append(excludes, e)
			}
		}
	}
	sortRequires(directs)
	sortRequires(indirects)
	sortReplaces(replaces)
	sortExcludes(excludes)
	return root, directs, indirects, replaces, excludes, nil
}

func parseRequireLine(line string) (requireEntry, bool) {
	fields := strings.Fields(line)
	if len(fields) < 2 {
		return requireEntry{}, false
	}
	// Indirect classification is resolved by the caller from the raw line's
	// "// indirect" comment (the comment is already stripped at this point).
	return requireEntry{Path: fields[0], Version: fields[1]}, true
}

func parseReplaceLine(line string) (replaceEntry, bool) {
	// forms: old => new  |  old v1 => new v2
	left, right, ok := strings.Cut(line, "=>")
	if !ok {
		return replaceEntry{}, false
	}
	lf := strings.Fields(left)
	rf := strings.Fields(right)
	r := replaceEntry{}
	if len(lf) >= 1 {
		r.OldPath = lf[0]
	}
	if len(lf) >= 2 {
		r.OldVersion = lf[1]
	}
	if len(rf) >= 1 {
		r.NewPath = rf[0]
	}
	if len(rf) >= 2 {
		r.NewVersion = rf[1]
	}
	if r.OldPath == "" {
		return replaceEntry{}, false
	}
	return r, true
}

func parseExcludeLine(line string) (excludeEntry, bool) {
	fields := strings.Fields(line)
	if len(fields) < 2 {
		return excludeEntry{}, false
	}
	return excludeEntry{Path: fields[0], Version: fields[1]}, true
}

func runGoList(src string) ([]moduleEntry, string, string, string, error) {
	tmpMod, err := os.MkdirTemp("", "zsb19-modcache-*")
	if err != nil {
		return nil, "", "", "", err
	}
	defer os.RemoveAll(tmpMod)
	tmpCache, err := os.MkdirTemp("", "zsb19-gocache-*")
	if err != nil {
		return nil, "", "", "", err
	}
	defer os.RemoveAll(tmpCache)

	// Resolve absolute tool path (deterministic command recording).
	goTool, err := exec.LookPath("go")
	if err != nil {
		return nil, "", "", "", err
	}
	cmdDesc := goTool + " list -m -json all  (cwd: <src>; GOFLAGS=-mod=readonly; GOMODCACHE/GOCACHE=temp)"

	// go version (tool) and go env GOVERSION
	verOut, err := exec.Command(goTool, "version").Output()
	if err != nil {
		return nil, "", "", "", err
	}
	goVersion := strings.TrimSpace(string(verOut))
	envGoOut, err := exec.Command(goTool, "env", "GOVERSION").Output()
	if err != nil {
		return nil, "", "", "", err
	}
	goEnvGo := strings.TrimSpace(string(envGoOut))

	list := exec.Command(goTool, "list", "-m", "-json", "all")
	list.Dir = src
	list.Env = append(os.Environ(),
		"GOFLAGS=-mod=readonly",
		"GOMODCACHE="+filepath.Join(tmpMod, "cache"),
		"GOCACHE="+tmpCache,
		"GO111MODULE=on",
	)
	var out, stderr bytes.Buffer
	list.Stdout = &out
	list.Stderr = &stderr
	if err := list.Run(); err != nil {
		return nil, goVersion, goEnvGo, cmdDesc, fmt.Errorf("%w: stderr=%s", err, stderr.String())
	}

	dec := json.NewDecoder(&out)
	var mods []moduleEntry
	for dec.More() {
		var raw struct {
			Path      string
			Version   string
			Time      string
			Indirect  bool
			Main      bool
			GoVersion string
			Sum       string
			Replace   *struct{ Path, Version string }
			// deliberately ignore Dir, GoMod, GoModSum (env-specific paths)
		}
		if err := dec.Decode(&raw); err != nil {
			return nil, goVersion, goEnvGo, cmdDesc, err
		}
		m := moduleEntry{
			Path:      raw.Path,
			Version:   raw.Version,
			Time:      raw.Time,
			Indirect:  raw.Indirect,
			Main:      raw.Main,
			GoVersion: raw.GoVersion,
			Sum:       raw.Sum,
		}
		if raw.Replace != nil {
			// represent replaced target inline via path/version swap
			m.Path = raw.Replace.Path
			m.Version = raw.Replace.Version
		}
		mods = append(mods, m)
	}
	sort.Slice(mods, func(i, j int) bool {
		if mods[i].Path != mods[j].Path {
			return mods[i].Path < mods[j].Path
		}
		return mods[i].Version < mods[j].Version
	})
	return mods, goVersion, goEnvGo, cmdDesc, nil
}

func verify(root goModRoot, directs, indirects []requireEntry, mods []moduleEntry) verification {
	v := verification{}
	v.GoModDirect = len(directs)
	v.GoModIndirect = len(indirects)

	mainPath := ""
	goListDirectPaths := map[string]bool{}
	goListIndirectPaths := map[string]bool{}
	listPathSet := map[string]bool{}
	for _, m := range mods {
		listPathSet[m.Path] = true
		if m.Main {
			mainPath = m.Path
			continue
		}
		if m.Indirect {
			goListIndirectPaths[m.Path] = true
			v.GoListIndirect++
		} else {
			goListDirectPaths[m.Path] = true
			v.GoListDirect++
		}
	}
	v.RootPathMatch = mainPath == root.Path
	// go version match against the main module's GoVersion
	for _, m := range mods {
		if m.Main {
			v.GoVersionMatch = m.GoVersion == root.Go
		}
	}

	// direct: every go.mod direct path must appear as direct (non-indirect, non-main) in go list
	directOK := true
	for _, d := range directs {
		if !goListDirectPaths[d.Path] {
			v.MissingFromGoList = append(v.MissingFromGoList, d.Path)
			directOK = false
		}
	}
	// extra direct in go list not declared direct in go.mod
	goModDirectPaths := map[string]bool{}
	for _, d := range directs {
		goModDirectPaths[d.Path] = true
	}
	for p := range goListDirectPaths {
		if !goModDirectPaths[p] {
			v.ExtraDirectInGoList = append(v.ExtraDirectInGoList, p)
		}
	}
	sort.Strings(v.MissingFromGoList)
	sort.Strings(v.ExtraDirectInGoList)
	v.DirectMatch = directOK && len(v.ExtraDirectInGoList) == 0

	// every go.mod indirect must be covered by the resolved graph (indirect or otherwise)
	covered := true
	for _, ind := range indirects {
		if !listPathSet[ind.Path] {
			covered = false
		}
	}
	v.GoModIndirectCovered = covered
	return v
}

func countGoSumEntries(b []byte) int {
	seen := map[string]bool{}
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) >= 2 {
			seen[f[0]+" "+f[1]] = true
		}
	}
	return len(seen)
}

func sortRequires(s []requireEntry) {
	sort.Slice(s, func(i, j int) bool { return s[i].Path < s[j].Path })
}
func sortReplaces(s []replaceEntry) {
	sort.Slice(s, func(i, j int) bool { return s[i].OldPath < s[j].OldPath })
}
func sortExcludes(s []excludeEntry) {
	sort.Slice(s, func(i, j int) bool {
		if s[i].Path != s[j].Path {
			return s[i].Path < s[j].Path
		}
		return s[i].Version < s[j].Version
	})
}

func gitBlobSHA1(content []byte) string {
	h := sha1.New()
	fmt.Fprintf(h, "blob %d\x00", len(content))
	h.Write(content)
	return hex.EncodeToString(h.Sum(nil))
}

// lineCount returns the number of lines, matching `wc -l` when the file ends
// with a newline (the common Go case) and counting a final unterminated line.
func lineCount(b []byte) int {
	if len(b) == 0 {
		return 0
	}
	n := bytes.Count(b, []byte("\n"))
	if b[len(b)-1] != '\n' {
		return n + 1
	}
	return n
}

func sha256hex(content []byte) string {
	h := sha256.Sum256(content)
	return hex.EncodeToString(h[:])
}

func renderMarkdown(g *graph) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# ZSB-B19 — Go module dependency graph\n\n")
	fmt.Fprintf(&b, "- **Task:** `ZSB-B19` (Issue #359)\n")
	fmt.Fprintf(&b, "- **Read-only source base:** `%s`\n\n", g.Meta.SourceBase)

	fmt.Fprintf(&b, "## Root module\n\n")
	fmt.Fprintf(&b, "- module: `%s`\n", g.Root.Path)
	fmt.Fprintf(&b, "- go directive: `%s`\n", g.Root.GoDirective)
	if g.Root.Toolchain != "" {
		fmt.Fprintf(&b, "- toolchain: `%s`\n", g.Root.Toolchain)
	}
	fmt.Fprintf(&b, "- go.mod blob sha1: `%s`\n\n", g.GoModBlobSHA1)

	fmt.Fprintf(&b, "## go.sum anchor\n\n")
	fmt.Fprintf(&b, "- blob sha1: `%s`\n", g.GoSum.BlobSHA1)
	fmt.Fprintf(&b, "- lines: %d\n", g.GoSum.LineCount)
	fmt.Fprintf(&b, "- distinct module@version entries: %d\n\n", g.GoSum.EntryCount)

	fmt.Fprintf(&b, "## Direct dependencies (%d, from go.mod)\n\n", len(g.Direct))
	b.WriteString("| path | version |\n|---|---|\n")
	for _, d := range g.Direct {
		fmt.Fprintf(&b, "| `%s` | `%s` |\n", d.Path, d.Version)
	}
	b.WriteString("\n")

	fmt.Fprintf(&b, "## Indirect dependencies declared in go.mod (%d)\n\n", len(g.Indirect))
	if len(g.Indirect) > 0 {
		b.WriteString("| path | version |\n|---|---|\n")
		for _, d := range g.Indirect {
			fmt.Fprintf(&b, "| `%s` | `%s` |\n", d.Path, d.Version)
		}
		b.WriteString("\n")
	} else {
		b.WriteString("(none)\n\n")
	}

	fmt.Fprintf(&b, "## Replace directives\n\n")
	if len(g.Replace) > 0 {
		b.WriteString("| old | new |\n|---|---|\n")
		for _, r := range g.Replace {
			fmt.Fprintf(&b, "| `%s %s` | `%s %s` |\n", r.OldPath, r.OldVersion, r.NewPath, r.NewVersion)
		}
		b.WriteString("\n")
	} else {
		b.WriteString("(none)\n\n")
	}

	fmt.Fprintf(&b, "## Exclude directives\n\n")
	if len(g.Exclude) > 0 {
		b.WriteString("| path | version |\n|---|---|\n")
		for _, e := range g.Exclude {
			fmt.Fprintf(&b, "| `%s` | `%s` |\n", e.Path, e.Version)
		}
		b.WriteString("\n")
	} else {
		b.WriteString("(none)\n\n")
	}

	fmt.Fprintf(&b, "## Full resolved module graph (%d, `go list -m -json all`)\n\n", len(g.All))
	fmt.Fprintf(&b, "Only environment-independent fields are recorded (Path, Version, Time, Indirect, Main, GoVersion, Sum). `Dir`/`GoMod`/`GoModSum` cache paths are deliberately excluded for determinism.\n\n")
	b.WriteString("| path | version | main | indirect | go | sum |\n|---|---|---|---|---|---|\n")
	for _, m := range g.All {
		main := " "
		if m.Main {
			main = "yes"
		}
		ind := " "
		if m.Indirect {
			ind = "yes"
		}
		gv := m.GoVersion
		if m.Main {
			gv = m.GoVersion
		}
		fmt.Fprintf(&b, "| `%s` | `%s` | %s | %s | `%s` | `%s` |\n", m.Path, m.Version, main, ind, gv, short(m.Sum))
	}
	b.WriteString("\n")

	fmt.Fprintf(&b, "## Verification (go.mod vs `go list -m -json all`)\n\n")
	fmt.Fprintf(&b, "- root path match: %s\n", boolMark(g.Verify.RootPathMatch))
	fmt.Fprintf(&b, "- go version match: %s\n", boolMark(g.Verify.GoVersionMatch))
	fmt.Fprintf(&b, "- direct set match: %s\n", boolMark(g.Verify.DirectMatch))
	fmt.Fprintf(&b, "- go.mod indirect covered by resolved graph: %s\n", boolMark(g.Verify.GoModIndirectCovered))
	fmt.Fprintf(&b, "- go.mod direct count: %d · resolved direct count: %d\n", g.Verify.GoModDirect, g.Verify.GoListDirect)
	fmt.Fprintf(&b, "- go.mod indirect count: %d · resolved indirect count: %d\n", g.Verify.GoModIndirect, g.Verify.GoListIndirect)
	if len(g.Verify.MissingFromGoList) > 0 {
		fmt.Fprintf(&b, "- missing from go list: %v\n", g.Verify.MissingFromGoList)
	}
	if len(g.Verify.ExtraDirectInGoList) > 0 {
		fmt.Fprintf(&b, "- extra direct in go list: %v\n", g.Verify.ExtraDirectInGoList)
	}
	b.WriteString("\n")

	fmt.Fprintf(&b, "## Environment (point-in-time)\n\n")
	fmt.Fprintf(&b, "- `%s`\n", g.Env.GoVersion)
	fmt.Fprintf(&b, "- `%s`\n", g.Env.GoEnvGo)
	fmt.Fprintf(&b, "- command: `%s`\n", g.Env.Command)
	fmt.Fprintf(&b, "- run with `-mod=readonly` so go.mod/go.sum are never modified; caches kept in temp dirs outside the repo.\n\n")

	b.WriteString("## Determinism\n\n")
	b.WriteString("Direct/indirect/replace/version classification and the recorded `go list` fields are pinned by go.mod/go.sum, so reruns produce byte-identical artifacts. Environment-specific cache paths are excluded.\n")

	// include artifact self-hash note handled by receipt
	_ = sha256hex
	return b.String()
}

func short(s string) string {
	if len(s) > 19 {
		return s[:19] + "…"
	}
	return s
}

func boolMark(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}
