package singbox

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
)

// Runtime reports the native management service and the exact process that
// systemd started with the managed configuration.
type Runtime struct {
	PID          int    `json:"pid"`
	Version      string `json:"version"`
	BootID       string `json:"boot_id"`
	BinarySHA256 string `json:"binary_sha256"`
	ConfigSHA256 string `json:"config_sha256"`
	APIAddress   string `json:"api_address"`
}

func CheckConfig(ctx context.Context, binary, config string) error {
	_, _, err := CheckConfigProcess(ctx, binary, config)
	return err
}

// CheckConfigProcess returns the real native checker exit without transporting
// its config diagnostics or credentials.
func CheckConfigProcess(ctx context.Context, binary, config string) (started bool, exitCode int, err error) {
	cmd := exec.CommandContext(ctx, binary, "check", "--disable-color", "-c", config)
	err = cmd.Run()
	if cmd.ProcessState == nil {
		return false, 0, err
	}
	return true, cmd.ProcessState.ExitCode(), err
}

func VerifyVersion(ctx context.Context, binary, version string) error {
	output, err := exec.CommandContext(ctx, binary, "version").Output()
	if err != nil {
		return err
	}
	line, _, _ := strings.Cut(string(output), "\n")
	if line != "sing-box version "+version {
		return errors.New("unexpected official sing-box executable version")
	}
	return nil
}

var (
	ErrInstalledCoreMissing        = errors.New("installed sing-box executable is missing")
	ErrInstalledCoreDigestMismatch = errors.New("installed sing-box executable digest mismatch")
)

// ReadInstalledCore verifies the official native digest before executing version.
func ReadInstalledCore(ctx context.Context, version string) (binary, verifiedSHA256 string, err error) {
	asset, ok := catalog.LookupAsset(catalog.SingBox, version, runtime.GOARCH)
	if !ok {
		return "", "", errors.New("unsupported installed sing-box target")
	}
	binary = installedBinaryPath("", version)
	digest, err := fileHash(binary)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			err = fmt.Errorf("%w: %w", ErrInstalledCoreMissing, err)
		}
		return binary, "", err
	}
	if digest != asset.BinarySHA256 {
		return binary, "", ErrInstalledCoreDigestMismatch
	}
	if err := VerifyVersion(ctx, binary, version); err != nil {
		return binary, "", err
	}
	return binary, digest, nil
}

func Probe(ctx context.Context, address string) error {
	_, err := observe(ctx, address, false)
	return err
}

func apiHealth(ctx context.Context, address, version string) error {
	ctx, cancel := context.WithTimeout(ctx, managementReadTimeout)
	defer cancel()
	response, err := getManagement(ctx, address, "/version")
	if err != nil {
		return err
	}
	defer response.Body.Close()
	var value struct{ Version string }
	if response.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(response.Body, 4096)).Decode(&value) != nil || value.Version != "sing-box "+version {
		return errors.New("unexpected sing-box management version")
	}
	return nil
}

const managementReadTimeout = 3 * time.Second

func getManagement(ctx context.Context, address, path string) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+address+path, nil)
	if err != nil {
		return nil, err
	}
	client := http.Client{Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return client.Do(request)
}

// Observe verifies the configured unit, native version, and process identity.
// The config hash is the current file at that verified process's sole path.
func Observe(ctx context.Context, address string) (Runtime, error) {
	return observe(ctx, address, true)
}

func observe(ctx context.Context, address string, includeConfigHash bool) (Runtime, error) {
	pid, bootID, err := activeProcess(ctx)
	if err != nil {
		return Runtime{}, err
	}
	process := fmt.Sprintf("/proc/%d/", pid)
	args, err := os.ReadFile(process + "cmdline")
	arg0, rest, ok := bytes.Cut(args, []byte{0})
	binary := string(arg0)
	version := filepath.Base(filepath.Dir(binary))
	if err != nil || !ok || binary != installedBinaryPath("", version) || !bytes.Equal(rest, []byte("run\x00-c\x00"+ConfigPath+"\x00")) {
		return Runtime{}, errors.New("sing-box process arguments do not match the managed service")
	}
	if !catalog.IsSingBoxManagedVersion(version) {
		return Runtime{}, errors.New("unsupported sing-box managed runtime version")
	}
	exe, err := os.Stat(process + "exe")
	if err != nil {
		return Runtime{}, err
	}
	installed, err := os.Stat(binary)
	if err != nil || !os.SameFile(exe, installed) {
		return Runtime{}, errors.New("sing-box process does not use the installed executable")
	}
	asset, ok := catalog.LookupAsset(catalog.SingBox, version, runtime.GOARCH)
	if !ok {
		return Runtime{}, errors.New("unsupported sing-box architecture")
	}
	binaryHash, err := fileHash(process + "exe")
	if err != nil || binaryHash != asset.BinarySHA256 {
		return Runtime{}, errors.New("sing-box process executable digest mismatch")
	}
	if err := apiHealth(ctx, address, version); err != nil {
		return Runtime{}, err
	}
	var configHash string
	if includeConfigHash {
		configHash, err = fileHash(ConfigPath)
		if err != nil {
			return Runtime{}, err
		}
	}
	if _, currentBootID, err := activeProcess(ctx); err != nil || currentBootID != bootID {
		return Runtime{}, errors.New("sing-box process changed during observation")
	}
	return Runtime{PID: pid, Version: version, BootID: bootID, BinarySHA256: binaryHash, ConfigSHA256: configHash, APIAddress: address}, nil
}

func activeProcess(ctx context.Context) (pid int, bootID string, err error) {
	pid, err = activePID(ctx)
	if err != nil {
		return 0, "", err
	}
	bootID, err = processBootID(pid)
	return pid, bootID, err
}

func processBootID(pid int) (string, error) {
	stat, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return "", err
	}
	_, startFields, ok := strings.Cut(string(stat), ") ")
	parts := strings.Fields(startFields)
	if !ok || len(parts) <= 19 {
		return "", errors.New("sing-box process start time is unavailable")
	}
	return fmt.Sprintf("%d:%s", pid, parts[19]), nil
}

func activePID(ctx context.Context) (int, error) {
	output, err := exec.CommandContext(ctx, "systemctl", "show", Unit, "-p", "ActiveState", "-p", "MainPID").Output()
	if err != nil {
		return 0, err
	}
	var pid int
	var active bool
	for _, line := range strings.Split(string(output), "\n") {
		key, value, _ := strings.Cut(line, "=")
		switch key {
		case "ActiveState":
			active = value == "active"
		case "MainPID":
			pid, err = strconv.Atoi(value)
		}
	}
	if err != nil || !active || pid <= 0 {
		return 0, errors.New("sing-box service is inactive")
	}
	return pid, nil
}

func fileHash(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}
