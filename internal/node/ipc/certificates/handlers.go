//go:build linux

package certificates

import (
	"context"
	"encoding/json"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/node/cert"
)

func Register(registry interface {
	RegisterCommand(string, command.Handler) error
}, service *cert.Service) error {
	for _, entry := range []struct {
		name    string
		handler command.Handler
	}{
		{cert.PolicyCommand, func(ctx context.Context, raw []byte) ([]byte, error) {
			p, err := payload(raw)
			if err != nil {
				return nil, err
			}
			in, err := cert.DecodePolicy(p)
			if err != nil {
				return nil, safeError(err)
			}
			out, err := service.ApplyCertificatePolicy(ctx, in)
			return encode(out, err)
		}},
		{cert.IssueCommand, func(ctx context.Context, raw []byte) ([]byte, error) {
			p, err := payload(raw)
			if err != nil {
				return nil, err
			}
			in, err := cert.DecodeProfileRequest(p)
			if err != nil {
				return nil, safeError(err)
			}
			out, err := service.IssueCertificate(ctx, in.ProfileID)
			return encode(out, err)
		}},
		{cert.RenewCommand, func(ctx context.Context, raw []byte) ([]byte, error) {
			p, err := payload(raw)
			if err != nil {
				return nil, err
			}
			in, err := cert.DecodeRenewRequest(p)
			if err != nil {
				return nil, safeError(err)
			}
			out, err := service.RenewCertificates(ctx, time.Now(), in.ProfileID, true)
			return encode(out, err)
		}},
	} {
		if err := registry.RegisterCommand(entry.name, entry.handler); err != nil {
			return err
		}
	}
	return nil
}
func payload(raw []byte) (json.RawMessage, error) {
	var request command.CommandRequest
	if err := json.Unmarshal(raw, &request); err != nil {
		return nil, safeError(err)
	}
	return request.Payload, nil
}
func encode(value any, cause error) ([]byte, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, safeError(err)
	}
	if cause != nil {
		return raw, safeError(cause)
	}
	return raw, nil
}
func safeError(cause error) error {
	return derrors.New("node.certificate_failed", "Certificate operation failed").WithOp("ipc.certificates").WithContext("event", "CMD_CERTIFICATE").WithWrap(cause)
}
