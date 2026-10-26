package dd

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/nodes"
)

func ddArtifactRecord() *record {
	return &record{RootTaskID: strings.Repeat("a", 32), LatestTaskID: strings.Repeat("a", 32), InstallationID: strings.Repeat("b", 32), Result: Result{RootTaskID: strings.Repeat("a", 32), NodeID: "fixture-node", InstallationID: strings.Repeat("b", 32), Options: Options{OSVersion: "13"}, Target: Target{Architecture: "amd64", Disk: "/dev/vda"}, Installer: installerReference()}}
}

func TestDDArtifactReceiptKeepsPrepareAndExactAssociation(t *testing.T) {
	r := ddArtifactRecord()
	prepared := fmt.Sprintf("XUI_DD_PREPARED\t%s\t%s\t%s\t%s\t%s\thttps://fixture.invalid/linux\thttps://fixture.invalid/initrd.gz\t\n", r.InstallationID, InstallerCommit, r.Result.Installer.BundleSHA256, strings.Repeat("c", 64), strings.Repeat("d", 64))
	if _, err := parsePrepared([]byte(prepared), r); err != nil {
		t.Fatal(err)
	}
	if _, err := parseInstallerArtifacts([]byte(prepared), r); err == nil {
		t.Fatal("missing artifact receipt authorized retrieval")
	}
	association := artifactAssociationFor(r)
	encode := func(a artifactAssociation) string {
		raw, _ := json.Marshal(a)
		return base64.StdEncoding.EncodeToString(raw)
	}
	receipt := func(a artifactAssociation) []byte {
		return []byte(prepared + "XUI_DD_ARTIFACTS\t" + encode(a) + "\t" + strings.Repeat("e", 64) + "\t10240\n")
	}
	a, err := parseInstallerArtifacts(receipt(association), r)
	if err != nil || a.Association != association || a.Size != 10240 || a.Retrieved || a.RemotePath != "/var/tmp/xui-dd/"+r.InstallationID+"/artifacts.tar" {
		t.Fatalf("original private receipt differs: %v", err)
	}
	for _, field := range []*string{&association.RootTaskID, &association.NodeID, &association.InstallationID, &association.OSVersion, &association.Architecture, &association.Disk, &association.SourceBundleSHA256} {
		original := *field
		*field = "different"
		if _, err := parseInstallerArtifacts(receipt(association), r); err == nil {
			t.Fatal("different artifact association was accepted")
		}
		if _, err := parsePrepared(receipt(association), r); err != nil {
			t.Fatal("artifact failure lost the separate known prepare receipt")
		}
		*field = original
	}
}

func ddSliceFunction(t *testing.T, source, name string) string {
	t.Helper()
	start := strings.Index("\n"+source, "\n"+name+"() {\n")
	if start < 0 {
		t.Fatalf("actual installer function missing: %s", name)
	}
	indent := name[:len(name)-len(strings.TrimLeft(name, " "))]
	end := strings.Index(source[start:], "\n"+indent+"}\n")
	if end < 0 {
		t.Fatal("actual installer function is incomplete")
	}
	return source[start : start+end+len(indent)+3]
}

func ddSliceWrite(t *testing.T, path string, raw []byte, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
}

func ddSliceCommand(t *testing.T, dir, name string, args ...string) []byte {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	raw, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("slice %s: %v\n%s", name, err, raw)
	}
	return raw
}

