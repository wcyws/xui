package deployment

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/node/slots"
	"github.com/wcyws/xui/internal/node/xray"
	"reflect"
	"runtime"
)

const CommandCoreInstall = "core.install"

type coreInstallRequest struct {
	Plan         xray.CoreInstallPlan `json:"plan"`
	Archive      string               `json:"archive"`
	Architecture string               `json:"architecture"`
}

func NewCoreInstallHandler(nodeID string) command.Handler {
	return func(ctx context.Context, raw []byte) ([]byte, error) {
		var request command.CommandRequest
		var input coreInstallRequest
		if err := json.Unmarshal(raw, &request); err != nil {
			return nil, coreInstallError(err)
		}
		if err := json.Unmarshal(request.Payload, &input); err != nil {
			return nil, coreInstallError(err)
		}
		p := input.Plan
		expected, err := xray.BuildCoreInstallPlan(nodeID, p.Version)
		if err != nil || !reflect.DeepEqual(expected, p) || input.Architecture != runtime.GOARCH {
			return nil, coreInstallError(errors.New("frozen Core install plan mismatch"))
		}
		asset := p.Assets[input.Architecture]
		receipt := xray.CoreInstallReceipt{NodeID: nodeID, CoreType: "xray", Version: p.Version, ReleaseID: p.ReleaseID, SourceCommit: p.SourceCommit, PlanID: p.PlanID, Phase: "verify_archive", Outcome: "failed", Architecture: &input.Architecture}
		result, installErr := slots.InstallCore(ctx, slots.CoreInstallInput{Type: "xray", Version: p.Version, Archive: input.Archive, ArchiveSHA256: asset.ArchiveSHA256, BinarySHA256: asset.BinarySHA256})
		if result.ArchiveSHA256 != "" {
			receipt.ArchiveSHA256 = &result.ArchiveSHA256
		}
		if installErr != nil {
			code := "core_install_failed"
			receipt.Phase = "install"
			switch {
			case errors.Is(installErr, slots.ErrCoreArchiveDigestMismatch):
				code = "core_archive_digest_mismatch"
				receipt.Phase = "verify_archive"
			case errors.Is(installErr, slots.ErrCoreArchiveInvalid):
				code = "core_archive_invalid"
			case errors.Is(installErr, slots.ErrCoreVersionMismatch):
				code = "core_version_mismatch"
			case errors.Is(installErr, slots.ErrCoreExistingConflict):
				code = "core_existing_binary_conflict"
			}
			receipt.ErrorCode = &code
			data, err := json.Marshal(receipt)
			return data, errors.Join(coreInstallError(installErr), err)
		}
		receipt.Phase = "complete"
		receipt.Outcome = "installed"
		if !result.Installed {
			receipt.Outcome = "reused"
		}
		receipt.BinaryPath = &result.Binary
		receipt.BinarySHA256 = &result.SHA256
		receipt.ActualVersion = &result.ActualVersion
		receipt.Installed = &result.Installed
		data, err := json.Marshal(receipt)
		return data, err
	}
}
func coreInstallError(err error) error {
	return derrors.New("node.core_install_failed", "Core installation failed").WithOp("ipc.HandleCoreInstall").WithWrap(err)
}
