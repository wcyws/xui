package dd

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/nodes"
	"golang.org/x/crypto/ssh"
)

const InstallerCommit = "5c697ad66f686ced595a556bfc0691732e7db4fa"

// The corresponding complete upstream source and GPL-3.0 license travel with
// the executable. Only reinstall.sh/debian.cfg carry the documented DD patches.
//
//go:embed assets/*
var installerAssets embed.FS

type ReferenceFile struct {
	Name         string `json:"name"`
	SourceSHA256 string `json:"source_sha256"`
	SHA256       string `json:"sha256"`
}
type Reference struct {
	Repository    string          `json:"repository"`
	Commit        string          `json:"commit"`
	License       string          `json:"license"`
	BundleSHA256  string          `json:"bundle_sha256"`
	Files         []ReferenceFile `json:"files"`
	MutableInputs string          `json:"mutable_inputs"`
}

var originalAssets = map[string]string{
	"reinstall.sh":         "747821e4130c4ff578bc89c7d3b82975a33685f8e9daff23869c72117edadaa2",
	"trans.sh":             "b18bb95aca883f08c4d82d2d6d61870e11322accd9374e8faa63a10d8ed2d333",
	"initrd-network.sh":    "fff9ffca3222bd637671d541adc74424796835365d2624276927d7632641c78d",
	"debian.cfg":           "36c0c63d4e9c259709b725b06c691cff46fd291d2c9c3685a67771e0728c1b62",
	"get-xda.sh":           "be4193970891e9e1c480b6d8a587f12f27906e65f5486431b88fc0902806e5bc",
	"fix-eth-name.sh":      "4b4505ce0ddc40e90dc12d369460136fa9add6cb2dbea6df280650b9517ebd9f",
	"fix-eth-name.service": "dc667f379b23b13f51f22f8e609bed19e544fcca94b2037faa99bc7f04a90050",
	"ttys.sh":              "758f059c42008e89dc4df44a8da893aad8980765fa2ae06779224e96c00c3b74",
	"LICENSE":              "3972dc9744f6499f0f9b2dbf76696f2ae7ad8af9b23dde66d6af86c9dfb36986",
}

func installerReference() Reference {
	out := Reference{Repository: "https://github.com/bin456789/reinstall", Commit: InstallerCommit, License: "GPL-3.0", Files: []ReferenceFile{}, MutableInputs: "Upstream Debian mirror/current kernel, installer, firmware, udeb and EFI inputs are not pinned by the helper-source commit. Preparation records actual kernel/initrd URLs and hashes."}
	names := make([]string, 0, len(originalAssets))
	for name := range originalAssets {
		names = append(names, name)
	}
	sort.Strings(names)
	hash := sha256.New()
	for _, name := range names {
		raw, _ := installerAssets.ReadFile("assets/" + name)
		sum := sha256.Sum256(raw)
		digest := hex.EncodeToString(sum[:])
		out.Files = append(out.Files, ReferenceFile{Name: name, SourceSHA256: originalAssets[name], SHA256: digest})
		fmt.Fprintf(hash, "%s\x00%s\x00", name, digest)
	}
	out.BundleSHA256 = hex.EncodeToString(hash.Sum(nil))
	return out
}

type PreparedInstaller struct {
	InstallationID string `json:"installation_id"`
	Commit         string `json:"commit"`
	BundleSHA256   string `json:"bundle_sha256"`
	KernelSHA256   string `json:"kernel_sha256"`
	InitrdSHA256   string `json:"initrd_sha256"`
	KernelURL      string `json:"kernel_url"`
	InitrdURL      string `json:"initrd_url"`
	FirmwareURL    string `json:"firmware_url,omitempty"`
	Command        string `json:"command"`
}

type installationMarker struct {
	InstallationID  string `json:"installation_id"`
	NodeID          string `json:"node_id"`
	OSVersion       string `json:"os_version"`
	Architecture    string `json:"architecture"`
	Disk            string `json:"disk"`
	InstallerCommit string `json:"installer_commit"`
}

// These facts stay in the original private DD record and artifact archive.
// PreparedInstaller remains the public projection of installer completion.
type artifactAssociation struct {
	RootTaskID         string `json:"root_task_id"`
	NodeID             string `json:"node_id"`
	InstallationID     string `json:"installation_id"`
	OSVersion          string `json:"os_version"`
	Architecture       string `json:"architecture"`
	Disk               string `json:"disk"`
	InstallerCommit    string `json:"installer_commit"`
	SourceBundleSHA256 string `json:"source_bundle_sha256"`
}

