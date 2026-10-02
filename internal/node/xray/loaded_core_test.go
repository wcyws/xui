package xray

import (
	"context"
	"encoding/json"
	"testing"
)

func TestGetLoadedCoreUsesExactLoadedArgumentsAndRejectsAmbiguity(t *testing.T) {
	want := ConfiguredCore{Binary: "/opt/xui/xray real", ConfigPath: "/etc/xui/config active.json"}
	fixed := []string{"/usr/bin/env", "-u", "xray.location.confdir", "-u", "XRAY_LOCATION_CONFDIR", "--", want.Binary, "run", "-config", want.ConfigPath}
	for _, tc := range []struct {
		name      string
		argv      []string
		multiple  bool
		wantError bool
	}{
		{name: "stopped fixed binding preserves spaces", argv: fixed},
		{name: "stopped direct binding lacks confdir evidence", argv: fixed[6:], wantError: true},
		{name: "extra config argument", argv: append(append([]string{}, fixed...), "-config", "/other.json"), wantError: true},
		{name: "multiple ExecStart commands", argv: fixed, multiple: true, wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := [][]any{{tc.argv[0], tc.argv, false, 0, 0, 0, 0, 0, 0, 0}}
			if tc.multiple {
				data = append(data, data[0])
			}
			property, err := json.Marshal(map[string]any{"type": "a(sasbttttuii)", "data": data})
			if err != nil {
				t.Fatal(err)
			}
			provider := NewRuntimeStatusProvider()
			provider.runner = &startConfiguredCoreCommandFake{responses: []startConfiguredCoreCommandResponse{
				{output: []byte(`{"type":"o","data":["/org/freedesktop/systemd1/unit/xray_2eservice"]}`)},
				{output: property},
				{output: []byte("MainPID=0\nExecMainStartTimestamp=n/a\nExecMainStatus=0\n")},
			}}
			got, err := provider.GetLoadedCore(context.Background())
			if tc.wantError {
				if err == nil || got != (ConfiguredCore{}) {
					t.Fatalf("ambiguous binding accepted: %+v %v", got, err)
				}
			} else if err != nil || got != want {
				t.Fatalf("loaded binding = %+v %v, want %+v", got, err, want)
			}
		})
	}
}
