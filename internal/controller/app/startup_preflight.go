package app

import (
	"crypto/tls"
	"encoding/base64"
	"errors"
	"net/http"
	"os"
	"strings"
	"unicode"

	embeddedspa "github.com/wcyws/xui/internal/controller/app/spa"
	"github.com/wcyws/xui/internal/controller/credentials"
)

const controllerSecretKeySize = 32

// LoadControllerSecretCodec resolves the immutable SecretCodec key before
// startup opens mutable Controller resources. A non-empty SecretKeyValue is
// the only selected source; the key file is considered only when it is empty.
func LoadControllerSecretCodec(cfg ControllerConfig) (credentials.SecretCodec, error) {
	const op = "app.LoadControllerSecretCodec"

	var encoded []byte
	var source string
	if cfg.SecretKeyValue != "" {
		source = "env"
		encoded = []byte(cfg.SecretKeyValue)
	} else {
		source = "file"
		data, err := os.ReadFile(cfg.SecretKeyFile)
		if err != nil {
			return credentials.SecretCodec{}, configFailureFor(op, "secret_file_read", err)
		}
		encoded, err = normalizeSecretKeyFile(data)
		if err != nil {
			return credentials.SecretCodec{}, configFailureFor(op, "secret_file_format", err)
		}
	}

	if containsWhitespace(encoded) {
		return credentials.SecretCodec{}, configFailureFor(
			op,
			"secret_"+source+"_format",
			errors.New("secret codec key must not contain whitespace"),
		)
	}

	decoded, err := base64.StdEncoding.Strict().DecodeString(string(encoded))
	if err != nil {
		return credentials.SecretCodec{}, configFailureFor(op, "secret_"+source+"_decode", err)
	}
	if len(decoded) != controllerSecretKeySize {
		return credentials.SecretCodec{}, configFailureFor(
			op,
			"secret_"+source+"_length",
			errors.New("secret codec key must decode to exactly 32 bytes"),
		)
	}

	codec := credentials.NewSecretCodec(decoded)
	if codec.IsErr() {
		return credentials.SecretCodec{}, configFailureFor(op, "secret_codec", codec.Err())
	}
	return codec.Value(), nil
}

// LoadControllerTLSCertificate preloads the explicit HTTPS certificate and
// private key as one matching pair. Disabled HTTPS deliberately performs no
// filesystem read and returns no certificate.
func LoadControllerTLSCertificate(cfg ControllerConfig) (*tls.Certificate, error) {
	const op = "app.LoadControllerTLSCertificate"

	if !cfg.HTTPSEnabled {
		return nil, nil
	}
	if strings.TrimSpace(cfg.HTTPSCertificateFile) == "" {
		return nil, configFailureFor(op, "tls_config", errors.New("HTTPS certificate file must not be empty"))
	}
	if strings.TrimSpace(cfg.HTTPSPrivateKeyFile) == "" {
		return nil, configFailureFor(op, "tls_config", errors.New("HTTPS private key file must not be empty"))
	}

	certificate, err := tls.LoadX509KeyPair(cfg.HTTPSCertificateFile, cfg.HTTPSPrivateKeyFile)
	if err != nil {
		return nil, configFailureFor(op, "tls_pair", err)
	}
	return &certificate, nil
}

// LoadEmbeddedSPA constructs the compile-time embedded production SPA before
// the process opens its database or starts any listener.
func LoadEmbeddedSPA() (http.Handler, error) {
	const op = "app.LoadEmbeddedSPA"

	handler, err := embeddedspa.NewHandler()
	if err != nil {
		return nil, configFailureFor(op, "spa_embed", err)
	}
	return handler, nil
}

func normalizeSecretKeyFile(data []byte) ([]byte, error) {
	if len(data) > 0 && data[len(data)-1] == '\n' {
		data = data[:len(data)-1]
		if len(data) > 0 && data[len(data)-1] == '\r' {
			data = data[:len(data)-1]
		}
	}
	if containsWhitespace(data) {
		return nil, errors.New("secret codec key file contains disallowed whitespace")
	}
	return data, nil
}

func containsWhitespace(data []byte) bool {
	return strings.IndexFunc(string(data), unicode.IsSpace) >= 0
}
