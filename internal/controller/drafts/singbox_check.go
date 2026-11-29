package drafts

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"time"

	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
)

const singBoxCheckerPath = "/usr/local/lib/xui/sing-box"

func checkSingBox(ctx context.Context, target string, config []byte) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	release, asset, ok := catalog.SingBoxCheckerAsset(target, runtime.GOARCH)
	if !ok {
		return singBoxCheckerUnavailable(target, "release", nil)
	}
	binary := singBoxCheckerPath
	if target != compiler.SingBoxTargetVersion {
		binary += "-" + target
	}
	body, err := os.ReadFile(binary)
	if err != nil {
		return singBoxCheckerUnavailable(target, "verify", err)
	}
	sum := sha256.Sum256(body)
	if hex.EncodeToString(sum[:]) != asset.BinarySHA256 {
		return singBoxCheckerUnavailable(target, "verify", nil)
	}
	version, err := exec.CommandContext(ctx, binary, "version").Output()
	if err != nil {
		return singBoxCheckerUnavailable(target, "version", err)
	}
	if !bytes.HasPrefix(version, []byte("sing-box version "+release.Version+"\n")) {
		return singBoxCheckerUnavailable(target, "version", nil)
	}

	check := exec.CommandContext(ctx, binary, "check", "--disable-color", "-c", "stdin")
	check.Stdin = bytes.NewReader(config)
	// Core diagnostics can include config; keep the process status only.
	if err := check.Run(); err != nil {
		var status *exec.ExitError
		if ctx.Err() == nil && errors.As(err, &status) && status.ExitCode() == 1 {
			return derrors.Invalid("official sing-box rejected the compiled configuration", validationOperation,
				"path", "config", "validation_code", "singbox.config_rejected", "exit_code", "1").WithWrap(err)
		}
		return singBoxCheckerUnavailable(target, "check", err)
	}
	return nil
}

func singBoxCheckerUnavailable(target, phase string, cause error) error {
	err := derrors.Unavailable("official sing-box "+target+" checker is unavailable", validationOperation,
		"phase", phase)
	var status *exec.ExitError
	if errors.As(cause, &status) {
		err = err.WithContext("exit_code", strconv.Itoa(status.ExitCode()))
	}
	return err.WithWrap(cause)
}
