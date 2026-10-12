package systemops

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const kernelDefaultDropIn = "/etc/default/grub.d/zz-xui-kernel-default.cfg"
const kernelDefaultMarker = "# XUI managed kernel default. Other GRUB settings and grubenv are preserved."

// These commands read actual inputs without sourcing user shell configuration
// or generating a menu. Base64 keeps binary grubenv and file boundaries exact.
const kernelDefaultFilesCommand = `LC_ALL=C sh -c '
set -eu
if [ ! -f /boot/grub/grub.cfg ]; then printf "unsupported\tgrub_not_configured\n"; exit 0; fi
for tool in grub-mkconfig update-grub grub-editenv grub-script-check grub-mkrelpath dpkg-query sha256sum base64; do
  if ! command -v "$tool" >/dev/null; then printf "unsupported\tgrub_tooling_missing\n"; exit 0; fi
done
emit() { printf "%s\t" "$1"; base64 -w0; printf "\n"; }
for file in /boot/grub/grub.cfg /boot/grub/grubenv /boot/grub/custom.cfg /etc/default/grub /etc/default/grub.d/*.cfg /etc/grub.d/* /usr/sbin/grub-mkconfig /usr/sbin/update-grub /usr/share/grub/grub-mkconfig_lib /var/lib/dpkg/info/grub-common.md5sums /var/lib/dpkg/info/grub2-common.md5sums; do
  if [ -f "$file" ]; then
    emit "file:$file" < "$file"
    stat -c "%a" -- "$file" | emit "mode:$file"
    if [ -L "$file" ]; then readlink -- "$file" | emit "link:$file"; fi
  fi
done
value=$(dpkg-query -W -f="\${Conffiles}\n" grub-common); printf "%s" "$value" | emit conffiles
if [ -s /boot/grub/grubenv ]; then value=$(grub-editenv /boot/grub/grubenv list); printf "%s" "$value" | emit env; fi
grub-script-check /boot/grub/grub.cfg >&2
'`

const kernelDefaultPackagesCommand = "LC_ALL=C dpkg-query -W -f='${Package}\t${Version}\t${Architecture}\t${db:Status-Status}\n'"

type KernelDefaultInstalled struct {
	KernelSelection
	Status  string `json:"status"`
	Release string `json:"release"`
}

type KernelDefaultEntry struct {
	EntryID string          `json:"entry_id"`
	Title   string          `json:"title"`
	Release string          `json:"release"`
	Package KernelSelection `json:"package"`
}

type KernelDefaultObservation struct {
	Selector string `json:"selector"`
	EntryID  string `json:"entry_id"`
	Title    string `json:"title"`
	Release  string `json:"release"`
	Mode     string `json:"mode"`
}

type KernelDefaultState struct {
	NodeID         string                    `json:"node_id"`
	Status         string                    `json:"status"`
	Reason         string                    `json:"reason,omitempty"`
	Snapshot       *string                   `json:"snapshot"`
	Installed      []KernelDefaultInstalled  `json:"installed"`
	Entries        []KernelDefaultEntry      `json:"entries"`
	Default        *KernelDefaultObservation `json:"default"`
	NextEntry      *KernelDefaultObservation `json:"next_entry"`
	PrevSavedEntry *string                   `json:"prev_saved_entry"`
	SaveDefault    bool                      `json:"save_default"`
	ObservedAt     time.Time                 `json:"observed_at"`
}

type KernelDefaultReader struct {
	nodes  AptNodeReader
	runner CommandRunner
}

func NewKernelDefaultReader(nodes AptNodeReader, runner CommandRunner) *KernelDefaultReader {
	return &KernelDefaultReader{nodes: nodes, runner: runner}
}

type kernelDefaultRead struct {
	state  KernelDefaultState
	inputs map[string][]byte
	files  map[string][]byte
	images map[string]KernelDefaultInstalled
	menu   *grubMenu
}

func (r *KernelDefaultReader) GetKernelDefault(ctx context.Context, nodeID string) (KernelDefaultState, error) {
	read, err := r.read(ctx, nodeID)
	return read.state, err
}

