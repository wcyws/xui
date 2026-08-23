package app

import (
	"bytes"
	"encoding/base64"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/controller/credentials"
)

const (
	startupPreflightTestCertificate = `-----BEGIN CERTIFICATE-----
MIIBhTCCASugAwIBAgIQIRi6zePL6mKjOipn+dNuaTAKBggqhkjOPQQDAjASMRAw
DgYDVQQKEwdBY21lIENvMB4XDTE3MTAyMDE5NDMwNloXDTE4MTAyMDE5NDMwNlow
EjEQMA4GA1UEChMHQWNtZSBDbzBZMBMGByqGSM49AgEGCCqGSM49AwEHA0IABD0d
7VNhbWvZLWPuj/RtHFjvtJBEwOkhbN/BnnE8rnZR8+sbwnc/KhCk3FhnpHZnQz7B
5aETbbIgmuvewdjvSBSjYzBhMA4GA1UdDwEB/wQEAwICpDATBgNVHSUEDDAKBggr
BgEFBQcDATAPBgNVHRMBAf8EBTADAQH/MCkGA1UdEQQiMCCCDmxvY2FsaG9zdDo1
NDUzgg4xMjcuMC4wLjE6NTQ1MzAKBggqhkjOPQQDAgNIADBFAiEA2zpJEPQyz6/l
Wf86aX6PepsntZv2GYlA5UpabfT2EZICICpJ5h/iI+i341gBmLiAFQOyTDT+/wQc
6MF9+Yw1Yy0t
-----END CERTIFICATE-----
`
	startupPreflightTestPrivateKey = `-----BEGIN EC PRIVATE KEY-----
MHcCAQEEIIrYSSNQFaA2Hwf1duRSxKtLYX5CB04fSeQ6tF1aY/PuoAoGCCqGSM49
AwEHoUQDQgAEPR3tU2Fta9ktY+6P9G0cWO+0kETA6SFs38GecTyudlHz6xvCdz8q
EKTcWGekdmdDPsHloRNtsiCa697B2O9IFA==
-----END EC PRIVATE KEY-----
`
)

func TestLoadControllerSecretCodec_EnvironmentPrecedesFile(t *testing.T) {
	keyPath := filepath.Join(t.TempDir(), "secret-key")
	if err := os.WriteFile(keyPath, []byte("not-valid-file-key"), 0o600); err != nil {
		t.Fatalf("write invalid file key: %v", err)
	}

	codec, err := LoadControllerSecretCodec(ControllerConfig{
		SecretKeyValue: encodeStartupPreflightTestKey(),
		SecretKeyFile:  keyPath,
	})
	if err != nil {
		t.Fatalf("LoadControllerSecretCodec() error = %v", err)
	}
	assertUsableStartupPreflightCodec(t, codec)
}

func TestLoadControllerSecretCodec_FileFallbackAllowsOneLineEnding(t *testing.T) {
	for _, test := range []struct {
		name   string
		suffix string
	}{
		{name: "no line ending"},
		{name: "LF", suffix: "\n"},
		{name: "CRLF", suffix: "\r\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			keyPath := filepath.Join(t.TempDir(), "secret-key")
			if err := os.WriteFile(keyPath, []byte(encodeStartupPreflightTestKey()+test.suffix), 0o600); err != nil {
				t.Fatalf("write file key: %v", err)
			}

			codec, err := LoadControllerSecretCodec(ControllerConfig{SecretKeyFile: keyPath})
			if err != nil {
				t.Fatalf("LoadControllerSecretCodec() error = %v", err)
			}
			assertUsableStartupPreflightCodec(t, codec)
		})
	}
}

