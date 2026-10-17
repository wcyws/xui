package advanced

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	derr "github.com/wcyws/xui/internal/contracts/errors"
)

func TestRenderFinalMaskOmitsEmptySlices(t *testing.T) {
	got, err := RenderFinalMask(FinalMaskConfig{})
	if err != nil {
		t.Fatalf("RenderFinalMask() error = %v", err)
	}
	if !reflect.DeepEqual(got, FinalMaskJSON{}) {
		t.Fatalf("RenderFinalMask() = %#v, want zero output", got)
	}

	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if string(encoded) != `{}` {
		t.Fatalf("JSON = %s, want empty object", encoded)
	}
}

func TestRenderFinalMaskRendersAllFieldsAndJSON(t *testing.T) {
	tcpSettings := json.RawMessage(`{"mode":"prefix"}`)
	udpSettings := json.RawMessage(`{"password":"secret"}`)
	config := FinalMaskConfig{
		TCP: []TCPMask{
			{Type: "header-custom", Settings: &tcpSettings},
			{Type: "fragment"},
		},
		UDP: []UDPMask{
			{Type: "salamander", Settings: &udpSettings},
			{Type: "realm"},
		},
		QuicParams: &QuicParamsConfig{
			Congestion:                  "force-brutal",
			Debug:                       true,
			BbrProfile:                  "aggressive",
			BrutalUp:                    "512kbps",
			BrutalDown:                  "1mbps",
			UdpHop:                      UdpHop{PortList: PortList{Range: []PortRange{{From: 1000, To: 2000}}}, Interval: Int32Range{From: 5, To: 10}},
			InitStreamReceiveWindow:     16384,
			MaxStreamReceiveWindow:      32768,
			InitConnectionReceiveWindow: 65536,
			MaxConnectionReceiveWindow:  131072,
			MaxIdleTimeout:              120,
			KeepAlivePeriod:             60,
			DisablePathMTUDiscovery:     true,
			MaxIncomingStreams:          8,
		},
	}

	got, err := RenderFinalMask(config)
	if err != nil {
		t.Fatalf("RenderFinalMask() error = %v", err)
	}
	want := FinalMaskJSON{
		TCP: []TCPMask{
			{Type: "header-custom", Settings: &tcpSettings},
			{Type: "fragment"},
		},
		UDP: []UDPMask{
			{Type: "salamander", Settings: &udpSettings},
			{Type: "realm"},
		},
		QuicParams: (*QuicParamsJSON)(config.QuicParams),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("RenderFinalMask() = %#v, want %#v", got, want)
	}

	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	wantJSON := `{"tcp":[{"type":"header-custom","settings":{"mode":"prefix"}},{"type":"fragment","settings":null}],"udp":[{"type":"salamander","settings":{"password":"secret"}},{"type":"realm","settings":null}],"quicParams":{"congestion":"force-brutal","debug":true,"bbrProfile":"aggressive","brutalUp":"512kbps","brutalDown":"1mbps","initStreamReceiveWindow":16384,"maxStreamReceiveWindow":32768,"initConnectionReceiveWindow":65536,"maxConnectionReceiveWindow":131072,"maxIdleTimeout":120,"keepAlivePeriod":60,"disablePathMTUDiscovery":true,"maxIncomingStreams":8,"udpHop":{"ports":"1000-2000","interval":"5-10"}}}`
	if string(encoded) != wantJSON {
		t.Fatalf("JSON = %s, want %s", encoded, wantJSON)
	}
}

func TestRenderFinalMaskReturnsZeroOutputForInvalidConfig(t *testing.T) {
	got, err := RenderFinalMask(FinalMaskConfig{
		TCP: []TCPMask{{Type: "unsupported"}},
	})
	if !reflect.DeepEqual(got, FinalMaskJSON{}) {
		t.Fatalf("output = %#v, want zero output", got)
	}
	if err == nil {
		t.Fatal("error = nil, want typed error")
	}
	if !errors.Is(err, ErrRenderFinalMask) {
		t.Fatalf("errors.Is(err, ErrRenderFinalMask) = false; err=%v", err)
	}
	if gotCode, ok := derr.CodeOf(err); !ok || gotCode != CodeRenderFinalMask {
		t.Fatalf("CodeOf(err) = (%q, %v), want (%q, true)", gotCode, ok, CodeRenderFinalMask)
	}
	if !strings.Contains(err.Error(), "path=config.tcp[0].type") ||
		!strings.Contains(err.Error(), "validation_code="+CodeUnsupportedTCPMask) {
		t.Fatalf("error = %v, want stable validation context", err)
	}
}