func (r *KernelDefaultReader) read(ctx context.Context, nodeID string) (kernelDefaultRead, error) {
	read := kernelDefaultRead{state: KernelDefaultState{NodeID: nodeID, Status: "unsupported", Installed: []KernelDefaultInstalled{}, Entries: []KernelDefaultEntry{}, ObservedAt: time.Now().UTC()}, inputs: map[string][]byte{}}
	if nodeID == "" {
		return read, derrors.New(derrors.CodeInvalid, "kernel default node ID is invalid")
	}
	if r == nil || r.nodes == nil || r.runner == nil {
		return read, derrors.New(derrors.CodeUnavailable, "kernel default reader is unavailable")
	}
	if _, err := r.nodes.Get(ctx, nodeID); err != nil {
		return read, err
	}
	run := func(command string) ([]byte, error) {
		result, err := r.runner.Run(ctx, nodeID, command, nil)
		if err == nil && result.ExitCode != 0 {
			err = fmt.Errorf("read command exited %d", result.ExitCode)
		}
		if err != nil {
			return nil, kernelDefaultError(err)
		}
		read.inputs[command] = result.Stdout
		return result.Stdout, nil
	}
	osRelease, err := run(osReleaseCommand)
	if err != nil {
		return read, err
	}
	id, version, err := parseOSRelease(osRelease)
	if err != nil {
		return read, kernelDefaultError(err)
	}
	if id != "debian" || (version != "12" && version != "13") {
		read.state.Reason = "unsupported_os"
		return read, nil
	}
	architecture, err := run(kernelNativeArchitectureCommand)
	if err != nil {
		return read, err
	}
	arch, err := oneToken(architecture)
	if err != nil {
		return read, kernelDefaultError(err)
	}
	if arch != "amd64" && arch != "arm64" {
		read.state.Reason = "unsupported_architecture"
		return read, nil
	}
	packages, err := run(kernelDefaultPackagesCommand)
	if err != nil {
		return read, err
	}
	for _, line := range strings.Split(strings.TrimSuffix(string(packages), "\n"), "\n") {
		fields := strings.Split(line, "\t")
		if len(fields) != 4 {
			return read, kernelDefaultError(errors.New("installed package output is malformed"))
		}
		selection := KernelSelection{fields[0], fields[1], fields[2]}
		if selection.Valid() && fields[2] == arch && fields[3] == "installed" {
			read.state.Installed = append(read.state.Installed, KernelDefaultInstalled{KernelSelection: selection, Status: fields[3]})
		}
	}
	filesRaw, err := run(kernelDefaultFilesCommand)
	if err != nil {
		return read, err
	}
	if bytes.HasPrefix(filesRaw, []byte("unsupported\t")) {
		read.state.Reason = strings.TrimSuffix(strings.TrimPrefix(string(filesRaw), "unsupported\t"), "\n")
		return read, nil
	}
	files := map[string][]byte{}
	for _, line := range strings.Split(strings.TrimSuffix(string(filesRaw), "\n"), "\n") {
		name, value, ok := strings.Cut(line, "\t")
		if !ok {
			return read, kernelDefaultError(errors.New("GRUB input framing is malformed"))
		}
		decoded, err := base64.StdEncoding.DecodeString(value)
		if err != nil {
			return read, kernelDefaultError(err)
		}
		files[name] = decoded
	}
	images := map[string]KernelDefaultInstalled{}
	read.files, read.images = files, images
	for i := range read.state.Installed {
		installed := &read.state.Installed[i]
		listed, err := run("LC_ALL=C dpkg-query -L -- " + quoteGRUBShell(installed.Name+":"+installed.Architecture))
		if err != nil {
			return read, err
		}
		var image string
		for _, file := range strings.Split(string(listed), "\n") {
			if !kernelImagePath.MatchString(file) {
				continue
			}
			if image != "" {
				read.state.Reason = "ambiguous_package_image"
				return read, nil
			}
			image = file
		}
		if image == "" {
			read.state.Reason = "package_image_missing"
			return read, nil
		}
		imageData, err := run("LC_ALL=C sh -c " + quoteGRUBShell("set -eu; test -s "+quoteGRUBShell(image)+"; grub-mkrelpath "+quoteGRUBShell(image)+"; sha256sum -- "+quoteGRUBShell(image)))
		if err != nil {
			return read, err
		}
		lines := strings.Split(strings.TrimSuffix(string(imageData), "\n"), "\n")
		if len(lines) != 2 || !strings.HasPrefix(lines[0], "/") {
			return read, kernelDefaultError(errors.New("image path read is malformed"))
		}
		installed.Release = strings.TrimPrefix(path.Base(image), "vmlinuz-")
		if _, exists := images[lines[0]]; exists {
			read.state.Reason = "ambiguous_package_image"
			return read, nil
		}
		images[lines[0]] = *installed
	}
	read.menu, read.state.Reason = parseGRUBMenu(files["file:/boot/grub/grub.cfg"], images)
	if read.state.Reason != "" {
		return read, nil
	}
	read.state.Entries = read.menu.entries
	read.state.SaveDefault = read.menu.saveDefault
	env, err := parseGRUBEnvironment(files["env"])
	if err != nil {
		read.state.Reason = "invalid_grubenv"
		return read, nil
	}
	if prev := env["prev_saved_entry"]; prev != "" {
		read.state.PrevSavedEntry = &prev
	}
	selector, mode := read.menu.selector, "fixed"
	if selector == "${saved_entry}" {
		selector, mode = env["saved_entry"], "saved"
	}
	read.state.Default = read.menu.observe(selector, mode)
	if next := env["next_entry"]; next != "" {
		read.state.NextEntry = read.menu.observe(next, "once")
		if read.state.NextEntry == nil {
			read.state.Reason = "next_entry_unresolved"
		}
	}
	if read.state.Default == nil {
		read.state.Reason = "default_unresolved"
	}
	if read.state.Reason == "" {
		read.state.Reason = checkGRUBInputs(files)
	}
	if read.state.Reason == "" && len(read.state.Entries) == 0 {
		read.state.Reason = "no_selectable_entries"
	}
	if read.state.Reason == "" {
		read.state.Status = "ready"
		fingerprint := fingerprintGRUB(read.inputs)
		read.state.Snapshot = &fingerprint
	}
	return read, nil
}

