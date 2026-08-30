package transport

import derr "github.com/wcyws/xui/internal/contracts/errors"

const (
	// CodeRenderGRPCSettings identifies invalid input to RenderGRPCSettings.
	CodeRenderGRPCSettings derr.Code = "xray.transport.grpc_settings_invalid"

	renderGRPCSettingsOperation = "transport.RenderGRPCSettings"
)

// ErrRenderGRPCSettings matches errors returned by RenderGRPCSettings.
var ErrRenderGRPCSettings = derr.New(CodeRenderGRPCSettings, "grpc settings are invalid")

// GRPCSettingsJSON is the typed gRPC settings JSON surface.
type GRPCSettingsJSON struct {
	ServiceName         string `json:"serviceName"`
	Authority           string `json:"authority"`
	MultiMode           bool   `json:"multiMode"`
	IdleTimeout         int32  `json:"idle_timeout"`
	HealthCheckTimeout  int32  `json:"health_check_timeout"`
	PermitWithoutStream bool   `json:"permit_without_stream"`
	InitialWindowsSize  int32  `json:"initial_windows_size"`
	UserAgent           string `json:"user_agent"`
}

// RenderGRPCSettings validates and renders the typed gRPC settings.
func RenderGRPCSettings(config Config) (GRPCSettingsJSON, error) {
	report := ValidateTransport(KindGRPC, config)
	if !report.Valid {
		finding := report.Findings[0]
		return GRPCSettingsJSON{}, renderGRPCSettingsError(finding.Path, finding.Code)
	}

	idleTimeout := config.GRPC.IdleTimeout
	if idleTimeout <= 0 {
		idleTimeout = 0
	}
	healthCheckTimeout := config.GRPC.HealthCheckTimeout
	if healthCheckTimeout <= 0 {
		healthCheckTimeout = 0
	}
	initialWindowsSize := config.GRPC.InitialWindowsSize
	if initialWindowsSize < 0 {
		initialWindowsSize = 0
	}

	return GRPCSettingsJSON{
		ServiceName:         config.GRPC.ServiceName,
		Authority:           config.GRPC.Authority,
		MultiMode:           config.GRPC.MultiMode,
		IdleTimeout:         idleTimeout,
		HealthCheckTimeout:  healthCheckTimeout,
		PermitWithoutStream: config.GRPC.PermitWithoutStream,
		InitialWindowsSize:  initialWindowsSize,
		UserAgent:           config.GRPC.UserAgent,
	}, nil
}

func renderGRPCSettingsError(path, validationCode string) *derr.DomainError {
	return derr.New(CodeRenderGRPCSettings, "grpc settings validation failed").
		WithOp(renderGRPCSettingsOperation).
		WithContext(
			"path", path,
			"validation_code", validationCode,
		)
}
