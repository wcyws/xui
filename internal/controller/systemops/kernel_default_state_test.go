package systemops

import (
	"context"
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"testing"

	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
)

const defaultTestRelease = "6.12.94+deb13-cloud-amd64"

func defaultTestImages() map[string]KernelDefaultInstalled {
	return map[string]KernelDefaultInstalled{"/boot/vmlinuz-" + defaultTestRelease: {KernelSelection: KernelSelection{"linux-image-" + defaultTestRelease, "6.12.94-1", "amd64"}, Status: "installed", Release: defaultTestRelease}}
}

func defaultTestConfig(selector string, submenu bool) string {
	header := `if [ "${next_entry}" ] ; then
   set default="${next_entry}"
   set next_entry=
   save_env next_entry
   set boot_once=true
else
   set default="` + selector + `"
fi
if [ "${prev_saved_entry}" ]; then
  set saved_entry="${prev_saved_entry}"
  save_env saved_entry
  set prev_saved_entry=
  save_env prev_saved_entry
  set boot_once=true
fi
`
	entry := func(title, id string, save bool) string {
		saved := ""
		if save {
			saved = " savedefault\n"
		}
		return "menuentry '" + title + "' $menuentry_id_option '" + id + "' {\n" + saved + " linux /boot/vmlinuz-" + defaultTestRelease + " root=UUID=test ro quiet\n initrd /boot/initrd.img-" + defaultTestRelease + "\n}\n"
	}
	linux := "function gfxmode {\n set gfxpayload=\"${1}\"\n}\n"
	if submenu {
		linux += entry("Debian GNU/Linux", "gnulinux-simple-test", true) + "submenu 'Advanced options for Debian GNU/Linux' $menuentry_id_option 'gnulinux-advanced-test' {\n"
	}
	linux += entry("Debian GNU/Linux, with Linux "+defaultTestRelease, "gnulinux-"+defaultTestRelease+"-advanced-test", true)
	linux += entry("Debian GNU/Linux, with Linux "+defaultTestRelease+" (recovery mode)", "gnulinux-"+defaultTestRelease+"-recovery-test", false)
	if submenu {
		linux += "}\n"
	}
	section := func(name, body string) string {
		return "### BEGIN /etc/grub.d/" + name + " ###\n" + body + "### END /etc/grub.d/" + name + " ###\n"
	}
	return section("00_header", header) + section("10_linux", linux) + section("25_bli", grubBLISection) + section("30_uefi-firmware", grubFirmwareSection) + section("41_custom", grubCustomSection)
}

func TestGRUBStandardSelectorsAndCandidatePaths(t *testing.T) {
	for _, submenu := range []bool{true, false} {
		menu, reason := parseGRUBMenu([]byte(defaultTestConfig("0", submenu)), defaultTestImages())
		if reason != "" || len(menu.entries) != 1 || !menu.saveDefault {
			t.Fatalf("submenu=%v: menu=%+v reason=%s", submenu, menu, reason)
		}
		entry := menu.entries[0]
		if submenu != strings.Contains(entry.EntryID, ">") || strings.Contains(entry.EntryID, "recovery") {
			t.Fatal(entry)
		}
		selectors := []string{entry.EntryID, entry.Title}
		if submenu {
			selectors = append(selectors, "1>0", "0x1>00", "gnulinux-advanced-test")
		} else {
			selectors = append(selectors, "0", "0x0", "00")
		}
		for _, selector := range selectors {
			got := menu.observe(selector, "fixed")
			if got == nil || got.EntryID != entry.EntryID || got.Release != defaultTestRelease {
				t.Fatalf("selector=%q: %+v", selector, got)
			}
		}
		for _, selector := range []string{"unknown", "99", "uefi-firmware"} {
			if got := menu.observe(selector, "fixed"); got != nil {
				t.Fatalf("unsupported selector %q became %+v", selector, got)
			}
		}
	}
}

func TestGRUBBookwormStandardFirmwareIsPreserved(t *testing.T) {
	raw := strings.Replace(defaultTestConfig("0", true), grubFirmwareSection, grubBookwormFirmwareSection, 1)
	reader := NewKernelDefaultReader(defaultReadNodes{}, &defaultReadRunner{config: raw})
	state, err := reader.GetKernelDefault(context.Background(), "node")
	if err != nil || state.Status != "ready" || len(state.Entries) != 1 {
		t.Fatalf("standard Bookworm firmware: %+v %v", state, err)
	}
	before, reason := parseGRUBMenu([]byte(raw), defaultTestImages())
	after, nextReason := parseGRUBMenu([]byte(strings.Replace(raw, `set default="0"`, `set default="`+state.Entries[0].EntryID+`"`, 1)), defaultTestImages())
	if reason != "" || nextReason != "" || !sameGRUBGeneration(before, after) || after.sections["/etc/grub.d/30_uefi-firmware"] != grubBookwormFirmwareSection {
		t.Fatal("standard firmware was not preserved")
	}
	changed := strings.Replace(raw, "\tfwsetup\n", "\treboot\n", 1)
	if _, reason := parseGRUBMenu([]byte(changed), defaultTestImages()); reason != "conditional_menu_unsupported" {
		t.Fatalf("unknown firmware command accepted: %s", reason)
	}
	if before.observe("uefi-firmware", "fixed") != nil || before.observe("2", "fixed") != nil {
		t.Fatal("firmware was treated as an installed kernel")
	}
}