var kernelImagePath = regexp.MustCompile(`^/(boot/)?vmlinuz-[0-9][A-Za-z0-9+._-]*$`)
var kernelDefaultID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9+._:-]*(>[A-Za-z0-9][A-Za-z0-9+._:-]*)*$`)

func quoteGRUBShell(value string) string { return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'" }

func fingerprintGRUB(inputs map[string][]byte) string {
	keys := make([]string, 0, len(inputs))
	for key := range inputs {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	hash := sha256.New()
	for _, key := range keys {
		fmt.Fprintf(hash, "%d:%s%d:", len(key), key, len(inputs[key]))
		hash.Write(inputs[key])
	}
	return hex.EncodeToString(hash.Sum(nil))
}

func checkGRUBInputs(files map[string][]byte) string {
	for _, file := range []string{"/etc/grub.d/00_header", "/etc/grub.d/10_linux", "/usr/sbin/grub-mkconfig", "/usr/share/grub/grub-mkconfig_lib", "/usr/sbin/update-grub"} {
		checksumFile := "file:/var/lib/dpkg/info/grub-common.md5sums"
		if file == "/usr/sbin/update-grub" {
			checksumFile = "file:/var/lib/dpkg/info/grub2-common.md5sums"
		}
		sum := md5.Sum(files["file:"+file])
		expected := hex.EncodeToString(sum[:]) + "  " + strings.TrimPrefix(file, "/")
		matched := strings.Contains("\n"+string(files[checksumFile])+"\n", "\n"+expected+"\n")
		if strings.HasPrefix(file, "/etc/") {
			matched = strings.Contains(string(files["conffiles"]), " "+file+" "+hex.EncodeToString(sum[:]))
		}
		if len(files["file:"+file]) == 0 || !matched {
			return "nonstandard_grub_tools"
		}
	}
	if len(files["file:/boot/grub/custom.cfg"]) > 0 {
		return "custom_config_unsupported"
	}
	for key, content := range files {
		if !strings.HasPrefix(key, "file:/etc/grub.d/") || strings.HasSuffix(key, "/README") {
			continue
		}
		mode, _ := strconv.ParseUint(strings.TrimSpace(string(files["mode:"+strings.TrimPrefix(key, "file:")])), 8, 32)
		if mode&0111 == 0 {
			continue
		}
		sum := md5.Sum(content)
		if !strings.Contains(string(files["conffiles"]), " "+strings.TrimPrefix(key, "file:")+" "+hex.EncodeToString(sum[:])) {
			return "custom_generator_unsupported"
		}
	}
	if _, exists := files["link:"+kernelDefaultDropIn]; exists {
		return "product_drop_in_conflict"
	}
	if existing, exists := files["file:"+kernelDefaultDropIn]; exists {
		lines := strings.Split(string(existing), "\n")
		if len(lines) != 3 || lines[0] != kernelDefaultMarker || lines[2] != "" || !strings.HasPrefix(lines[1], "GRUB_DEFAULT='") || !strings.HasSuffix(lines[1], "'") || !kernelDefaultID.MatchString(strings.TrimSuffix(strings.TrimPrefix(lines[1], "GRUB_DEFAULT='"), "'")) || string(files["mode:"+kernelDefaultDropIn]) != "644\n" {
			return "product_drop_in_conflict"
		}
	}
	for name := range files {
		if strings.HasPrefix(name, "file:/etc/default/grub.d/") && strings.TrimPrefix(name, "file:") > kernelDefaultDropIn {
			return "later_drop_in_conflict"
		}
	}
	return ""
}

func parseGRUBEnvironment(raw []byte) (map[string]string, error) {
	env := map[string]string{}
	for _, line := range strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n") {
		if line == "" {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok || key == "" {
			return nil, errors.New("malformed environment")
		}
		if _, exists := env[key]; exists {
			return nil, errors.New("duplicate environment variable")
		}
		env[key] = value
	}
	return env, nil
}

type grubMenuEntry struct {
	id, title, image, release, section string
	children                           []*grubMenuEntry
	submenu                            bool
}

type grubMenu struct {
	roots       []*grubMenuEntry
	entries     []KernelDefaultEntry
	selector    string
	saveDefault bool
	sections    map[string]string
	corrections [][2]string
}

var grubDefaultBranch = regexp.MustCompile(`(?m)^if \[ "\$\{next_entry\}" \][ \t]*; then\n[ \t]+set default="\$\{next_entry\}"\n[ \t]+set next_entry=\n[ \t]+save_env next_entry\n[ \t]+set boot_once=true\nelse\n[ \t]+set default="([^"\n]*)"\nfi`)
var grubTitleCorrection = regexp.MustCompile(`^if \[ "x\$default" = ('(?:[^']|'\\'')*') \]; then default=('(?:[^']|'\\'')*'); fi;$`)