type installerArtifacts struct {
	Association artifactAssociation `json:"association"`
	RemotePath  string              `json:"remote_path"`
	SHA256      string              `json:"sha256"`
	Size        int64               `json:"size"`
	Downloads   []string            `json:"downloads,omitempty"`
	LocalPath   string              `json:"local_path,omitempty"`
	Retrieved   bool                `json:"retrieved"`
}

func artifactAssociationFor(r *record) artifactAssociation {
	return artifactAssociation{RootTaskID: r.RootTaskID, NodeID: r.Result.NodeID, InstallationID: r.InstallationID, OSVersion: r.Result.Options.OSVersion, Architecture: r.Result.Target.Architecture, Disk: r.Result.Target.Disk, InstallerCommit: InstallerCommit, SourceBundleSHA256: r.Result.Installer.BundleSHA256}
}

func installerCredential(auth credentials.AuthMaterial) ([]byte, []byte, error) {
	if auth.Username != "root" {
		return nil, nil, errors.New("DD requires the saved root credential")
	}
	if len(auth.Password) != 0 && !strings.ContainsAny(string(auth.Password), "\x00\r\n") {
		return auth.Password, nil, nil
	}
	if len(auth.PrivateKey) != 0 {
		signer, err := ssh.ParsePrivateKey(auth.PrivateKey)
		if err != nil {
			return nil, nil, errors.New("saved DD private key cannot be used")
		}
		return nil, ssh.MarshalAuthorizedKey(signer.PublicKey()), nil
	}
	return nil, nil, errors.New("saved credential cannot be represented by the installer")
}

func (s *Service) checkInstallerCredential(ctx context.Context, credentialID string) error {
	auth, err := s.auth.ResolveAuth(ctx, credentials.CredentialRef{ID: credentialID})
	if err != nil {
		return err
	}
	defer clear(auth.Password)
	defer clear(auth.PrivateKey)
	_, _, err = installerCredential(auth)
	return err
}

func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'" }

// prepareScript embeds the complete paired source, preseed and safe marker.
// Authentication bytes are consumed through stdin/private files and removed
// when preparation exits. The initrd contains only upstream password hashes or
// the derived authorization public key; no SSH host private key is carried.
func prepareScript(r *record, node nodes.Node, auth credentials.AuthMaterial) ([]byte, error) {
	password, publicKey, err := installerCredential(auth)
	if err != nil {
		return nil, err
	}
	marker, err := json.Marshal(installationMarker{InstallationID: r.InstallationID, NodeID: node.ID, OSVersion: r.Result.Options.OSVersion, Architecture: r.Result.Target.Architecture, Disk: r.Result.Target.Disk, InstallerCommit: InstallerCommit})
	if err != nil {
		return nil, err
	}
	association, err := json.Marshal(artifactAssociationFor(r))
	if err != nil {
		return nil, err
	}
	var script strings.Builder
	fmt.Fprintf(&script, "set -eu\numask 077\nwork=%s\nmkdir -p /var/tmp/xui-dd\nmkdir \"$work\"\nmkdir \"$work/assets\" \"$work/artifacts\"\ntrap 'rm -f \"$work/password\" \"$work/ssh-keys\"' EXIT\n", shellQuote("/var/tmp/xui-dd/"+r.InstallationID))
	write := func(path string, raw []byte) {
		fmt.Fprintf(&script, "printf %%s %s | base64 -d > %s\n", shellQuote(base64.StdEncoding.EncodeToString(raw)), path)
	}
	for _, file := range r.Result.Installer.Files {
		raw, err := installerAssets.ReadFile("assets/" + file.Name)
		if err != nil {
			return nil, err
		}
		path := "\"$work/assets/" + file.Name + "\""
		write(path, raw)
		fmt.Fprintf(&script, "printf '%%s  %%s\\n' %s %s | sha256sum -c - >/dev/null\n", shellQuote(file.SHA256), path)
	}
	write("\"$work/installation.json\"", marker)
	write("\"$work/artifacts/association.json\"", association)
	fmt.Fprint(&script, "printf 'path\\turl\\tsha256\\tsize\\tsource_mode\\tprivate_mode\\n' >\"$work/artifacts/manifest.tsv\"\nexport XUI_DD_ARTIFACTS=\"$work/artifacts\" XUI_DD_ASSETS=\"$work/assets\" XUI_DD_MARKER_FILE=\"$work/installation.json\" XUI_DD_SOURCES_FILE=\"$work/sources\"\n")
	if len(password) != 0 {
		write("\"$work/password\"", password)
		fmt.Fprint(&script, "export XUI_DD_PASSWORD_FILE=\"$work/password\"\n")
	} else {
		write("\"$work/ssh-keys\"", publicKey)
		fmt.Fprint(&script, "export XUI_DD_SSH_KEYS_FILE=\"$work/ssh-keys\"\n")
	}
	fmt.Fprintf(&script, "if sh \"$work/assets/reinstall.sh\" debian %s --installer --target-disk %s --username root --ssh-port %d >\"$work/prepare.log\" 2>&1; then\n", shellQuote(r.Result.Options.OSVersion), shellQuote(r.Result.Target.Disk), node.SSHPort)
	fmt.Fprint(&script, "  chmod 600 /reinstall-initrd\n  kernel_hash=$(sha256sum /reinstall-vmlinuz | cut -d' ' -f1)\n  initrd_hash=$(sha256sum /reinstall-initrd | cut -d' ' -f1)\n")
	fmt.Fprintf(&script, "  printf 'XUI_DD_PREPARED\\t%%s\\t%%s\\t%%s\\t%%s\\t%%s\\t' %s %s %s \"$kernel_hash\" \"$initrd_hash\"\n", shellQuote(r.InstallationID), shellQuote(InstallerCommit), shellQuote(r.Result.Installer.BundleSHA256))
	// Emit known prepare completion before archiving. A failed archive/transfer
	// must retain that fact and stop before reboot, rather than prepare again.
	script.WriteString("  cat \"$work/sources\"\n  tar -cf \"$work/artifacts.tar\" -C \"$work\" artifacts\n  chmod 600 \"$work/artifacts.tar\"\n  archive_hash=$(sha256sum \"$work/artifacts.tar\" | cut -d' ' -f1)\n  archive_size=$(stat -c %s \"$work/artifacts.tar\")\n")
	fmt.Fprintf(&script, "  printf 'XUI_DD_ARTIFACTS\\t%%s\\t%%s\\t%%s\\n' %s \"$archive_hash\" \"$archive_size\"\n", shellQuote(base64.StdEncoding.EncodeToString(association)))
	fmt.Fprint(&script, "else\n  printf 'XUI_DD_PREPARE_FAILED\\n'\n  exit 1\nfi\n")
	return []byte(script.String()), nil
}