func TestGRUBOnlyStandardTitleCorrectionMayChange(t *testing.T) {
	raw := defaultTestConfig("Debian GNU/Linux, with Linux "+defaultTestRelease, true)
	menu, reason := parseGRUBMenu([]byte(raw), defaultTestImages())
	if reason != "" {
		t.Fatal(reason)
	}
	target := menu.entries[0]
	correction := "if [ \"x$default\" = 'Debian GNU/Linux, with Linux " + defaultTestRelease + "' ]; then default='" + target.Title + "'; fi;\n"
	raw = strings.Replace(raw, "### BEGIN /etc/grub.d/10_linux ###\n", "### BEGIN /etc/grub.d/10_linux ###\n"+correction, 1)
	before, reason := parseGRUBMenu([]byte(raw), defaultTestImages())
	if reason != "" || before.observe(before.selector, "fixed") != nil {
		t.Fatalf("title correction reason=%s", reason)
	}
	// The actual generator compares x$default with the unprefixed old title.
	// That compatibility line does not make an unqualified submenu title valid.
	reader := NewKernelDefaultReader(defaultReadNodes{}, &defaultReadRunner{config: raw})
	state, err := reader.GetKernelDefault(context.Background(), "node")
	if err != nil || state.Status != "unsupported" || state.Reason != "default_unresolved" {
		t.Fatalf("actual legacy title: %+v %v", state, err)
	}
	after, reason := parseGRUBMenu([]byte(defaultTestConfig(target.EntryID, true)), defaultTestImages())
	if reason != "" || !sameGRUBGeneration(before, after) {
		t.Fatalf("standard correction cannot disappear: %s", reason)
	}
	changed, reason := parseGRUBMenu([]byte(strings.Replace(defaultTestConfig(target.EntryID, true), "ro quiet", "ro debug", 1)), defaultTestImages())
	if reason != "" || sameGRUBGeneration(before, changed) {
		t.Fatal("kernel parameters were hidden by title correction comparison")
	}
	for _, mutation := range []string{
		strings.Replace(raw, correction, "if [ \"x$default\" = 'xold' ]; then default='other'; reboot; fi;\n", 1),
		strings.Replace(raw, grubFirmwareSection, "if [ unknown ]; then\n menuentry 'Custom' --id 'custom' {\n reboot\n}\nfi\n", 1),
		raw + "set default=0\n",
	} {
		if _, reason := parseGRUBMenu([]byte(mutation), defaultTestImages()); reason == "" {
			t.Fatal("custom/default mutation accepted")
		}
	}
}

type defaultReadNodes struct{}

func (defaultReadNodes) Get(context.Context, string) (domainnodes.Node, error) {
	return domainnodes.Node{ID: "node"}, nil
}

type defaultReadRunner struct {
	config, env string
	files       map[string][]byte
	commands    []string
	missing     string
	readErr     error
}

func defaultTestFiles(config, env string) map[string][]byte {
	files := map[string][]byte{"file:/boot/grub/grub.cfg": []byte(config), "file:/boot/grub/grubenv": []byte("raw:" + env), "env": []byte(env), "file:/etc/default/grub": []byte("GRUB_DEFAULT=saved\n")}
	for _, name := range []string{"/etc/grub.d/00_header", "/etc/grub.d/10_linux", "/usr/sbin/grub-mkconfig", "/usr/share/grub/grub-mkconfig_lib", "/usr/sbin/update-grub"} {
		content := []byte("official test bytes " + name)
		files["file:"+name] = content
		sum := md5.Sum(content)
		if strings.HasPrefix(name, "/etc/") {
			files["conffiles"] = append(files["conffiles"], []byte(" "+name+" "+hex.EncodeToString(sum[:])+"\n")...)
		} else {
			key := "file:/var/lib/dpkg/info/grub-common.md5sums"
			if name == "/usr/sbin/update-grub" {
				key = "file:/var/lib/dpkg/info/grub2-common.md5sums"
			}
			files[key] = append(files[key], []byte(hex.EncodeToString(sum[:])+"  "+strings.TrimPrefix(name, "/")+"\n")...)
		}
	}
	return files
}