// Preserve these exact standard conditional sections without treating the
// firmware entry as an installed kernel or interpreting arbitrary conditions.
const grubFirmwareSection = "if [ \"$grub_platform\" = \"efi\" ]; then\n\tfwsetup --is-supported\n\tif [ \"$?\" = 0 ]; then\n\t\tmenuentry 'UEFI Firmware Settings' $menuentry_id_option 'uefi-firmware' {\n\t\t\tfwsetup\n\t\t}\n\tfi\nfi\n"
const grubBookwormFirmwareSection = "menuentry 'UEFI Firmware Settings' $menuentry_id_option 'uefi-firmware' {\n\tfwsetup\n}\n"
const grubBLISection = "if [ \"$grub_platform\" = \"efi\" ]; then\n  insmod bli\nfi\n"
const grubCustomSection = "if [ -f  ${config_directory}/custom.cfg ]; then\n  source ${config_directory}/custom.cfg\nelif [ -z \"${config_directory}\" -a -f  $prefix/custom.cfg ]; then\n  source $prefix/custom.cfg\nfi\n"

func parseGRUBMenu(raw []byte, images map[string]KernelDefaultInstalled) (*grubMenu, string) {
	menu := &grubMenu{entries: []KernelDefaultEntry{}, sections: map[string]string{}}
	section := ""
	var body strings.Builder
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(line, "### BEGIN ") && strings.HasSuffix(line, " ###") {
			if section != "" {
				return nil, "nonstandard_config"
			}
			section = strings.TrimSuffix(strings.TrimPrefix(line, "### BEGIN "), " ###")
			body.Reset()
		} else if strings.HasPrefix(line, "### END ") {
			if line != "### END "+section+" ###" || section == "" {
				return nil, "nonstandard_config"
			}
			if _, exists := menu.sections[section]; exists {
				return nil, "nonstandard_config"
			}
			menu.sections[section] = body.String()
			section = ""
		} else if section != "" {
			body.WriteString(line + "\n")
		} else if strings.TrimSpace(line) != "" && !strings.HasPrefix(strings.TrimSpace(line), "#") {
			return nil, "nonstandard_config"
		}
	}
	header := menu.sections["/etc/grub.d/00_header"]
	match := grubDefaultBranch.FindStringSubmatch(header)
	if section != "" || len(match) != 2 || strings.Count(header, "set default=") != 2 || !strings.Contains(header, "set saved_entry=\"${prev_saved_entry}\"") {
		return nil, "nonstandard_default"
	}
	menu.selector = match[1]
	if menu.selector != "${saved_entry}" && strings.ContainsAny(menu.selector, "$`\\") {
		return nil, "dynamic_default_unsupported"
	}
	for name, expected := range map[string]string{"/etc/grub.d/30_uefi-firmware": grubFirmwareSection, "/etc/grub.d/25_bli": grubBLISection, "/etc/grub.d/41_custom": grubCustomSection} {
		if body, exists := menu.sections[name]; exists && body != expected && strings.TrimSpace(body) != "" {
			if name == "/etc/grub.d/30_uefi-firmware" && body == grubBookwormFirmwareSection {
				continue
			}
			return nil, "conditional_menu_unsupported"
		}
	}
	var parents []*grubMenuEntry
	var current *grubMenuEntry
	ids := map[string]bool{}
	for _, rawLine := range strings.Split(string(raw), "\n") {
		line := strings.TrimSpace(rawLine)
		if strings.HasPrefix(line, "### BEGIN ") {
			section = strings.TrimSuffix(strings.TrimPrefix(line, "### BEGIN "), " ###")
			continue
		}
		if section == "/etc/grub.d/00_header" || section == "/etc/grub.d/25_bli" || section == "/etc/grub.d/30_uefi-firmware" || section == "/etc/grub.d/41_custom" || line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "if [ \"x$default\" = ") && section == "/etc/grub.d/10_linux" {
			// The standard generator emits only this title compatibility line.
			// Interpret its actual comparison and exclude only these exact bytes
			// when comparing otherwise identical non-header generation output.
			parts := strings.SplitAfter(line, "fi;")
			for _, part := range parts {
				if part == "" {
					continue
				}
				m := grubTitleCorrection.FindStringSubmatch(part)
				if len(m) != 3 {
					return nil, "nonstandard_default"
				}
				old, _ := grubWords(m[1])
				new, _ := grubWords(m[2])
				menu.corrections = append(menu.corrections, [2]string{old[0], new[0]})
			}
			continue
		}
		if strings.Contains(line, "set default=") || strings.Contains(line, "default=") || strings.HasPrefix(line, "configfile ") {
			return nil, "nonstandard_default"
		}
		if strings.HasPrefix(line, "menuentry ") || strings.HasPrefix(line, "submenu ") {
			words, err := grubWords(line)
			if err != nil || len(words) < 3 || words[len(words)-1] != "{" || strings.ContainsAny(words[1], "$`") || current != nil {
				return nil, "dynamic_menu_unsupported"
			}
			entry := &grubMenuEntry{title: words[1], section: section, submenu: words[0] == "submenu"}
			for i := 2; i < len(words)-1; i++ {
				if words[i] == "$menuentry_id_option" || words[i] == "--id" {
					if i+1 >= len(words)-1 {
						return nil, "nonstandard_menu"
					}
					entry.id = words[i+1]
					i++
				} else if strings.HasPrefix(words[i], "--id=") {
					entry.id = strings.TrimPrefix(words[i], "--id=")
				}
			}
			if len(parents) == 0 {
				menu.roots = append(menu.roots, entry)
			} else {
				parent := parents[len(parents)-1]
				parent.children = append(parent.children, entry)
			}
			if entry.submenu {
				parents = append(parents, entry)
			} else {
				current = entry
			}
			continue
		}
		if line == "}" {
			if current != nil {
				fullID, title := grubEntryPath(parents, current)
				if fullID != "" && ids[fullID] {
					return nil, "ambiguous_menu_id"
				}
				ids[fullID] = true
				if pkg, ok := images[current.image]; ok {
					current.release = pkg.Release
					if section == "/etc/grub.d/10_linux" && strings.HasPrefix(current.id, "gnulinux-"+pkg.Release+"-advanced-") && kernelDefaultID.MatchString(fullID) {
						menu.entries = append(menu.entries, KernelDefaultEntry{fullID, title, pkg.Release, pkg.KernelSelection})
					}
				} else if section == "/etc/grub.d/10_linux" {
					return nil, "menu_image_unmatched"
				}
				current = nil
			} else if len(parents) > 0 {
				parents = parents[:len(parents)-1]
			}
			continue
		}
		if current != nil {
			if line == "savedefault" && !strings.Contains(current.id, "-recovery-") {
				menu.saveDefault = true
			}
			if strings.HasPrefix(line, "linux\t") || strings.HasPrefix(line, "linux ") {
				words, err := grubWords(line)
				if err != nil || len(words) < 2 || current.image != "" || !strings.HasPrefix(words[1], "/") || strings.ContainsAny(words[1], "$`") {
					return nil, "dynamic_image_unsupported"
				}
				current.image = words[1]
			}
		} else if strings.HasPrefix(line, "if ") {
			return nil, "conditional_menu_unsupported"
		}
		if strings.HasPrefix(line, "source ") && section != "/etc/grub.d/41_custom" {
			return nil, "custom_config_unsupported"
		}
	}
	if current != nil || len(parents) != 0 || len(menu.roots) == 0 {
		return nil, "nonstandard_menu"
	}
	return menu, ""
}

