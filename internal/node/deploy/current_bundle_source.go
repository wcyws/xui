package deploy

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/deploy/xrayconfig"
	"github.com/wcyws/xui/internal/node/singbox"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	"github.com/wcyws/xui/internal/node/xray"
	"golang.org/x/sys/unix"
)

var (
	ErrCurrentBundleSourceMismatch = errors.New("current Bundle source does not match running configuration")
	ErrCurrentBundleSourceInvalid  = errors.New("current Bundle source is invalid")
)

// CurrentBundleConfig is the original Core configuration for the recorded
// running revision, paired with the caller's actual Core binding.
type CurrentBundleConfig struct {
	NodeID            string
	RevisionID        string
	CoreType          string
	CoreVersion       string
	Core              xray.ConfiguredCore
	CompleteConfig    json.RawMessage
	TrafficPolicyJSON json.RawMessage
}

// RetainAppliedBundle preserves the received Bundle before the caller records
// its already-confirmed successful runtime observation. It does not change the
// running state or the received file.
func RetainAppliedBundle(receivedPath, stateDBPath string, observed stateslots.RunningConfigState, actualCore xray.ConfiguredCore) error {
	if observed.CoreType != "xray" && observed.CoreType != singbox.Type {
		return ErrBundleCoreUnsupported
	}
	if observed.RuntimeState != bundle.RuntimeStateApplied || observed.Status != bundle.StatusSucceeded ||
		observed.RequestedRevisionID == "" || observed.RequestedRevisionID != observed.RunningRevisionID ||
		observed.SourceRevisionID != "" || observed.CoreVersion == "" ||
		observed.BinaryPath == "" || observed.ConfigPath == "" ||
		observed.BinaryPath != actualCore.Binary || observed.ConfigPath != actualCore.ConfigPath {
		return fmt.Errorf("retain Bundle revision %q: %w", observed.RunningRevisionID, ErrCurrentBundleSourceMismatch)
	}
	if stateDBPath == "" {
		return fmt.Errorf("retain Bundle: empty state DB path: %w", ErrCurrentBundleSourceMismatch)
	}
	wire, err := os.ReadFile(receivedPath)
	if err != nil {
		return fmt.Errorf("read received Bundle %q: %w", receivedPath, err)
	}
	decoded, err := decodeCurrentBundle(wire)
	if err != nil {
		return fmt.Errorf("decode received Bundle %q: %w", receivedPath, err)
	}
	manifest := decoded.Manifest()
	if manifest.SchemaVersion != bundle.SchemaVersionV2 || manifest.RevisionID != observed.RunningRevisionID ||
		manifest.CoreType != observed.CoreType || manifest.CoreVersion != observed.CoreVersion {
		return fmt.Errorf("received Bundle %q revision %q: %w", receivedPath, observed.RunningRevisionID, ErrCurrentBundleSourceMismatch)
	}

	target := currentBundlePath(stateDBPath, observed.RunningRevisionID)
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return fmt.Errorf("create Bundle source directory %q: %w", filepath.Dir(target), err)
	}
	if err := os.Chmod(filepath.Dir(target), 0o700); err != nil {
		return fmt.Errorf("protect Bundle source directory %q: %w", filepath.Dir(target), err)
	}
	if existing, err := os.ReadFile(target); err == nil {
		if bytes.Equal(existing, wire) {
			return nil
		}
		return fmt.Errorf("Bundle source %q has conflicting wire bytes: %w", target, ErrCurrentBundleSourceMismatch)
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("read Bundle source %q: %w", target, err)
	}

	temporary, err := os.CreateTemp(filepath.Dir(target), ".bundle-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary Bundle source in %q: %w", filepath.Dir(target), err)
	}
	defer os.Remove(temporary.Name())
	if _, err := temporary.Write(wire); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("write temporary Bundle source %q: %w", temporary.Name(), err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close temporary Bundle source %q: %w", temporary.Name(), err)
	}
	// The target is immutable even if another caller retains this revision at
	// the same time. Rename is atomic and never replaces an existing source.
	if err := unix.Renameat2(unix.AT_FDCWD, temporary.Name(), unix.AT_FDCWD, target, unix.RENAME_NOREPLACE); err != nil {
		if errors.Is(err, os.ErrExist) {
			existing, readErr := os.ReadFile(target)
			if readErr != nil {
				return fmt.Errorf("read concurrently retained Bundle source %q: %w", target, readErr)
			}
			if bytes.Equal(existing, wire) {
				return nil
			}
			return fmt.Errorf("Bundle source %q has conflicting wire bytes: %w", target, ErrCurrentBundleSourceMismatch)
		}
		return fmt.Errorf("retain Bundle source %q: %w", target, err)
	}
	return nil
}

