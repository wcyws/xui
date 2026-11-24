package singbox

import "encoding/json"

// ManagementConfig prepares a cold node with only its loopback management
// endpoint. A saved business Draft is never an input to Bootstrap.
func ManagementConfig(apiAddress string) ([]byte, error) {
	return json.Marshal(map[string]any{
		"outbounds": []map[string]string{{"type": "direct", "tag": "direct"}},
		"route":     map[string]string{"final": "direct"},
		"experimental": map[string]any{
			"clash_api": map[string]string{"external_controller": apiAddress},
		},
	})
}
