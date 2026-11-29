package export

import (
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/compiler"
)

func TestSingBoxUnsupportedNativeTransportNoArtifact(t *testing.T) {
	for _, tc := range []struct {
		transport any
		path      string
	}{
		{nil, "compiled.inbounds[0].transport"},
		{map[string]any{"type": "httpupgrade", "path": "/outside-scope"}, "compiled.inbounds[0].transport.type"},
		{map[string]any{"type": "grpc"}, "compiled.inbounds[0].transport.service_name"},
		{map[string]any{"type": "grpc", "service_name": nil}, "compiled.inbounds[0].transport.service_name"},
		{map[string]any{"type": "grpc", "service_name": 42}, "compiled.inbounds[0].transport.service_name"},
		{map[string]any{"type": "grpc", "service_name": "ordinary", "authority": ""}, "compiled.inbounds[0].transport.authority"},
		{map[string]any{"type": "ws", "path": "/plain", "max_early_data": 2048}, "compiled.inbounds[0].transport.max_early_data"},
	} {
		e := PreparedEndpoint{
			coreType:  compiler.SingBoxCoreType,
			Path:      "compiled.inbounds[0]",
			Row:       Row{Protocol: "vless", Status: "exportable"},
			Selection: Selection{Advertised: Advertised{Host: "public.example.test", Port: 12345}},
			Final:     map[string]any{"transport": tc.transport},
			Member:    map[string]any{"name": "stat", "uuid": "c74237cf-45be-4afa-9684-0b9b4f7e2921"},
		}
		for _, render := range []func([]PreparedEndpoint) (ExportResult, error){
			ExportRawLinks,
			ExportBase64,
			func(endpoints []PreparedEndpoint) (ExportResult, error) {
				return ExportXrayClientJSON(endpoints, 29283)
			},
		} {
			got, err := render([]PreparedEndpoint{e})
			if err != nil || got.Artifact != nil || len(got.Rows) != 1 || got.Rows[0].URI != nil ||
				got.Rows[0].Status != "unsupported" || len(got.Rows[0].Reasons) != 1 ||
				got.Rows[0].Reasons[0].Code != "unsupported_parameter" || got.Rows[0].Reasons[0].Path != tc.path {
				t.Fatalf("native %v must not produce an artifact: %+v, %v", tc.transport, got, err)
			}
		}
	}
}
