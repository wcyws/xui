package transport

import "errors"

// Kind identifies a supported transport configuration.
type Kind string

const (
	KindRaw      Kind = "raw"
	KindXHTTP    Kind = "xhttp"
	KindWS       Kind = "ws"
	KindGRPC     Kind = "grpc"
	KindHysteria Kind = "hysteria"
)

// ErrUnsupportedKind is returned when a transport kind is not supported.
var ErrUnsupportedKind = errors.New("unsupported transport kind")

// RawSettings contains raw transport settings.
type RawSettings struct{}

// XHTTPSettings contains XHTTP transport settings.
type XHTTPSettings struct {
	Mode string
}

// WSSettings contains WebSocket transport settings.
type WSSettings struct {
	Host                string
	Path                string
	Headers             map[string]string
	AcceptProxyProtocol bool
	HeartbeatPeriod     uint32
}

// GRPCSettings contains gRPC transport settings.
type GRPCSettings struct {
	ServiceName         string
	Authority           string
	MultiMode           bool
	IdleTimeout         int32
	HealthCheckTimeout  int32
	PermitWithoutStream bool
	InitialWindowsSize  int32
	UserAgent           string
}

// HysteriaSettings contains Hysteria transport settings.
type HysteriaSettings struct {
	Version        uint32
	UDPIdleTimeout uint32
}

// Config is a transport kind with exactly one matching settings arm active.
type Config struct {
	Kind     Kind
	Raw      *RawSettings
	XHTTP    *XHTTPSettings
	WS       *WSSettings
	GRPC     *GRPCSettings
	Hysteria *HysteriaSettings
}

// CreateTransport creates the in-memory configuration for a supported kind.
func CreateTransport(kind Kind) (Config, error) {
	switch kind {
	case KindRaw:
		return Config{Kind: kind, Raw: &RawSettings{}}, nil
	case KindXHTTP:
		return Config{Kind: kind, XHTTP: &XHTTPSettings{Mode: "auto"}}, nil
	case KindWS:
		return Config{Kind: kind, WS: &WSSettings{}}, nil
	case KindGRPC:
		return Config{Kind: kind, GRPC: &GRPCSettings{}}, nil
	case KindHysteria:
		return Config{
			Kind: kind,
			Hysteria: &HysteriaSettings{
				Version:        2,
				UDPIdleTimeout: 60,
			},
		}, nil
	default:
		return Config{}, ErrUnsupportedKind
	}
}
