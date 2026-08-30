package security

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestRenderVLESSEncryptionRendersFieldsBySide(t *testing.T) {
	config := VLESSProtocolConfig{
		Decryption: "none",
		Encryption: "zero",
		Flow:       "xtls-rprx-vision",
	}

	inbound, err := RenderVLESSEncryption(config, transport.SideInbound)
	if err != nil {
		t.Fatalf("RenderVLESSEncryption(inbound) error = %v", err)
	}
	if want := (VLESSEncryptionJSON{
		Decryption: "none",
		Flow:       "xtls-rprx-vision",
	}); !reflect.DeepEqual(inbound, want) {
		t.Fatalf("inbound output = %#v, want %#v", inbound, want)
	}
	assertVLESSEncryptionJSON(t, inbound, `{"decryption":"none","flow":"xtls-rprx-vision"}`)

	outbound, err := RenderVLESSEncryption(config, transport.SideOutbound)
	if err != nil {
		t.Fatalf("RenderVLESSEncryption(outbound) error = %v", err)
	}
	if want := (VLESSEncryptionJSON{
		Encryption: "zero",
		Flow:       "xtls-rprx-vision",
	}); !reflect.DeepEqual(outbound, want) {
		t.Fatalf("outbound output = %#v, want %#v", outbound, want)
	}
	assertVLESSEncryptionJSON(t, outbound, `{"encryption":"zero","flow":"xtls-rprx-vision"}`)
}

func TestRenderVLESSEncryptionRejectsInvalidSideWithZeroOutput(t *testing.T) {
	side := transport.Side("invalid")
	got, err := RenderVLESSEncryption(VLESSProtocolConfig{
		Decryption: "none",
		Encryption: "zero",
		Flow:       "xtls-rprx-vision",
	}, side)

	if !reflect.DeepEqual(got, VLESSEncryptionJSON{}) {
		t.Fatalf("output = %#v, want zero output", got)
	}
	if err == nil {
		t.Fatal("error = nil, want typed error")
	}
	if !errors.Is(err, ErrRenderVLESSEncryption) {
		t.Fatalf("errors.Is(err, ErrRenderVLESSEncryption) = false; err=%v", err)
	}
	if gotCode, ok := derr.CodeOf(err); !ok || gotCode != CodeRenderVLESSEncryption {
		t.Fatalf("CodeOf(err) = (%q, %v), want (%q, true)", gotCode, ok, CodeRenderVLESSEncryption)
	}
	if !strings.Contains(err.Error(), "side="+string(side)) ||
		!strings.Contains(err.Error(), "path=side") ||
		!strings.Contains(err.Error(), "validation_code="+CodeUnsupportedSide) {
		t.Fatalf("error = %v, want invalid side context", err)
	}
}

func TestRenderVLESSEncryptionIsDeterministicAndDoesNotMutateInput(t *testing.T) {
	config := VLESSProtocolConfig{
		Decryption: "none",
		Encryption: "zero",
		Flow:       "xtls-rprx-vision",
	}
	wantConfig := config

	first, firstErr := RenderVLESSEncryption(config, transport.SideOutbound)
	second, secondErr := RenderVLESSEncryption(config, transport.SideOutbound)
	if firstErr != nil || secondErr != nil {
		t.Fatalf("RenderVLESSEncryption() errors = %v, %v", firstErr, secondErr)
	}
	if first != second {
		t.Fatalf("repeated results differ: first=%#v second=%#v", first, second)
	}
	if config != wantConfig {
		t.Fatalf("RenderVLESSEncryption() mutated input: got=%#v want=%#v", config, wantConfig)
	}
}

func assertVLESSEncryptionJSON(t *testing.T, value VLESSEncryptionJSON, want string) {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if string(encoded) != want {
		t.Fatalf("JSON = %s, want %s", encoded, want)
	}
}
