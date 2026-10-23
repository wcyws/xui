package export_test

import (
	"bytes"
	"crypto/ecdh"
	"crypto/mlkem"
	"encoding/base64"
	"encoding/json"
	"net/url"
	"reflect"
	"strings"
	"testing"

	ex "github.com/wcyws/xui/internal/controller/export"
)

func TestVLESSEncryptionFinalPublicProjection(t *testing.T) {
	enc := base64.RawURLEncoding.EncodeToString
	private := bytes.Repeat([]byte{29}, 32)
	seed := bytes.Repeat([]byte{83}, 64)
	x, _ := ecdh.X25519().NewPrivateKey(private)
	pq, _ := mlkem.NewDecapsulationKey768(seed)
	xPublic, pqPublic := enc(x.PublicKey().Bytes()), enc(pq.EncapsulationKey().Bytes())
	for _, mode := range []string{"native", "xorpub", "random"} {
		for _, auth := range []struct{ name, server, public string }{
			{"x25519", enc(private), xPublic},
			{"mlkem", enc(seed), pqPublic},
			{"ordered-relays", enc(seed) + "." + enc(private), pqPublic + "." + xPublic},
			// Build/New use the successfully decoded prefix, including a key with
			// embedded CRLF; text length does not identify the key type.
			{"decoded-bytes", enc(private)[:20] + "\r\n" + enc(private)[20:], xPublic},
		} {
			t.Run(mode+"/"+auth.name, func(t *testing.T) {
				source := "mlkem768x25519plus." + mode + ".0-1200s.100-35-80.25-0-3." + auth.server
				expected := "mlkem768x25519plus." + mode + ".0rtt." + auth.public
				e := ex.PreparedEndpoint{Row: ex.Row{Protocol: "vless", Status: "exportable", Reasons: []ex.Reason{}}, Selection: ex.Selection{Advertised: ex.Advertised{Host: "127.0.0.1", Port: 32173}}, Final: map[string]any{"settings": map[string]any{"decryption": source}, "streamSettings": map[string]any{"network": "raw", "security": "none"}}, Member: map[string]any{"id": "d0712171-9ac0-4fd9-8217-100000000001"}, Path: "compiled.inbounds[3]"}
				before, _ := json.Marshal(e.Final)
				link, reason, err := ex.RenderVLESS(e)
				if err != nil || reason != nil {
					t.Fatal(reason, err)
				}
				u, err := url.Parse(link)
				if err != nil {
					t.Fatal(err)
				}
				if u.Query().Get("encryption") != expected {
					t.Fatal("public encryption differs")
				}
				raw, err := ex.ExportRawLinks([]ex.PreparedEndpoint{e})
				if err != nil || raw.Artifact == nil {
					t.Fatal(err)
				}
				native, err := ex.ExportXrayClientJSON([]ex.PreparedEndpoint{e}, 32176)
				if err != nil || native.Artifact == nil {
					t.Fatal(err)
				}
				var config struct {
					Outbounds []struct{ Settings struct{ Encryption string } }
				}
				if err = json.Unmarshal([]byte(native.Artifact.Content), &config); err != nil {
					t.Fatal(err)
				}
				if config.Outbounds[0].Settings.Encryption != expected || !reflect.DeepEqual(native.Rows, raw.Rows) {
					t.Fatal("original native projection differs")
				}
				encoded, err := ex.ExportBase64([]ex.PreparedEndpoint{e})
				if err != nil {
					t.Fatal(err)
				}
				decoded, err := base64.StdEncoding.DecodeString(encoded.Artifact.Content)
				if err != nil || string(decoded) != raw.Artifact.Content {
					t.Fatal("whole-file bytes differ")
				}
				for _, result := range []ex.ExportResult{raw, native, encoded} {
					b, _ := json.Marshal(result)
					for _, secret := range []string{enc(private), enc(seed), source} {
						if strings.Contains(string(b), secret) {
							t.Fatal("server secret in public result")
						}
					}
				}
				after, _ := json.Marshal(e.Final)
				if !bytes.Equal(before, after) {
					t.Fatal("final source mutated")
				}
			})
		}
	}
}

func TestVLESSEncryptionInvalidSourceHasNoArtifact(t *testing.T) {
	key := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{29}, 32))
	prefix := "mlkem768x25519plus.native.600s."
	for _, source := range []string{"", "mlkem", "mlkem768x25519plus.unknown.600s." + key, "mlkem768x25519plus.native.seconds." + key, prefix + "short", prefix + base64.RawURLEncoding.EncodeToString(make([]byte, 33)), prefix + "100-34-35." + key, prefix + "100-40000-40000.100-1-1.100-40000-40000." + key, prefix + key + ".100-35-35", prefix + "100-35-35", prefix + key + "."} {
		t.Run(source[:min(len(source), 34)], func(t *testing.T) {
			e := ex.PreparedEndpoint{Row: ex.Row{Protocol: "vless", Status: "exportable", Reasons: []ex.Reason{}}, Final: map[string]any{"settings": map[string]any{"decryption": source}}, Member: map[string]any{"id": "d0712171-9ac0-4fd9-8217-100000000001"}, Path: "compiled.inbounds[7]"}
			for _, render := range []func([]ex.PreparedEndpoint) (ex.ExportResult, error){ex.ExportRawLinks, ex.ExportBase64, func(e []ex.PreparedEndpoint) (ex.ExportResult, error) { return ex.ExportXrayClientJSON(e, 32176) }} {
				result, err := render([]ex.PreparedEndpoint{e})
				if err != nil || result.Artifact != nil || result.Rows[0].URI != nil || result.Rows[0].Status != "unsupported" {
					t.Fatal("invalid source was exported", err)
				}
				r := result.Rows[0].Reasons
				if len(r) != 1 || r[0].Code != "unsupported_parameter" || r[0].Path != "compiled.inbounds[7].settings.decryption" {
					t.Fatal(r)
				}
			}
		})
	}
}
