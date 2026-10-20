//go:build linux

package telemetry

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"

	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

type StateProvider interface {
	ExportState(context.Context) (command.StateExportResult, error)
	PrepareStateImport(context.Context, command.StateRequest) (command.StateExportResult, error)
}

func NewStateHandler(provider StateProvider, prepare bool) command.Handler {
	return func(ctx context.Context, raw []byte) ([]byte, error) {
		var request command.CommandRequest
		if err := json.Unmarshal(raw, &request); err != nil {
			return nil, err
		}
		var input command.StateRequest
		d := json.NewDecoder(bytes.NewReader(request.Payload))
		d.DisallowUnknownFields()
		if err := d.Decode(&input); err != nil {
			return nil, derrors.Invalid("invalid state request", "state")
		}
		var value command.StateExportResult
		var err error
		if prepare {
			value, err = provider.PrepareStateImport(ctx, input)
		} else {
			value, err = provider.ExportState(ctx)
		}
		data, encodeErr := json.Marshal(value)
		if err != nil {
			err = derrors.New("node.state_failed", "Node state operation failed").WithWrap(err)
		}
		return data, errors.Join(err, encodeErr)
	}
}
