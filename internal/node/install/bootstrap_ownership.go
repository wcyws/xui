package install

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
	"github.com/wcyws/xui/internal/node/singbox"
)

// BootstrapOwnership is an installation input/ownership record, never a
// success receipt. Started is written before any service can begin running.
type BootstrapOwnership struct {
	Input            json.RawMessage   `json:"input"`
	TaskID           string            `json:"task_id"`
	NodeID           string            `json:"node_id"`
	PlanID           string            `json:"plan_id"`
	Paths            []string          `json:"paths"`
	Files            map[string]string `json:"files"`
	StateInitialized bool              `json:"state_initialized"`
	Started          bool              `json:"start_attempted"`
	root             string
	lock             *os.File
}

// BootstrapPaths enumerates the exact files whose absence authorizes a first
// installation. Directories and historical state are never recursively removed.
func BootstrapPaths() []string {
	return []string{
		"/usr/local/bin/xnode", "/usr/local/bin/xnode-agent",
		"/etc/xui/agent/config.json", "/etc/xui/core/config.json",
		"/var/lib/xui/state.db", "/var/lib/xui/state.db-wal", "/var/lib/xui/state.db-shm", "/var/lib/xui/state.db-journal",
		"/opt/xui/cores/xray/26.7.28/xray",
		"/etc/systemd/system/xnode-agent.service", "/etc/systemd/system/xray.service",
		"/etc/systemd/system/xnode-agent.service.d", "/etc/systemd/system/xray.service.d",
		"/run/systemd/system/xnode-agent.service", "/run/systemd/system/xray.service",
		"/run/systemd/system/xnode-agent.service.d", "/run/systemd/system/xray.service.d",
		"/usr/lib/systemd/system/xnode-agent.service", "/usr/lib/systemd/system/xray.service",
		"/usr/lib/systemd/system/xnode-agent.service.d", "/usr/lib/systemd/system/xray.service.d",
		"/lib/systemd/system/xnode-agent.service", "/lib/systemd/system/xray.service",
		"/lib/systemd/system/xnode-agent.service.d", "/lib/systemd/system/xray.service.d",
	}
}

// BootstrapCorePaths adds the paths required by the selected management Core.
func BootstrapCorePaths(coreType, version string) []string {
	if coreType == catalog.Xray {
		// The base paths cover 26.7.28. The DD CLI checks 26.9.9 under the same lock.
		if tag, _ := catalog.BootstrapNodeRelease(coreType, version); tag != "" {
			return []string{filepath.Join("/opt/xui/cores/xray", version, "xray")}
		}
		return nil
	}
	if coreType != singbox.Type {
		return nil
	}
	var paths []string
	for _, release := range catalog.Releases(singbox.Type) {
		if _, ok := catalog.BootstrapNodeRelease(singbox.Type, release.Version); ok {
			paths = append(paths, singbox.BinaryPath("", release.Version))
		}
	}
	paths = append(paths, "/opt/xui/cores/xray/26.9.9/xray", "/usr/bin/sing-box", "/usr/local/bin/sing-box")
	for _, dir := range []string{"/etc/systemd/system", "/run/systemd/system", "/usr/lib/systemd/system", "/lib/systemd/system"} {
		paths = append(paths, filepath.Join(dir, singbox.Unit), filepath.Join(dir, singbox.Unit+".d"))
	}
	return paths
}

func BeginBootstrap(root, taskID, retryOf, nodeID, planID string, additionalPaths ...string) (*BootstrapOwnership, error) {
	if taskID == "" || nodeID == "" || planID == "" {
		return nil, errors.New("missing installation identity")
	}
	lock, err := LockNodeInstallation(root)
	if err != nil {
		return nil, err
	}
	paths := append(BootstrapPaths(), additionalPaths...)
	out := &BootstrapOwnership{TaskID: taskID, NodeID: nodeID, PlanID: planID, Paths: paths, Files: map[string]string{}, root: root, lock: lock}
	fail := func(err error) (*BootstrapOwnership, error) { out.Close(); return nil, err }
	marker := filepath.Join(root, "/var/lib/xui/bootstrap-input.json")
	data, err := os.ReadFile(marker)
	if err == nil {
		if retryOf == "" {
			return fail(errors.New("existing_installation_conflict: /var/lib/xui/bootstrap-input.json"))
		}
		if err := json.Unmarshal(data, out); err != nil {
			return fail(errors.New("existing_installation_conflict: invalid ownership record"))
		}
		if out.TaskID != retryOf || out.NodeID != nodeID || out.PlanID != planID {
			return fail(errors.New("existing_installation_conflict: installation input mismatch"))
		}
		if out.Started {
			return fail(errors.New("bootstrap_outcome_unknown: service start was attempted"))
		}
		for _, path := range paths {
			full := filepath.Join(root, path)
			info, err := os.Lstat(full)
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return fail(err)
			}
			if !info.Mode().IsRegular() {
				return fail(fmt.Errorf("existing_installation_conflict: %s", path))
			}
			if path == "/var/lib/xui/state.db" || path == "/var/lib/xui/state.db-wal" || path == "/var/lib/xui/state.db-shm" || path == "/var/lib/xui/state.db-journal" {
				if !out.StateInitialized {
					return fail(fmt.Errorf("existing_installation_conflict: %s", path))
				}
				continue
			}
			hash, err := FileSHA256(full)
			if err != nil {
				return fail(err)
			}
			if out.Files[path] == "" || out.Files[path] != hash {
				return fail(fmt.Errorf("existing_installation_conflict: %s", path))
			}
		}
		return out, nil
	}
	if !os.IsNotExist(err) {
		return fail(err)
	}
	if retryOf != "" {
		out.TaskID = retryOf
	}
	// A pre-install download failure may have no record, so explicit retry may
	// initialize only when all protected paths are still absent.
	for _, path := range out.Paths {
		_, err := os.Lstat(filepath.Join(root, path))
		if err == nil {
			return fail(fmt.Errorf("existing_installation_conflict: %s", path))
		}
		if !os.IsNotExist(err) {
			return fail(err)
		}
	}
	if err := os.MkdirAll(filepath.Dir(marker), 0755); err != nil {
		return fail(err)
	}
	f, err := os.OpenFile(marker, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fail(err)
	}
	err = json.NewEncoder(f).Encode(out)
	err = errors.Join(err, f.Close())
	if err != nil {
		return fail(err)
	}
	return out, nil
}

// LockNodeInstallation holds the existing installation lock until closed.
func LockNodeInstallation(root string) (*os.File, error) {
	lock, err := os.OpenFile(filepath.Join(root, "/run/xui-bootstrap.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		lock.Close()
		return nil, errors.New("bootstrap_in_progress")
	}
	return lock, nil
}

func (o *BootstrapOwnership) Close() {
	if o.lock != nil {
		syscall.Flock(int(o.lock.Fd()), syscall.LOCK_UN)
		o.lock.Close()
		o.lock = nil
	}
}

// RecordFile records only files completed by this invocation. Retry rechecks
// the bytes; a marker never authorizes replacement of a changed file.
func (o *BootstrapOwnership) RecordFile(path string) error {
	hash, err := FileSHA256(filepath.Join(o.root, path))
	if err != nil {
		return err
	}
	o.Files[path] = hash
	return o.Save()
}
func (o *BootstrapOwnership) Save() error {
	path := filepath.Join(o.root, "/var/lib/xui/bootstrap-input.json")
	data, err := json.Marshal(o)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".bootstrap-input-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
func FileSHA256(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}