func TestLoadControllerSecretCodec_SelectedSourceFailuresAreStructuredAndSafe(t *testing.T) {
	validKey := encodeStartupPreflightTestKey()
	invalidSecret := "not-valid-secret-material"
	logOutput := captureStartupPreflightLogs(t)

	fileWithValidKey := filepath.Join(t.TempDir(), "valid-secret-key")
	if err := os.WriteFile(fileWithValidKey, []byte(validKey), 0o600); err != nil {
		t.Fatalf("write valid file key: %v", err)
	}
	fileWithInvalidKey := filepath.Join(t.TempDir(), "invalid-secret-key")
	if err := os.WriteFile(fileWithInvalidKey, []byte("invalid-file-key"), 0o600); err != nil {
		t.Fatalf("write invalid file key: %v", err)
	}

	cases := []struct {
		name       string
		cfg        ControllerConfig
		wantPhase  string
		wantCause  func(error) bool
		secretLeak string
	}{
		{
			name: "invalid environment does not fall back",
			cfg: ControllerConfig{
				SecretKeyValue: invalidSecret,
				SecretKeyFile:  fileWithValidKey,
			},
			wantPhase:  "secret_env_decode",
			secretLeak: invalidSecret,
			wantCause: func(err error) bool {
				var decodeErr base64.CorruptInputError
				return errors.As(err, &decodeErr)
			},
		},
		{
			name: "environment whitespace is rejected",
			cfg: ControllerConfig{
				SecretKeyValue: validKey + "\n",
				SecretKeyFile:  fileWithValidKey,
			},
			wantPhase:  "secret_env_format",
			secretLeak: validKey,
		},
		{
			name:       "invalid file",
			cfg:        ControllerConfig{SecretKeyFile: fileWithInvalidKey},
			wantPhase:  "secret_file_decode",
			secretLeak: "invalid-file-key",
			wantCause: func(err error) bool {
				var decodeErr base64.CorruptInputError
				return errors.As(err, &decodeErr)
			},
		},
		{
			name:      "missing file",
			cfg:       ControllerConfig{SecretKeyFile: filepath.Join(t.TempDir(), "missing-secret-key")},
			wantPhase: "secret_file_read",
			wantCause: func(err error) bool {
				var pathErr *os.PathError
				return errors.As(err, &pathErr)
			},
		},
		{
			name: "wrong file length",
			cfg: func() ControllerConfig {
				keyPath := filepath.Join(t.TempDir(), "short-secret-key")
				if err := os.WriteFile(keyPath, []byte(base64.StdEncoding.EncodeToString([]byte("short"))), 0o600); err != nil {
					t.Fatalf("write short file key: %v", err)
				}
				return ControllerConfig{SecretKeyFile: keyPath}
			}(),
			wantPhase: "secret_file_length",
		},
		{
			name: "file embedded whitespace",
			cfg: func() ControllerConfig {
				keyPath := filepath.Join(t.TempDir(), "whitespace-secret-key")
				if err := os.WriteFile(keyPath, []byte(validKey[:10]+"\t"+validKey[10:]), 0o600); err != nil {
					t.Fatalf("write whitespace file key: %v", err)
				}
				return ControllerConfig{SecretKeyFile: keyPath}
			}(),
			wantPhase: "secret_file_format",
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			_, err := LoadControllerSecretCodec(test.cfg)
			assertConfigFailure(t, err, test.wantPhase)
			if test.wantCause != nil && !test.wantCause(err) {
				t.Fatalf("error = %T: %v, does not preserve expected cause", err, err)
			}
			if test.secretLeak != "" && (strings.Contains(err.Error(), test.secretLeak) || strings.Contains(logOutput.String(), test.secretLeak)) {
				t.Fatalf("secret material leaked in error/log: %q", test.secretLeak)
			}
		})
	}
}