func ddSliceDeb(t *testing.T, name, member string) []byte {
	t.Helper()
	dir := t.TempDir()
	ddSliceWrite(t, filepath.Join(dir, "payload", member), []byte("isolated "+name+" bytes\n"), 0755)
	ddSliceWrite(t, filepath.Join(dir, "control", "control"), []byte("Package: "+name+"\nVersion: 1\nArchitecture: amd64\nMaintainer: fixture\nDescription: isolated slice fixture\n"), 0644)
	ddSliceWrite(t, filepath.Join(dir, "debian-binary"), []byte("2.0\n"), 0644)
	ddSliceCommand(t, dir, "tar", "-cJf", "control.tar.xz", "-C", "control", ".")
	ddSliceCommand(t, dir, "tar", "-cJf", "data.tar.xz", "-C", "payload", ".")
	ddSliceCommand(t, dir, "ar", "rc", "package.deb", "debian-binary", "control.tar.xz", "data.tar.xz")
	raw, err := os.ReadFile(filepath.Join(dir, "package.deb"))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// Execute the adopted download/extraction/modification/repack functions and
// wrapper. Disk/network observations, kernel/initrd and packages are explicit
// fixtures. HTTP(S), curl, compressed indexes, ar/tar/cpio and retained bytes
// are real; this cannot prove an installer boot, ELF/driver ABI or VM network.
func TestDDArtifactsRetainSameDownloadAndRepackSlice(t *testing.T) {
	for _, tool := range []string{"bash", "curl", "ar", "tar", "xz", "cpio"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Fatalf("slice requires %s", tool)
		}
	}
	dir := t.TempDir()
	ddSliceWrite(t, filepath.Join(dir, "kernel"), []byte("old kernel\n"), 0644)
	ddSliceWrite(t, filepath.Join(dir, "initrd"), []byte("old initrd\n"), 0644)
	seed := filepath.Join(dir, "seed")
	ddSliceWrite(t, filepath.Join(seed, "usr/bin/fixture"), []byte("fixture base directory\n"), 0644)
	for path, body := range map[string]string{
		"etc/udhcpc/default.script":                                                     "&& onlink=\n",
		"lib/debian-installer.d/S70menu":                                                "if [ -x \"$bterm\" ]; then\nfi\nif [ -x \"$screen_bin\" -a 1 ]; then\nfi\n",
		"sbin/reopen-console":                                                           "if [ $PRESEEDING = 1 ]; then\nfi\nkill -HUP 1\n",
		"lib/debian-installer.d/S40term-linux":                                          "if [ -d /usr/lib/locale/C.UTF-8 ]; then\nfi\n",
		"var/lib/dpkg/info/netcfg.postinst":                                             "fixture netcfg\n",
		"usr/lib/debian-installer/retriever/net-retriever":                              "#!/bin/sh\ncat >> \"$1\"\n",
		"lib/debian-installer/menu":                                                     "exec debconf\n",
		"lib/debian-installer-startup.d/S15lowmem":                                      "use_level=2\n",
		"lib/modules/fixture-kernel/modules.dep":                                        "kernel/drivers/net/virtio_net.ko:\n",
		"lib/modules/fixture-kernel/modules.builtin":                                    "",
		"lib/modules/fixture-kernel/modules.order":                                      "kernel/drivers/net/virtio_net.ko\n",
		"lib/modules/fixture-kernel/kernel/drivers/net/virtio_net.ko":                   "fixture driver; no ELF/ABI claim\n",
		"lib/modules/fixture-kernel/kernel/drivers/net/ethernet/intel/e1000/fixture.ko": "fixture ethernet\n",
	} {
		ddSliceWrite(t, filepath.Join(seed, path), []byte(body), 0644)
	}
	ddSliceCommand(t, seed, "bash", "-o", "pipefail", "-c", "find . | cpio --quiet -o -H newc -R 0:0 | gzip -1 > ../initrd.raw.gz")
	rawInitrd, err := os.ReadFile(filepath.Join(dir, "initrd.raw.gz"))
	if err != nil {
		t.Fatal(err)
	}
	gz := func(text string) []byte {
		var b bytes.Buffer
		w := gzip.NewWriter(&b)
		io.WriteString(w, text)
		w.Close()
		return b.Bytes()
	}
	inputs := map[string][]byte{
		"/linux": []byte("fixture selected kernel\n"), "/initrd.gz": rawInitrd,
		"/debian/dists/trixie/main/binary-amd64/Packages.gz":                  gz("Package: websocketd\nFilename: pool/websocketd_1_amd64.deb\n\nPackage: unused\nFilename: pool/unused_1_amd64.deb\n\n"),
		"/debian/dists/trixie/main/debian-installer/binary-amd64/Packages.gz": gz("Package: openssh-server-udeb\nFilename: pool/openssh-server-udeb_1_amd64.udeb\n\nPackage: fdisk-udeb\nFilename: pool/fdisk-udeb_1_amd64.udeb\n\n"),
		"/debian/pool/openssh-server-udeb_1_amd64.udeb":                       ddSliceDeb(t, "openssh-server-udeb", "usr/sbin/sshd"),
		"/debian/pool/fdisk-udeb_1_amd64.udeb":                                ddSliceDeb(t, "fdisk-udeb", "usr/sbin/fdisk"),
		"/debian/pool/websocketd_1_amd64.deb":                                 ddSliceDeb(t, "websocketd", "usr/bin/websocketd"),
	}
	var mu sync.Mutex
	counts := map[string]int{}
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		counts[req.URL.Path]++
		mu.Unlock()
		raw, ok := inputs[req.URL.Path]
		if !ok {
			http.NotFound(w, req)
			return
		}
		w.Write(raw)
	})
	httpServer := httptest.NewServer(handler)
	defer httpServer.Close()
	tlsServer := httptest.NewTLSServer(handler)
	defer tlsServer.Close()
	ca := filepath.Join(dir, "fixture-ca.pem")
	ddSliceWrite(t, ca, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: tlsServer.Certificate().Raw}), 0600)
	sourceRaw, _ := installerAssets.ReadFile("assets/reinstall.sh")
	source := string(sourceRaw)
	var slice strings.Builder
	slice.WriteString("set -e\numask 077\n")
	for _, name := range []string{"curl", "show_url_in_args", "info", "to_upper", "echo_color_text", "error", "error_and_exit", "xui_dd_save_artifact", "mod_initrd", "mod_initrd_debian_kali", "mkdir_clear", "get_function", "get_function_content", "insert_into_file", "mod_inittab_for_screen", "force_serial_if_exists", "create_can_use_cloud_kernel_sh", "get_drivers", "get_disk_drivers", "get_net_drivers", "can_use_cloud_kernel", "get_ip_conf_cmd", "is_found_ipv4_netconf", "is_found_ipv6_netconf", "is_distro_like_debian", "        is_debian_elts", "is_use_firmware", "is_alpine_live", "remove_useless_initrd_files"} {
		slice.WriteString(ddSliceFunction(t, source, name) + "\n")
	}
	// Only local observations/install commands are fixtures, never curl/ar/tar
	// or the input-selection, helper transformation and repack code under test.
	slice.WriteString("is_have_cmd() { command -v \"$1\" >/dev/null; }\ninstall_pkg() { :; }\nis_in_windows() { false; }\nis_virt() { true; }\nis_in_china() { false; }\ncollect_netconf() { :; }\n")
	fmt.Fprintf(&slice, "SCRIPT_VERSION=4BACD833-A585-23BA-6CBB-9AA4E08E0004\ntmp=\"$XUI_DD_SLICE/tmp\"\nmkdir -p \"$tmp\"\nconfhome=file://\"$XUI_DD_ASSETS\"\nnextos_distro=debian\ndistro=debian\nnextos_releasever=13\nreleasever=13\nnextos_codename=trixie\nbasearch_alt=amd64\nram_size=1024\nhold=1\ncloud_data=\nfrpc_config=\nssh_keys=$(cat \"$XUI_DD_SSH_KEYS_FILE\")\nnextos_vmlinuz=%s\nnextos_initrd=%s\nnextos_firmware=%s\nnextos_deb_mirror=%s\nnextos_udeb_mirror=$nextos_deb_mirror\nipv4_ethx=fixture0\nipv6_ethx=fixture0\nipv4_mac=02:00:00:00:00:01\nipv6_mac=$ipv4_mac\nipv4_addr=192.0.2.10/24\nipv4_gateway=192.0.2.1\nipv6_addr=2001:db8::10/64\nipv6_gateway=2001:db8::1\nipv6_extra_addrs=\n", shellQuote(tlsServer.URL+"/linux"), shellQuote(tlsServer.URL+"/initrd.gz"), shellQuote(tlsServer.URL+"/unused-firmware.cpio.gz"), shellQuote(strings.TrimPrefix(httpServer.URL, "http://")+"/debian"))
	start := strings.Index(source, "    # 下载 nextos 内核\n")
	end := strings.Index(source[start:], "\nfi\n")
	if start < 0 || end < 0 {
		t.Fatal("actual download slice missing")
	}
	slice.WriteString(source[start:start+end] + "\nmod_initrd\n")
	slice.WriteString("printf '%s\\t%s\\t%s\\n' \"$nextos_vmlinuz\" \"$nextos_initrd\" \"$nextos_firmware\" >\"$XUI_DD_SOURCES_FILE\"\n")
	retarget := func(s string) string {
		for from, to := range map[string]string{"/reinstall-vmlinuz": "\"$XUI_DD_SLICE/kernel\"", "/reinstall-initrd": "\"$XUI_DD_SLICE/initrd\"", "/reinstall-firmware": "\"$XUI_DD_SLICE/firmware\""} {
			s = strings.ReplaceAll(s, from, to)
		}
		return s
	}
	slicePath := filepath.Join(dir, "slice.sh")
	ddSliceWrite(t, slicePath, []byte(retarget(slice.String())), 0600)
	_, key, _ := ed25519.GenerateKey(rand.Reader)
	keyRaw, _ := x509.MarshalPKCS8PrivateKey(key)
	r := ddArtifactRecord()
	wrapper, err := prepareScript(r, nodes.Node{ID: r.Result.NodeID, SSHPort: 22}, credentials.AuthMaterial{Username: "root", PrivateKey: pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyRaw})})
	if err != nil {
		t.Fatal(err)
	}
	work := filepath.Join(dir, "node-work")
	actualWrapper := strings.ReplaceAll(retarget(string(wrapper)), "/var/tmp/xui-dd", work)
	actualWrapper = strings.Replace(actualWrapper, "if sh \"$work/assets/reinstall.sh\"", "if bash "+shellQuote(slicePath), 1)
	wrapperPath := filepath.Join(dir, "wrapper.sh")
	ddSliceWrite(t, wrapperPath, []byte(actualWrapper), 0600)
	cmd := exec.Command("bash", wrapperPath)
	cmd.Env = append(os.Environ(), "XUI_DD_SLICE="+dir, "CURL_CA_BUNDLE="+ca)
	output, err := cmd.CombinedOutput()
	if err != nil {
		logs, _ := os.ReadFile(filepath.Join(work, r.InstallationID, "prepare.log"))
		t.Fatalf("actual wrapper/slice: %v\n%s\n%s", err, output, logs)
	}
	prepared, err := parsePrepared(output, r)
	if err != nil {
		t.Fatal(err)
	}
	a, err := parseInstallerArtifacts(output, r)
	if err != nil {
		t.Fatal(err)
	}
	archivePath := filepath.Join(work, r.InstallationID, "artifacts.tar")
	archive, _ := os.ReadFile(archivePath)
	digest := sha256.Sum256(archive)
	if a.SHA256 != hex.EncodeToString(digest[:]) || a.Size != int64(len(archive)) {
		t.Fatal("wrapper receipt is not the actual archive")
	}
	members := map[string][]byte{}
	reader := tar.NewReader(bytes.NewReader(archive))
	for {
		h, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if h.Typeflag == tar.TypeDir {
			if h.Mode != 0700 {
				t.Fatal("artifact directory mode differs")
			}
			continue
		}
		if h.Mode != 0600 {
			t.Fatal("private artifact mode differs")
		}
		members[h.Name], _ = io.ReadAll(reader)
	}
	for path, want := range map[string][]byte{"inputs/kernel": inputs["/linux"], "inputs/initrd.raw.gz": rawInitrd, "inputs/indexes/deb.Packages.gz": inputs["/debian/dists/trixie/main/binary-amd64/Packages.gz"], "inputs/indexes/udeb.Packages.gz": inputs["/debian/dists/trixie/main/debian-installer/binary-amd64/Packages.gz"], "inputs/packages/udeb/openssh-server-udeb_1_amd64.udeb": inputs["/debian/pool/openssh-server-udeb_1_amd64.udeb"], "inputs/packages/udeb/fdisk-udeb_1_amd64.udeb": inputs["/debian/pool/fdisk-udeb_1_amd64.udeb"], "inputs/packages/deb/websocketd_1_amd64.deb": inputs["/debian/pool/websocketd_1_amd64.deb"]} {
		if !bytes.Equal(members["artifacts/"+path], want) {
			t.Fatalf("consumed bytes were overwritten or redownloaded: %s", path)
		}
	}
	modified := members["artifacts/outputs/initrd.modified.gz"]
	if len(modified) == 0 || bytes.Equal(modified, rawInitrd) {
		t.Fatal("actual modified output missing")
	}
	modifiedDigest := sha256.Sum256(modified)
	if prepared.InitrdSHA256 != hex.EncodeToString(modifiedDigest[:]) {
		t.Fatal("prepared initrd and retained output differ")
	}
	list := ddSliceCommand(t, dir, "bash", "-o", "pipefail", "-c", "zcat initrd | cpio --quiet -t")
	if !bytes.Equal(list, members["artifacts/outputs/initrd-members.txt"]) {
		if evidence := os.Getenv("XUI_DD_ARTIFACT_SLICE_EVIDENCE"); evidence != "" {
			ddSliceWrite(t, filepath.Join(evidence, "diagnostic-artifacts.tar"), archive, 0600)
		}
		t.Fatalf("member table differs from actual modified CPIO: table=%q cpio=%q", members["artifacts/outputs/initrd-members.txt"], list)
	}
	if len(members) != 11 {
		t.Fatalf("unexpected retained inputs/outputs: %d", len(members))
	}
	var retainedAssociation artifactAssociation
	if json.Unmarshal(members["artifacts/association.json"], &retainedAssociation) != nil || retainedAssociation != artifactAssociationFor(r) {
		t.Fatal("archive association differs from the same wrapper")
	}
	rows := strings.Split(strings.TrimSpace(string(members["artifacts/manifest.tsv"])), "\n")
	if len(rows) != 10 || rows[0] != "path\turl\tsha256\tsize\tsource_mode\tprivate_mode" {
		t.Fatal("actual manifest rows differ")
	}
	for _, row := range rows[1:] {
		fields := strings.Split(row, "\t")
		if len(fields) != 6 {
			t.Fatal("manifest fields differ")
		}
		raw := members["artifacts/"+fields[0]]
		sum := sha256.Sum256(raw)
		size, _ := strconv.ParseInt(fields[3], 10, 64)
		if fields[2] != hex.EncodeToString(sum[:]) || size != int64(len(raw)) || fields[5] != "600" {
			t.Fatal("manifest digest/size/private mode differs from original bytes")
		}
		if (fields[0] == "inputs/kernel" || fields[0] == "inputs/initrd.raw.gz") && fields[4] != "644" {
			t.Fatal("source mode was replaced by private-copy mode")
		}
	}
	info, _ := os.Stat(filepath.Join(dir, "kernel"))
	if info.Mode().Perm() != 0644 {
		t.Fatal("retention changed the original kernel mode")
	}
	mu.Lock()
	defer mu.Unlock()
	for path := range inputs {
		if counts[path] != 1 {
			t.Fatalf("same slice must download once: %s=%d", path, counts[path])
		}
	}
	if counts["/unused-firmware.cpio.gz"] != 0 || counts["/debian/pool/unused_1_amd64.deb"] != 0 {
		t.Fatal("unselected inputs were downloaded")
	}
	if evidence := os.Getenv("XUI_DD_ARTIFACT_SLICE_EVIDENCE"); evidence != "" {
		ddSliceWrite(t, filepath.Join(evidence, "artifacts.tar"), archive, 0600)
		ddSliceWrite(t, filepath.Join(evidence, "wrapper-receipt.txt"), output, 0600)
		ddSliceWrite(t, filepath.Join(evidence, "actual-slice.sh"), []byte(retarget(slice.String())), 0600)
		report, _ := json.MarshalIndent(map[string]any{"boundary": "real HTTP(S)/curl/index/ar/tar/mod/helper/cpio/wrapper slice; kernel/initrd/packages and disk/network observations are fixtures; no boot/VM/ELF-driver ABI proof", "archive": a, "download_counts": counts, "members": len(members), "prepare_runs": 1, "reboot_runs": 0, "raw_retained_before_overwrite": true, "unselected_firmware_efi": "absent"}, "", "  ")
		ddSliceWrite(t, filepath.Join(evidence, "slice-result.json"), append(report, '\n'), 0600)
	}
}