// ReadCurrentBundle reopens the immutable received Bundle selected by the
// production running state. Reading it does not confirm a live Core process.
func ReadCurrentBundle(stateDBPath string, running *stateslots.RunningConfigRepo, actualCore xray.ConfiguredCore) (CurrentBundleConfig, error) {
	state, err := running.Get()
	if err != nil {
		return CurrentBundleConfig{}, fmt.Errorf("read running configuration: %w", err)
	}
	if state == nil || state.SourceRevisionID != "" || state.RunningRevisionID == "" ||
		(state.RuntimeState != bundle.RuntimeStateApplied && state.RuntimeState != bundle.RuntimeStateUnchanged && state.RuntimeState != bundle.RuntimeStateRestored) ||
		(state.RuntimeState == bundle.RuntimeStateApplied && state.Status != bundle.StatusSucceeded) ||
		(state.RuntimeState != bundle.RuntimeStateApplied && state.Status != bundle.StatusFailed) {
		return CurrentBundleConfig{}, fmt.Errorf("running configuration has no confirmed current revision: %w", ErrCurrentBundleSourceMismatch)
	}
	if state.CoreType != "xray" && state.CoreType != singbox.Type {
		return CurrentBundleConfig{}, ErrBundleCoreUnsupported
	}
	if stateDBPath == "" || state.CoreVersion == "" || state.BinaryPath == "" || state.ConfigPath == "" ||
		state.BinaryPath != actualCore.Binary || state.ConfigPath != actualCore.ConfigPath {
		return CurrentBundleConfig{}, fmt.Errorf("running revision %q Core binding: %w", state.RunningRevisionID, ErrCurrentBundleSourceMismatch)
	}
	path := currentBundlePath(stateDBPath, state.RunningRevisionID)
	wire, err := os.ReadFile(path)
	if err != nil {
		return CurrentBundleConfig{}, fmt.Errorf("read Bundle source %q: %w", path, err)
	}
	decoded, err := decodeCurrentBundle(wire)
	if err != nil {
		return CurrentBundleConfig{}, fmt.Errorf("decode Bundle source %q: %w", path, err)
	}
	manifest := decoded.Manifest()
	if manifest.SchemaVersion != bundle.SchemaVersionV2 || manifest.RevisionID != state.RunningRevisionID ||
		manifest.CoreType != state.CoreType || manifest.CoreVersion != state.CoreVersion {
		return CurrentBundleConfig{}, fmt.Errorf("Bundle source %q revision %q: %w", path, state.RunningRevisionID, ErrCurrentBundleSourceMismatch)
	}
	return CurrentBundleConfig{
		NodeID:            manifest.NodeID,
		RevisionID:        state.RunningRevisionID,
		CoreType:          state.CoreType,
		CoreVersion:       state.CoreVersion,
		Core:              actualCore,
		CompleteConfig:    decoded.CoreConfig(),
		TrafficPolicyJSON: decoded.TrafficPolicy(),
	}, nil
}

// ReadTrafficRuntimeBundle pairs the retained original source with this Node's
// current maps and explicit management endpoint. It does not confirm a running
// generation; the continuous caller must perform a controlled rebuild first.
func ReadTrafficRuntimeBundle(stateDBPath string, running *stateslots.RunningConfigRepo, actualCore xray.ConfiguredCore, nodeID string, current trafficpolicy.TrafficPolicyDocument, apiAddress string) (CurrentBundleConfig, error) {
	source, err := ReadCurrentBundle(stateDBPath, running, actualCore)
	if err != nil {
		return CurrentBundleConfig{}, err
	}
	if source.NodeID != nodeID {
		return CurrentBundleConfig{}, fmt.Errorf("retained Bundle target: %w", ErrCurrentBundleSourceMismatch)
	}
	if source.CoreType != "xray" {
		return CurrentBundleConfig{}, ErrBundleCoreUnsupported
	}
	var original trafficpolicy.TrafficPolicyDocument
	if err := json.Unmarshal(source.TrafficPolicyJSON, &original); err != nil {
		return CurrentBundleConfig{}, fmt.Errorf("retained Bundle policy: %w", err)
	}
	if err := xrayconfig.MatchRuntimeSource(source.CompleteConfig, original, current, apiAddress); err != nil {
		return CurrentBundleConfig{}, fmt.Errorf("retained Bundle runtime pairing: %w", err)
	}
	return source, nil
}

func currentBundlePath(stateDBPath, revisionID string) string {
	return filepath.Join(stateDBPath+".bundles", hex.EncodeToString([]byte(revisionID))+".json")
}

func decodeCurrentBundle(wire []byte) (*bundle.Bundle, error) {
	var decoded bundle.Bundle
	if err := json.Unmarshal(wire, &decoded); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrCurrentBundleSourceInvalid, err)
	}
	core := bytes.TrimSpace(decoded.CoreConfig())
	if len(core) == 0 || core[0] != '{' {
		return nil, fmt.Errorf("CoreConfig must be a JSON object: %w", ErrCurrentBundleSourceInvalid)
	}
	return &decoded, nil
}
