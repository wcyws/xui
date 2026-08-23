package common_test

import (
	"errors"
	"testing"

	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/node/ipc/common"
)

func TestValidateCommandVersion(t *testing.T) {
	tests := []struct {
		name      string
		version   string
		wantError bool
	}{
		{
			name:      "supported version",
			version:   command.SchemaVersionV1,
			wantError: false,
		},
		{
			name:      "zero value",
			version:   "",
			wantError: true,
		},
		{
			name:      "older version",
			version:   "command.xui/v0",
			wantError: true,
		},
		{
			name:      "future version",
			version:   "command.xui/v2",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := common.ValidateCommandVersion(command.CommandRequest{SchemaVersion: tt.version})
			if !tt.wantError {
				if err != nil {
					t.Fatalf("ValidateCommandVersion() error = %v, want nil", err)
				}
				return
			}

			if err == nil {
				t.Fatal("ValidateCommandVersion() error = nil, want unsupported-version error")
			}
			var domainErr *derrors.DomainError
			if !errors.As(err, &domainErr) {
				t.Fatalf("ValidateCommandVersion() error type = %T, want *errors.DomainError", err)
			}
			if domainErr.Code != common.CodeCommandVersionUnsupported {
				t.Fatalf("error code = %q, want %q", domainErr.Code, common.CodeCommandVersionUnsupported)
			}
			if got := contextValue(domainErr, "event"); got != common.EventCommandVersionUnsupported {
				t.Fatalf("error event = %q, want %q", got, common.EventCommandVersionUnsupported)
			}
			if got := contextValue(domainErr, "schema_version"); got != tt.version {
				t.Fatalf("error schema_version = %q, want %q", got, tt.version)
			}
		})
	}
}
