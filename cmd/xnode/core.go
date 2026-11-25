package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
	"github.com/wcyws/xui/internal/node/agent"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
)

// Core downloads outside the traffic owner, then forwards one immutable install.
// Native uname/fixed HTTPS curl flow reuses Bootstrap's download semantics.
func cmdCore(args []string) error {
	if len(args) == 0 || args[0] != "install" {
		return errors.New("core requires install --json")
	}
	fs := flag.NewFlagSet("core install", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "print install receipt")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if !*asJSON || fs.NArg() != 0 {
		return errors.New("core install requires only --json")
	}
	var p catalog.InstallPlan
	dec := json.NewDecoder(os.Stdin)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return err
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return errors.New("one frozen plan required")
	}
	coreType := p.TargetCore()
	expected, err := catalog.BuildInstallPlan(p.NodeID, coreType, p.Version)
	if err != nil || !reflect.DeepEqual(expected, p) {
		return errors.New("frozen plan mismatch")
	}
	r := catalog.InstallReceipt{NodeID: p.NodeID, CoreType: coreType, Version: p.Version, ReleaseID: p.ReleaseID, SourceCommit: p.SourceCommit, PlanID: p.PlanID, Phase: "probe", Outcome: "failed"}
	fail := func(code string, cause error) error {
		r.ErrorCode = &code
		return errors.Join(cause, json.NewEncoder(stdout).Encode(r))
	}
	if os.Geteuid() != 0 {
		return fail("core_root_required", errors.New("root required"))
	}
	osRelease, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return fail("core_os_unsupported", err)
	}
	fields := map[string]string{}
	for _, line := range strings.Split(string(osRelease), "\n") {
		k, v, ok := strings.Cut(line, "=")
		if ok {
			fields[k] = strings.Trim(v, "\"")
		}
	}
	if fields["ID"] != "debian" || (fields["VERSION_ID"] != "12" && fields["VERSION_ID"] != "13") {
		return fail("core_os_unsupported", errors.New("Debian12/13 required"))
	}
	native, err := exec.Command("uname", "-m").Output()
	if err != nil {
		return fail("core_arch_unsupported", err)
	}
	arch := ""
	switch strings.TrimSpace(string(native)) {
	case "x86_64", "amd64":
		arch = "amd64"
	case "aarch64", "arm64":
		arch = "arm64"
	default:
		return fail("core_arch_unsupported", errors.New("native architecture unsupported"))
	}
	r.Architecture = &arch
	cfg, err := agent.LoadAgentConfig()
	if err != nil {
		return fail("core_install_failed", err)
	}
	stage, err := os.MkdirTemp(filepath.Dir(cfg.StateDBPath), ".xui-core-install-")
	if err != nil {
		return fail("core_install_failed", err)
	}
	defer os.RemoveAll(stage)
	asset := p.Assets[arch]
	archive := filepath.Join(stage, "core.archive")
	r.Phase = "download"
	if err := exec.CommandContext(context.Background(), "curl", "--fail", "--silent", "--show-error", "--location", "--proto", "=https", "--proto-redir", "=https", asset.URL, "-o", archive).Run(); err != nil {
		return fail("core_download_failed", err)
	}
	r.Phase = "verify_archive"
	file, err := os.Open(archive)
	if err != nil {
		return fail("core_install_failed", err)
	}
	hash := sha256.New()
	_, readErr := io.Copy(hash, file)
	closeErr := file.Close()
	if err := errors.Join(readErr, closeErr); err != nil {
		return fail("core_install_failed", err)
	}
	got := hex.EncodeToString(hash.Sum(nil))
	r.ArchiveSHA256 = &got
	if got != asset.ArchiveSHA256 {
		return fail("core_archive_digest_mismatch", errors.New("downloaded archive digest mismatch"))
	}
	payload, _ := json.Marshal(struct {
		Plan         catalog.InstallPlan `json:"plan"`
		Archive      string              `json:"archive"`
		Architecture string              `json:"architecture"`
	}{p, archive, arch})
	r.Phase = "install"
	response, envelope, err := forwardCommand(cfg.IPCSocketPath, "core.install", payload)
	if err != nil {
		r.Outcome = "unknown"
		return fail("core_receipt_invalid", err)
	}
	var data struct {
		Data *catalog.InstallReceipt `json:"data"`
	}
	if err := json.Unmarshal(response, &data); err != nil || data.Data == nil {
		return fail("core_receipt_invalid", errors.New("Agent receipt missing"))
	}
	if err := json.NewEncoder(stdout).Encode(data.Data); err != nil {
		return err
	}
	if !*envelope.OK {
		return fmt.Errorf("core.install failed")
	}
	return nil
}