// grubWords handles the literal quoting used by standard 10_linux. It does
// not evaluate variables or act as a general GRUB interpreter.
func grubWords(line string) ([]string, error) {
	var words []string
	var word strings.Builder
	quote := byte(0)
	started := false
	for i := 0; i < len(line); i++ {
		c := line[i]
		if c == '\\' && quote != '\'' {
			if i+1 == len(line) {
				return nil, errors.New("unfinished escape")
			}
			i++
			word.WriteByte(line[i])
			started = true
		} else if quote != 0 {
			if c == quote {
				quote = 0
			} else {
				word.WriteByte(c)
			}
		} else if c == '\'' || c == '"' {
			quote, started = c, true
		} else if c == ' ' || c == '\t' {
			if started {
				words = append(words, word.String())
				word.Reset()
				started = false
			}
		} else {
			word.WriteByte(c)
			started = true
		}
	}
	if quote != 0 {
		return nil, errors.New("unfinished quote")
	}
	if started {
		words = append(words, word.String())
	}
	return words, nil
}

func grubEntryPath(parents []*grubMenuEntry, entry *grubMenuEntry) (string, string) {
	var ids, titles []string
	for _, e := range append(append([]*grubMenuEntry{}, parents...), entry) {
		ids = append(ids, strings.ReplaceAll(e.id, ">", ">>"))
		titles = append(titles, strings.ReplaceAll(e.title, ">", ">>"))
	}
	return strings.Join(ids, ">"), strings.Join(titles, ">")
}

