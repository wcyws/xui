//go:build linux

package cert

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const ACMECommit = "181425b3c8373ca23c0664948b97edf5ed84e9c5"

type ACMEClient struct{ Root string }
type Candidate struct {
	CertificatePath, PrivateKeyPath string
	ExitCode                        *int
	Skipped                         bool
}

// InstallACMEClient prepares the two pinned scripts and their license. It never invokes
// acme.sh's installer, cron, upgrade, or service hooks.
func (a *ACMEClient) InstallACMEClient(ctx context.Context) error {
	for _, source := range []struct{ path, digest string }{
		{"acme.sh", "b81542b4a05efa88638c727ff7185a44d996a3840c0e7d15b2200b8628301b51"},
		{"dnsapi/dns_cf.sh", "9628ee8238cb3f9cfa1b1a985c0e9593436a3e4f8a9d65a6f775b981be9e76c8"},
		{"LICENSE.md", "3972dc9744f6499f0f9b2dbf76696f2ae7ad8af9b23dde66d6af86c9dfb36986"},
	} {
		path := filepath.Join(a.Root, source.path)
		raw, err := os.ReadFile(path)
		if err == nil {
			sum := sha256.Sum256(raw)
			if hex.EncodeToString(sum[:]) != source.digest {
				return errors.New("ACME source digest mismatch")
			}
			continue
		}
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://raw.githubusercontent.com/acmesh-official/acme.sh/"+ACMECommit+"/"+source.path, nil)
		if err != nil {
			return err
		}
		response, err := (&http.Client{Timeout: 45 * time.Second}).Do(req)
		if err != nil {
			return err
		}
		raw, err = io.ReadAll(io.LimitReader(response.Body, 2<<20))
		response.Body.Close()
		if err != nil {
			return err
		}
		if response.StatusCode != 200 {
			return errors.New("ACME source download failed")
		}
		sum := sha256.Sum256(raw)
		if hex.EncodeToString(sum[:]) != source.digest {
			return errors.New("ACME source digest mismatch")
		}
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return err
		}
		staged, err := stageFile(path, raw, 0600)
		if err != nil {
			return err
		}
		if err := os.Rename(staged, path); err != nil {
			_ = os.Remove(staged)
			return err
		}
	}
	return nil
}

func (a *ACMEClient) Generate(ctx context.Context, p Policy, directory, operation string, force bool) (Candidate, error) {
	var result Candidate
	if err := a.InstallACMEClient(ctx); err != nil {
		return result, err
	}
	home := filepath.Join(directory, "acme")
	for _, path := range []string{home, filepath.Join(home, "state"), filepath.Join(home, "certs")} {
		if err := os.MkdirAll(path, 0700); err != nil {
			return result, err
		}
	}
	args := []string{"-c", "umask 077; exec sh \"$@\"", "xui-acme", filepath.Join(a.Root, "acme.sh"), "--home", a.Root, "--config-home", filepath.Join(home, "state"), "--cert-home", filepath.Join(home, "certs"), "--server", p.CADirectory}
	if p.AccountEmail != nil {
		args = append(args, "--accountemail", *p.AccountEmail)
	}
	if operation == "issue" {
		args = append(args, "--issue", "--dns", "dns_cf", "-d", p.Hostname, "--keylength", "ec-256")
	} else {
		args = append(args, "--renew", "-d", p.Hostname, "--ecc")
	}
	if force {
		args = append(args, "--force")
	}
	cmd := exec.CommandContext(ctx, "sh", args...)
	// acme.sh writes domain/account secrets itself. Isolated state and an
	// inherited 077 umask protect them from their first creation.
	cmd.Env = append(cleanACMEEnvironment(), "CF_Token="+p.Token, "CF_Zone_ID="+p.ZoneID)
	code, err := runACMEProcess(ctx, cmd)
	result.ExitCode = code
	if ctx.Err() != nil {
		return result, ctx.Err()
	}
	if result.ExitCode != nil && *result.ExitCode == 2 {
		result.Skipped = true
		return result, nil
	}
	if err != nil {
		return result, fmt.Errorf("ACME execution failed: %w", err)
	}
	domainDir := filepath.Join(home, "certs", p.Hostname+"_ecc")
	// acme.sh only knows its private workspace; it never receives the effective
	// TLS paths, install-cert options, reloadcmd, or deploy hooks.
	result.CertificatePath = filepath.Join(domainDir, "fullchain.cer")
	result.PrivateKeyPath = filepath.Join(domainDir, p.Hostname+".key")
	return result, nil
}

func cleanACMEEnvironment() []string {
	var out []string
	for _, value := range os.Environ() {
		name, _, _ := strings.Cut(value, "=")
		if strings.HasPrefix(name, "CF_") || strings.HasPrefix(name, "ACME_") || strings.HasPrefix(name, "Le_") || name == "ACCOUNT_CONF_PATH" || name == "CERT_HOME" || name == "LE_CONFIG_HOME" || name == "LE_WORKING_DIR" {
			continue
		}
		out = append(out, value)
	}
	return out
}

// runACMEProcess owns cancellation and collection of the whole shell process
// group. The returned error never contains raw stdout/stderr.
func runACMEProcess(ctx context.Context, cmd *exec.Cmd) (*int, error) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
	cmd.WaitDelay = 5 * time.Second
	// Raw ACME output can contain credentials or authentication JSON. It is
	// never forwarded into logs, public errors, Task payloads, or HTTP.
	cmd.Stdout, cmd.Stderr = io.Discard, io.Discard
	err := cmd.Run()
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	if cmd.ProcessState != nil {
		code := cmd.ProcessState.ExitCode()
		return &code, err
	}

	return nil, err
}
