package security

import (
	"bytes"
	"encoding/hex"
	"errors"
	"testing"
)

func TestGenerateRealityShortIDFormat(t *testing.T) {
	wantBytes := []byte{0x00, 0x01, 0x0a, 0x10, 0x7f, 0x80, 0xfe, 0xff}

	got, err := generateRealityShortID(bytes.NewReader(wantBytes))
	if err != nil {
		t.Fatalf("GenerateRealityShortID() error = %v", err)
	}
	if got != "00010a107f80feff" {
		t.Fatalf("GenerateRealityShortID() = %q, want lowercase hex encoding", got)
	}
	if len(got) != realityShortIDBytes*2 {
		t.Fatalf("GenerateRealityShortID() length = %d, want %d", len(got), realityShortIDBytes*2)
	}

	decoded, err := hex.DecodeString(got)
	if err != nil {
		t.Fatalf("hex.DecodeString(%q) error = %v", got, err)
	}
	if !bytes.Equal(decoded, wantBytes) {
		t.Fatalf("decoded short ID = %x, want %x", decoded, wantBytes)
	}
}

func TestGenerateRealityShortIDPreservesReaderError(t *testing.T) {
	wantErr := errors.New("random source unavailable")
	got, err := generateRealityShortID(readerError{err: wantErr})
	if got != "" {
		t.Fatalf("generateRealityShortID() string = %q, want empty string", got)
	}
	if err != wantErr {
		t.Fatalf("generateRealityShortID() error = %v, want cause %v", err, wantErr)
	}
}

func TestGenerateRealityShortIDProductionReader(t *testing.T) {
	got, err := GenerateRealityShortID()
	if err != nil {
		t.Fatalf("GenerateRealityShortID() error = %v", err)
	}
	if len(got) != realityShortIDBytes*2 {
		t.Fatalf("GenerateRealityShortID() length = %d, want %d", len(got), realityShortIDBytes*2)
	}
	if _, err := hex.DecodeString(got); err != nil {
		t.Fatalf("GenerateRealityShortID() = %q, want hex: %v", got, err)
	}
}

type readerError struct {
	err error
}

func (r readerError) Read([]byte) (int, error) {
	return 0, r.err
}