func grubSelectorParts(selector string) []string {
	var parts []string
	var part strings.Builder
	for i := 0; i < len(selector); i++ {
		if selector[i] == '>' {
			if i+1 < len(selector) && selector[i+1] == '>' {
				i++
				part.WriteByte('>')
			} else {
				parts = append(parts, part.String())
				part.Reset()
			}
		} else {
			part.WriteByte(selector[i])
		}
	}
	return append(parts, part.String())
}

func (m *grubMenu) observe(selector, mode string) *KernelDefaultObservation {
	original := selector
	for _, correction := range m.corrections {
		if "x"+selector == correction[0] {
			selector = correction[1]
		}
	}
	parts := grubSelectorParts(selector)
	entries := m.roots
	var parents []*grubMenuEntry
	for level := 0; ; level++ {
		if len(entries) == 0 || level >= len(parts) || parts[level] == "" {
			return nil
		}
		var chosen *grubMenuEntry
		// GRUB parses a numeric prefix in base 0 before trying title/ID.
		value := parts[level]
		base, start := 10, 0
		if strings.HasPrefix(value, "0x") || strings.HasPrefix(value, "0X") {
			base, start = 16, 2
		} else if strings.HasPrefix(value, "0") {
			base = 8
		}
		end := start
		for end < len(value) && strings.ContainsRune("0123456789abcdef"[:base], rune(strings.ToLower(value[end : end+1])[0])) {
			end++
		}
		if end > start {
			n, err := strconv.ParseUint(value[start:end], base, 32)
			if err == nil && int(n) < len(entries) {
				chosen = entries[n]
			}
		} else {
			for _, entry := range entries {
				if entry.id == value || entry.title == value {
					if chosen != nil {
						return nil
					}
					chosen = entry
				}
			}
		}
		if chosen == nil {
			return nil
		}
		if !chosen.submenu {
			if chosen.release == "" || chosen.section != "/etc/grub.d/10_linux" {
				return nil
			}
			id, title := grubEntryPath(parents, chosen)
			return &KernelDefaultObservation{original, id, title, chosen.release, mode}
		}
		parents = append(parents, chosen)
		entries = chosen.children
		if level+1 == len(parts) {
			parts = append(parts, "0")
		}
	}
}

