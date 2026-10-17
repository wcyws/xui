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
type RawSettings struct {
	AcceptProxyProtocol *bool      `json:"AcceptProxyProtocol,omitempty"`
	Header              *RawHeader `json:"Header,omitempty"`
}

type RawHeader struct {
	Type     *string      `json:"Type,omitempty"`
	Request  *RawRequest  `json:"Request,omitempty"`
	Response *RawResponse `json:"Response,omitempty"`
}

type RawRequest struct {
	Version *string              `json:"Version,omitempty"`
	Method  *string              `json:"Method,omitempty"`
	Path    *[]string            `json:"Path,omitempty"`
	Headers *map[string][]string `json:"Headers,omitempty"`
}

type RawResponse struct {
	Version *string              `json:"Version,omitempty"`
	Status  *string              `json:"Status,omitempty"`
	Reason  *string              `json:"Reason,omitempty"`
	Headers *map[string][]string `json:"Headers,omitempty"`
}

// XHTTPSettings contains XHTTP transport settings.
type XHTTPSettings struct {
	Host                 *string `json:"Host,omitempty"`
	Path                 *string `json:"Path,omitempty"`
	Mode                 string
	Headers              *map[string]string `json:"Headers,omitempty"`
	XPaddingBytes        *XHTTPRange        `json:"XPaddingBytes,omitempty"`
	XPaddingObfsMode     *bool              `json:"XPaddingObfsMode,omitempty"`
	XPaddingKey          *string            `json:"XPaddingKey,omitempty"`
	XPaddingHeader       *string            `json:"XPaddingHeader,omitempty"`
	XPaddingPlacement    *string            `json:"XPaddingPlacement,omitempty"`
	XPaddingMethod       *string            `json:"XPaddingMethod,omitempty"`
	SessionIDPlacement   *string            `json:"SessionIDPlacement,omitempty"`
	SessionIDKey         *string            `json:"SessionIDKey,omitempty"`
	SessionIDTable       *string            `json:"SessionIDTable,omitempty"`
	SessionIDLength      *XHTTPRange        `json:"SessionIDLength,omitempty"`
	SeqPlacement         *string            `json:"SeqPlacement,omitempty"`
	SeqKey               *string            `json:"SeqKey,omitempty"`
	UplinkDataPlacement  *string            `json:"UplinkDataPlacement,omitempty"`
	UplinkDataKey        *string            `json:"UplinkDataKey,omitempty"`
	UplinkHTTPMethod     *string            `json:"UplinkHTTPMethod,omitempty"`
	UplinkChunkSize      *XHTTPRange        `json:"UplinkChunkSize,omitempty"`
	NoGRPCHeader         *bool              `json:"NoGRPCHeader,omitempty"`
	NoSSEHeader          *bool              `json:"NoSSEHeader,omitempty"`
	ScMaxEachPostBytes   *XHTTPRange        `json:"ScMaxEachPostBytes,omitempty"`
	ScMinPostsIntervalMs *XHTTPRange        `json:"ScMinPostsIntervalMs,omitempty"`
	ScMaxBufferedPosts   *int64             `json:"ScMaxBufferedPosts,omitempty"`
	ScStreamUpServerSecs *XHTTPRange        `json:"ScStreamUpServerSecs,omitempty"`
	ServerMaxHeaderBytes *int32             `json:"ServerMaxHeaderBytes,omitempty"`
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
	Auth           string `json:"Auth,omitempty"`
	Version        uint32
	UDPIdleTimeout uint32
	Masquerade     *HysteriaMasqueradeSettings `json:"Masquerade,omitempty"`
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
