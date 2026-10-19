//go:build linux

package agent

import "testing"

func TestActualTLSConsumptionCannotTreatUnknownConfigAsUnloaded(t *testing.T) {
	for _, raw := range []string{`null`, `[]`, `{"tlsSettings":"unknown"}`, `{"tlsSettings":{"certificates":"unknown"}}`, `{"tlsSettings":{"certificates":[{"certificateFile":42}]}}`} {
		if _, err := consumesCertificatePaths([]byte(raw), "/tls/fullchain.pem", "/tls/key.pem"); err == nil {
			t.Fatal("unknown active file consumer accepted", raw)
		}
	}
	for _, test := range []struct {
		raw  string
		want bool
	}{
		{`{"inbounds":[{"streamSettings":{"tlsSettings":{"certificates":[{"certificateFile":"/tls/fullchain.pem","keyFile":"/tls/key.pem"}]}}}]}`, true},
		{`{"inbounds":[{"streamSettings":{"tlsSettings":{"certificates":[{"certificateFile":"/other.pem","keyFile":"/other.key"}]}}}],"opaque":"/tls/fullchain.pem"}`, false},
	} {
		actual, err := consumesCertificatePaths([]byte(test.raw), "/tls/fullchain.pem", "/tls/key.pem")
		if err != nil || actual != test.want {
			t.Fatal(actual, err)
		}
	}
}
