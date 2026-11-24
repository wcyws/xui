package drafts

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"strconv"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
)

const singBoxCheckerPath = "/usr/local/lib/xui/sing-box"

func checkSingBox(ctx context.Context, binary string, config []byte) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	version, err := exec.CommandContext(ctx, binary, "version").Output()
	if err != nil {
		return singBoxCheckerUnavailable("version", err)
	}
	if !bytes.HasPrefix(version, []byte("sing-box version "+compiler.SingBoxTargetVersion+"\n")) {
		return singBoxCheckerUnavailable("version", nil)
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
		return singBoxCheckerUnavailable("check", err)
	}
	return nil
}

func singBoxCheckerUnavailable(phase string, cause error) error {
	err := derrors.Unavailable("official sing-box "+compiler.SingBoxTargetVersion+" checker is unavailable", validationOperation,
		"phase", phase)
	var status *exec.ExitError
	if errors.As(cause, &status) {
		err = err.WithContext("exit_code", strconv.Itoa(status.ExitCode()))
	}
	return err.WithWrap(cause)
}