func TestRenderFinalMaskIsDeterministicAndInputPreserving(t *testing.T) {
	tcpSettings := json.RawMessage(`{"mode":"prefix"}`)
	udpSettings := json.RawMessage(`{"password":"secret"}`)
	config := FinalMaskConfig{
		TCP: []TCPMask{{Type: "header-custom", Settings: &tcpSettings}},
		UDP: []UDPMask{{Type: "salamander", Settings: &udpSettings}},
		QuicParams: &QuicParamsConfig{
			Congestion: "force-brutal",
			BrutalUp:   "512kbps",
			UdpHop: UdpHop{
				PortList: PortList{Range: []PortRange{{From: 1000, To: 2000}}},
				Interval: Int32Range{From: 5, To: 5},
			},
		},
	}
	wantConfig := cloneFinalMaskConfig(config)

	first, firstErr := RenderFinalMask(config)
	second, secondErr := RenderFinalMask(config)
	if firstErr != nil || secondErr != nil {
		t.Fatalf("RenderFinalMask() errors = %v, %v", firstErr, secondErr)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("repeated results differ: first=%#v second=%#v", first, second)
	}

	(*first.TCP[0].Settings)[0] = 'X'
	(*first.UDP[0].Settings)[0] = 'Y'
	first.QuicParams.UdpHop.PortList.Range[0].From = 3000
	if !reflect.DeepEqual(config, wantConfig) {
		t.Fatalf("RenderFinalMask() mutated input: got=%#v want=%#v", config, wantConfig)
	}
	if string(*second.TCP[0].Settings) != `{"mode":"prefix"}` ||
		string(*second.UDP[0].Settings) != `{"password":"secret"}` ||
		second.QuicParams.UdpHop.PortList.Range[0].From != 1000 {
		t.Fatalf("outputs share mutable input: second=%#v", second)
	}
}

func TestRenderFinalMaskUDPHopScalarWire(t *testing.T) {
	for _, tt := range []struct {
		name     string
		interval Int32Range
		ports    []PortRange
		want     string
	}{
		{"zero/nil", Int32Range{}, nil, `{"ports":"","interval":"0"}`},
		{"equal/empty", Int32Range{17, 17}, []PortRange{}, `{"ports":"","interval":"17"}`},
		{"zero endpoint/single", Int32Range{0, 7}, []PortRange{{41071, 41071}}, `{"ports":"41071","interval":"0-7"}`},
		{"reverse/ordered repeats", Int32Range{29, 11}, []PortRange{{44241, 44243}, {44317, 44317}, {44241, 44243}, {0, 0}}, `{"ports":"44241-44243,44317,44241-44243,0","interval":"29-11"}`},
		{"port zero", Int32Range{5, 5}, []PortRange{{0, 0}}, `{"ports":"0","interval":"5"}`},
		{"unvalidated port endpoints preserved", Int32Range{5, 10}, []PortRange{{70000, 1}}, `{"ports":"70000-1","interval":"5-10"}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			source := FinalMaskConfig{QuicParams: &QuicParamsConfig{Congestion: "ReNo", BbrProfile: "StAnDaRd", UdpHop: UdpHop{Interval: tt.interval, PortList: PortList{Range: tt.ports}}}}
			before, _ := json.Marshal(source)
			got, err := RenderFinalMask(source)
			if err != nil {
				t.Fatal(err)
			}
			raw, err := json.Marshal(got)
			if err != nil {
				t.Fatal(err)
			}
			var object struct {
				QuicParams struct {
					UdpHop     json.RawMessage `json:"udpHop"`
					Congestion string          `json:"congestion"`
					BbrProfile string          `json:"bbrProfile"`
				} `json:"quicParams"`
			}
			if err := json.Unmarshal(raw, &object); err != nil {
				t.Fatal(err)
			}
			if string(object.QuicParams.UdpHop) != tt.want || object.QuicParams.Congestion != "ReNo" || object.QuicParams.BbrProfile != "StAnDaRd" {
				t.Fatalf("wire = %s, want hop %s and original case", raw, tt.want)
			}
			after, _ := json.Marshal(source)
			if string(before) != string(after) {
				t.Fatal("persisted typed source changed")
			}
		})
	}
}