func sameGRUBGeneration(before, after *grubMenu) bool {
	if before == nil || after == nil || len(before.sections) != len(after.sections) {
		return false
	}
	for name, value := range before.sections {
		other, exists := after.sections[name]
		if !exists {
			return false
		}
		if name == "/etc/grub.d/00_header" {
			value = strings.Replace(value, "set default=\""+before.selector+"\"", "set default=\"XUI_DEFAULT\"", 1)
			other = strings.Replace(other, "set default=\""+after.selector+"\"", "set default=\"XUI_DEFAULT\"", 1)
		}
		if name == "/etc/grub.d/10_linux" {
			strip := func(source string) string {
				var result strings.Builder
				for _, line := range strings.Split(source, "\n") {
					if strings.HasPrefix(line, "if [ \"x$default\" = ") {
						continue // already validated by parseGRUBMenu
					}
					result.WriteString(line + "\n")
				}
				return result.String()
			}
			value, other = strip(value), strip(other)
		}
		if !bytes.Equal([]byte(value), []byte(other)) {
			return false
		}
	}
	return true
}

func kernelDefaultError(cause error) error {
	return derrors.New(derrors.CodeUnavailable, "kernel default state could not be read").WithOp("systemops.KernelDefaultReader").WithWrap(kernelDefaultCause{cause})
}

type kernelDefaultCause struct{ cause error }

func (c kernelDefaultCause) Error() string { return "kernel default read failed" }
func (c kernelDefaultCause) Unwrap() error { return c.cause }