func TestLoadControllerTLSCertificate_LoadsMatchingPair(t *testing.T) {
	dir := t.TempDir()
	certificatePath := filepath.Join(dir, "certificate.pem")
	privateKeyPath := filepath.Join(dir, "private-key.pem")
	if err := os.WriteFile(certificatePath, []byte(startupPreflightTestCertificate), 0o600); err != nil {
		t.Fatalf("write certificate: %v", err)
	}
	if err := os.WriteFile(privateKeyPath, []byte(startupPreflightTestPrivateKey), 0o600); err != nil {
		t.Fatalf("write private key: %v", err)
	}

	certificate, err := LoadControllerTLSCertificate(ControllerConfig{
		HTTPSEnabled:         true,
		HTTPSCertificateFile: certificatePath,
		HTTPSPrivateKeyFile:  privateKeyPath,
	})
	if err != nil {
		t.Fatalf("LoadControllerTLSCertificate() error = %v", err)
	}
	if certificate == nil || len(certificate.Certificate) != 1 || certificate.PrivateKey == nil {
		t.Fatalf("certificate = %#v, want one certificate and private key", certificate)
	}
}

func TestLoadControllerTLSCertificate_RejectsInvalidPair(t *testing.T) {
	dir := t.TempDir()
	certificatePath := filepath.Join(dir, "certificate.pem")
	privateKeyPath := filepath.Join(dir, "private-key.pem")
	if err := os.WriteFile(certificatePath, []byte(startupPreflightTestCertificate), 0o600); err != nil {
		t.Fatalf("write certificate: %v", err)
	}
	if err := os.WriteFile(privateKeyPath, []byte("not-a-private-key"), 0o600); err != nil {
		t.Fatalf("write invalid private key: %v", err)
	}

	_, err := LoadControllerTLSCertificate(ControllerConfig{
		HTTPSEnabled:         true,
		HTTPSCertificateFile: certificatePath,
		HTTPSPrivateKeyFile:  privateKeyPath,
	})
	assertConfigFailure(t, err, "tls_pair")
}

func TestLoadControllerTLSCertificate_EnabledMissingPairPreservesCause(t *testing.T) {
	_, err := LoadControllerTLSCertificate(ControllerConfig{
		HTTPSEnabled:         true,
		HTTPSCertificateFile: filepath.Join(t.TempDir(), "missing-certificate.pem"),
		HTTPSPrivateKeyFile:  filepath.Join(t.TempDir(), "missing-private-key.pem"),
	})
	assertConfigFailure(t, err, "tls_pair")
	var pathErr *os.PathError
	if !errors.As(err, &pathErr) {
		t.Fatalf("error = %T: %v, does not preserve missing-file cause", err, err)
	}
}

func TestLoadControllerTLSCertificate_DisabledDoesNotReadFiles(t *testing.T) {
	certificate, err := LoadControllerTLSCertificate(ControllerConfig{
		HTTPSEnabled:         false,
		HTTPSCertificateFile: filepath.Join(t.TempDir(), "missing-certificate.pem"),
		HTTPSPrivateKeyFile:  filepath.Join(t.TempDir(), "missing-private-key.pem"),
	})
	if err != nil {
		t.Fatalf("LoadControllerTLSCertificate() error = %v", err)
	}
	if certificate != nil {
		t.Fatalf("certificate = %#v, want nil when HTTPS is disabled", certificate)
	}
}

func encodeStartupPreflightTestKey() string {
	return base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))
}

func assertUsableStartupPreflightCodec(t *testing.T, codec credentials.SecretCodec) {
	t.Helper()
	stored := codec.Encode([]byte("startup-preflight-secret"))
	if stored.IsErr() {
		t.Fatalf("SecretCodec.Encode() error = %v", stored.Err())
	}
	plain := codec.Decode(stored.Value())
	if plain.IsErr() {
		t.Fatalf("SecretCodec.Decode() error = %v", plain.Err())
	}
	if string(plain.Value()) != "startup-preflight-secret" {
		t.Fatalf("SecretCodec.Decode() = %q, want original secret", plain.Value())
	}
}

func captureStartupPreflightLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var output bytes.Buffer
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&output, nil)))
	t.Cleanup(func() { slog.SetDefault(previousLogger) })
	return &output
}