func (r *defaultReadRunner) Run(_ context.Context, _ string, command string, _ []byte) (sshtransport.CommandResult, error) {
	r.commands = append(r.commands, command)
	result := sshtransport.CommandResult{}
	if r.readErr != nil {
		return result, r.readErr
	}
	switch command {
	case osReleaseCommand:
		result.Stdout = []byte("ID=debian\nVERSION_ID=13\n")
	case kernelNativeArchitectureCommand:
		result.Stdout = []byte("amd64\n")
	case kernelDefaultPackagesCommand:
		result.Stdout = []byte("linux-image-" + defaultTestRelease + "\t6.12.94-1\tamd64\tinstalled\nlinux-image-amd64\t6.12.94-1\tamd64\tinstalled\nlinux-image-6.12.94-arm64\t6.12.94-1\tarm64\tinstalled\n")
	case kernelDefaultFilesCommand:
		if r.missing != "" {
			result.Stdout = []byte("unsupported\t" + r.missing + "\n")
			break
		}
		files := defaultTestFiles(r.config, r.env)
		for key, value := range r.files {
			files[key] = value
		}
		keys := make([]string, 0, len(files))
		for key := range files {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			value := files[key]
			result.Stdout = append(result.Stdout, []byte(key+"\t"+base64.StdEncoding.EncodeToString(value)+"\n")...)
		}
	case kernelDefaultPreviewCommand:
		result.Stdout = []byte(r.config)
	default:
		if strings.HasPrefix(command, "LC_ALL=C dpkg-query -L") {
			result.Stdout = []byte("/boot/vmlinuz-" + defaultTestRelease + "\n")
		} else if strings.Contains(command, "grub-mkrelpath") {
			result.Stdout = []byte("/boot/vmlinuz-" + defaultTestRelease + "\n" + strings.Repeat("b", 64) + "  /boot/vmlinuz-" + defaultTestRelease + "\n")
		} else {
			return result, fmt.Errorf("unexpected command %q", command)
		}
	}
	return result, nil
}

func TestDefaultReadSeparatesSavedOnceAndPreservesSnapshotInputs(t *testing.T) {
	runner := &defaultReadRunner{config: defaultTestConfig("${saved_entry}", true), env: "saved_entry=gnulinux-simple-test\nnext_entry=1>0\nprev_saved_entry=gnulinux-simple-test\nother=preserved\n"}
	reader := NewKernelDefaultReader(defaultReadNodes{}, runner)
	state, err := reader.GetKernelDefault(context.Background(), "node")
	if err != nil || state.Status != "ready" || state.Snapshot == nil || len(state.Installed) != 1 || state.Default.Mode != "saved" || state.NextEntry.Mode != "once" || state.PrevSavedEntry == nil {
		t.Fatalf("state=%+v err=%v", state, err)
	}
	// Input bytes, including unrelated env, invalidate the confirmation.
	runner.env = strings.Replace(runner.env, "other=preserved", "other=changed", 1)
	changed, err := reader.GetKernelDefault(context.Background(), "node")
	if err != nil || *changed.Snapshot == *state.Snapshot {
		t.Fatal("changed environment did not invalidate snapshot")
	}
	for _, command := range runner.commands {
		if command == kernelDefaultPreviewCommand || command == kernelDefaultGenerateCommand || strings.Contains(command, "grub-editenv /boot/grub/grubenv set") {
			t.Fatal("GET generated or changed configuration")
		}
	}
	for _, reason := range []string{"grub_tooling_missing", "grub_not_configured"} {
		runner.missing = reason
		state, err := reader.GetKernelDefault(context.Background(), "node")
		if err != nil || state.Status != "unsupported" || state.Reason != reason || state.Snapshot != nil {
			t.Fatalf("missing=%s: %+v %v", reason, state, err)
		}
	}
}

func TestDefaultInputConflictDoesNotOverwriteUserFiles(t *testing.T) {
	for _, mutation := range []map[string][]byte{
		{"file:" + kernelDefaultDropIn: []byte("# user configuration\nGRUB_DEFAULT=0\n")},
		{"file:/etc/default/grub.d/zzz-user.cfg": []byte("GRUB_DEFAULT=0\n")},
		{"file:/boot/grub/custom.cfg": []byte("menuentry custom {}\n")},
		{"file:/etc/grub.d/10_linux": []byte("custom script")},
	} {
		runner := &defaultReadRunner{config: defaultTestConfig("0", true), files: mutation}
		state, err := NewKernelDefaultReader(defaultReadNodes{}, runner).GetKernelDefault(context.Background(), "node")
		if err != nil || state.Status != "unsupported" || state.Reason == "" || state.Snapshot != nil {
			t.Fatalf("state=%+v err=%v", state, err)
		}
	}
}
