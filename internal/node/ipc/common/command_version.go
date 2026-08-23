package common

import (
	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	EventCommandVersionUnsupported              = "COMMAND_VERSION_UNSUPPORTED"
	CodeCommandVersionUnsupported  derrors.Code = "node.ipc_command_version_unsupported"
	commandVersionValidationOp                  = "ipc.ValidateCommandVersion"
)

// ValidateCommandVersion accepts the one currently supported command request
// schema version and rejects every other version.
func ValidateCommandVersion(req command.CommandRequest) error {
	if req.SchemaVersion == command.SchemaVersionV1 {
		return nil
	}

	return derrors.New(CodeCommandVersionUnsupported, "command schema version is unsupported").
		WithOp(commandVersionValidationOp).
		WithContext("event", EventCommandVersionUnsupported, "schema_version", req.SchemaVersion)
}