func parsePrepared(raw []byte, r *record) (*PreparedInstaller, error) {
	line, _, _ := strings.Cut(string(raw), "\n")
	fields := strings.Split(line, "\t")
	if len(fields) != 9 || fields[0] != "XUI_DD_PREPARED" || fields[1] != r.InstallationID || fields[2] != InstallerCommit || fields[3] != r.Result.Installer.BundleSHA256 || !isSHA256(fields[4]) || !isSHA256(fields[5]) || !strings.HasPrefix(fields[6], "https://") || !strings.HasPrefix(fields[7], "https://") {
		return nil, errors.New("installer preparation is not confirmed")
	}
	for _, value := range fields[6:] {
		if strings.ContainsAny(value, "\r\n\t") {
			return nil, errors.New("installer source receipt differs")
		}
	}
	return &PreparedInstaller{InstallationID: fields[1], Commit: fields[2], BundleSHA256: fields[3], KernelSHA256: fields[4], InitrdSHA256: fields[5], KernelURL: fields[6], InitrdURL: fields[7], FirmwareURL: fields[8], Command: fmt.Sprintf("reinstall.sh debian %s --installer --target-disk %s --username root --ssh-port (saved Node port)", r.Result.Options.OSVersion, r.Result.Target.Disk)}, nil
}

func parseInstallerArtifacts(raw []byte, r *record) (*installerArtifacts, error) {
	_, line, _ := strings.Cut(string(raw), "\n")
	fields := strings.Split(strings.TrimSuffix(line, "\n"), "\t")
	association := artifactAssociationFor(r)
	encoded, err := json.Marshal(association)
	if err != nil {
		return nil, err
	}
	if len(fields) != 4 || fields[0] != "XUI_DD_ARTIFACTS" || fields[1] != base64.StdEncoding.EncodeToString(encoded) || !isSHA256(fields[2]) {
		return nil, errors.New("original installer artifact receipt is not confirmed")
	}
	size, err := strconv.ParseInt(fields[3], 10, 64)
	if err != nil || size <= 0 {
		return nil, errors.New("original installer archive size is not confirmed")
	}
	return &installerArtifacts{Association: association, RemotePath: "/var/tmp/xui-dd/" + r.InstallationID + "/artifacts.tar", SHA256: fields[2], Size: size}, nil
}

func isSHA256(value string) bool {
	raw, err := hex.DecodeString(value)
	return err == nil && len(raw) == sha256.Size && value == strings.ToLower(value)
}
