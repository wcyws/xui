package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	// EventAppConfigLoaded is the stable event emitted after configuration is
	// loaded and validated.
	EventAppConfigLoaded = "APP_CONFIG_LOADED"
	// EventAppConfigFailed is the stable event emitted for configuration
	// loading or validation failures.
	EventAppConfigFailed = "APP_CONFIG_FAILED"
	// CodeAppConfigFailed identifies a Controller configuration failure.
	CodeAppConfigFailed derrors.Code = "APP_CONFIG_FAILED"
)

const (
	envDatabasePath            = "XUI_CONTROLLER_DB_PATH"
	envDatabaseBusyTimeout     = "XUI_CONTROLLER_DB_BUSY_TIMEOUT"
	envHTTPEnabled             = "XUI_CONTROLLER_HTTP_ENABLED"
	envHTTPBindAddress         = "XUI_CONTROLLER_HTTP_BIND_ADDRESS"
	envHTTPPort                = "XUI_CONTROLLER_HTTP_PORT"
	envHTTPSEnabled            = "XUI_CONTROLLER_HTTPS_ENABLED"
	envHTTPSBindAddress        = "XUI_CONTROLLER_HTTPS_BIND_ADDRESS"
	envHTTPSPort               = "XUI_CONTROLLER_HTTPS_PORT"
	envHTTPSCertificateFile    = "XUI_CONTROLLER_HTTPS_CERTIFICATE_FILE"
	envHTTPSPrivateKeyFile     = "XUI_CONTROLLER_HTTPS_PRIVATE_KEY_FILE"
	envSecretKeyFile           = "XUI_CONTROLLER_SECRET_KEY_FILE"
	envSecretKeyValue          = "XUI_CONTROLLER_SECRET_KEY"
	defaultDatabasePath        = "/var/lib/xui/controller.db"
	defaultDatabaseBusyTimeout = 5 * time.Second
	defaultHTTPPort            = 80
	defaultHTTPSPort           = 443
	defaultSecretKeyFile       = "/run/secrets/xui-controller-secret-key"
)

type controllerConfigJSON struct {
	Database    *controllerDatabaseJSON    `json:"database"`
	HTTP        *controllerHTTPJSON        `json:"http"`
	HTTPS       *controllerHTTPSJSON       `json:"https"`
	SecretCodec *controllerSecretCodecJSON `json:"secret_codec"`
}

type controllerDatabaseJSON struct {
	Path        *string `json:"path"`
	BusyTimeout *string `json:"busy_timeout"`
}

type controllerHTTPJSON struct {
	Enabled     *bool   `json:"enabled"`
	BindAddress *string `json:"bind_address"`
	Port        *int    `json:"port"`
}

type controllerHTTPSJSON struct {
	Enabled         *bool   `json:"enabled"`
	BindAddress     *string `json:"bind_address"`
	Port            *int    `json:"port"`
	CertificateFile *string `json:"certificate_file"`
	PrivateKeyFile  *string `json:"private_key_file"`
}

type controllerSecretCodecJSON struct {
	KeyFile *string `json:"key_file"`
}

// LoadControllerConfig loads the optional JSON configuration and explicit
// environment overrides before validating the resulting process config.
func LoadControllerConfig(path string, env map[string]string) (ControllerConfig, error) {
	cfg := defaultControllerConfig()
	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return ControllerConfig{}, configFailure("file", fmt.Errorf("read configuration file: %w", err))
		}
		var input *controllerConfigJSON
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&input); err != nil {
			return ControllerConfig{}, configFailure("file", fmt.Errorf("decode configuration file: %w", err))
		}
		if input == nil {
			return ControllerConfig{}, configFailure("file", errors.New("configuration file must contain a JSON object"))
		}
		var extra any
		if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
			if err == nil {
				err = errors.New("configuration file must contain one JSON value")
			}
			return ControllerConfig{}, configFailure("file", fmt.Errorf("decode configuration file: %w", err))
		}
		if err := applyJSONConfig(&cfg, *input); err != nil {
			return ControllerConfig{}, configFailure("file", err)
		}
	}

	if err := applyEnvironment(&cfg, env); err != nil {
		return ControllerConfig{}, configFailure("environment", err)
	}
	if err := validateControllerConfig(cfg); err != nil {
		return ControllerConfig{}, configFailure("validation", err)
	}

	logLoadedConfig(path, cfg)
	return cfg, nil
}

func defaultControllerConfig() ControllerConfig {
	return ControllerConfig{
		DatabasePath:        defaultDatabasePath,
		DatabaseBusyTimeout: defaultDatabaseBusyTimeout,
		HTTPEnabled:         true,
		HTTPPort:            defaultHTTPPort,
		HTTPSPort:           defaultHTTPSPort,
		SecretKeyFile:       defaultSecretKeyFile,
	}
}

func applyJSONConfig(cfg *ControllerConfig, input controllerConfigJSON) error {
	if input.Database != nil {
		if input.Database.Path != nil {
			cfg.DatabasePath = *input.Database.Path
		}
		if input.Database.BusyTimeout != nil {
			value, err := time.ParseDuration(*input.Database.BusyTimeout)
			if err != nil {
				return fmt.Errorf("database busy timeout: %w", err)
			}
			cfg.DatabaseBusyTimeout = value
		}
	}
	if input.HTTP != nil {
		if input.HTTP.Enabled != nil {
			cfg.HTTPEnabled = *input.HTTP.Enabled
		}
		if input.HTTP.BindAddress != nil {
			cfg.HTTPBindAddress = *input.HTTP.BindAddress
		}
		if input.HTTP.Port != nil {
			cfg.HTTPPort = *input.HTTP.Port
		}
	}
	if input.HTTPS != nil {
		if input.HTTPS.Enabled != nil {
			cfg.HTTPSEnabled = *input.HTTPS.Enabled
		}
		if input.HTTPS.BindAddress != nil {
			cfg.HTTPSBindAddress = *input.HTTPS.BindAddress
		}
		if input.HTTPS.Port != nil {
			cfg.HTTPSPort = *input.HTTPS.Port
		}
		if input.HTTPS.CertificateFile != nil {
			cfg.HTTPSCertificateFile = *input.HTTPS.CertificateFile
		}
		if input.HTTPS.PrivateKeyFile != nil {
			cfg.HTTPSPrivateKeyFile = *input.HTTPS.PrivateKeyFile
		}
	}
	if input.SecretCodec != nil && input.SecretCodec.KeyFile != nil {
		cfg.SecretKeyFile = *input.SecretCodec.KeyFile
	}
	return nil
}

func applyEnvironment(cfg *ControllerConfig, env map[string]string) error {
	if err := applyEnvBool(env, envHTTPEnabled, &cfg.HTTPEnabled); err != nil {
		return err
	}
	if err := applyEnvBool(env, envHTTPSEnabled, &cfg.HTTPSEnabled); err != nil {
		return err
	}
	if err := applyEnvDuration(env, envDatabaseBusyTimeout, &cfg.DatabaseBusyTimeout); err != nil {
		return err
	}
	if err := applyEnvInt(env, envHTTPPort, &cfg.HTTPPort); err != nil {
		return err
	}
	if err := applyEnvInt(env, envHTTPSPort, &cfg.HTTPSPort); err != nil {
		return err
	}
	applyEnvString(env, envDatabasePath, &cfg.DatabasePath)
	applyEnvString(env, envHTTPBindAddress, &cfg.HTTPBindAddress)
	applyEnvString(env, envHTTPSBindAddress, &cfg.HTTPSBindAddress)
	applyEnvString(env, envHTTPSCertificateFile, &cfg.HTTPSCertificateFile)
	applyEnvString(env, envHTTPSPrivateKeyFile, &cfg.HTTPSPrivateKeyFile)
	applyEnvString(env, envSecretKeyFile, &cfg.SecretKeyFile)
	applyEnvString(env, envSecretKeyValue, &cfg.SecretKeyValue)

	if value, present := env[envSecretKeyValue]; present && strings.TrimSpace(value) == "" {
		return errors.New("XUI_CONTROLLER_SECRET_KEY must not be empty")
	}
	return nil
}

func applyEnvString(env map[string]string, name string, target *string) {
	if value, present := env[name]; present {
		*target = value
	}
}

func applyEnvBool(env map[string]string, name string, target *bool) error {
	value, present := env[name]
	if !present {
		return nil
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	*target = parsed
	return nil
}

func applyEnvDuration(env map[string]string, name string, target *time.Duration) error {
	value, present := env[name]
	if !present {
		return nil
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	*target = parsed
	return nil
}

func applyEnvInt(env map[string]string, name string, target *int) error {
	value, present := env[name]
	if !present {
		return nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	*target = parsed
	return nil
}

func validateControllerConfig(cfg ControllerConfig) error {
	if strings.TrimSpace(cfg.DatabasePath) == "" {
		return errors.New("database path must not be empty")
	}
	if cfg.DatabaseBusyTimeout.Milliseconds() <= 0 {
		return errors.New("database busy timeout must be at least one millisecond")
	}
	if !validPort(cfg.HTTPPort) {
		return fmt.Errorf("HTTP port must be between 1 and 65535")
	}
	if !validPort(cfg.HTTPSPort) {
		return fmt.Errorf("HTTPS port must be between 1 and 65535")
	}
	if !cfg.HTTPEnabled && !cfg.HTTPSEnabled {
		return errors.New("at least one transport must be enabled")
	}
	if cfg.HTTPEnabled {
		if err := validateBindAddress(cfg.HTTPBindAddress); err != nil {
			return fmt.Errorf("HTTP bind address: %w", err)
		}
	}
	if cfg.HTTPSEnabled {
		if err := validateBindAddress(cfg.HTTPSBindAddress); err != nil {
			return fmt.Errorf("HTTPS bind address: %w", err)
		}
		if strings.TrimSpace(cfg.HTTPSCertificateFile) == "" {
			return errors.New("HTTPS certificate file must not be empty when HTTPS is enabled")
		}
		if strings.TrimSpace(cfg.HTTPSPrivateKeyFile) == "" {
			return errors.New("HTTPS private key file must not be empty when HTTPS is enabled")
		}
	}
	if strings.TrimSpace(cfg.SecretKeyValue) == "" && strings.TrimSpace(cfg.SecretKeyFile) == "" {
		return errors.New("secret key file must not be empty when no secret key value is configured")
	}
	return nil
}

func validPort(port int) bool {
	return port >= 1 && port <= 65535
}

func validateBindAddress(address string) error {
	if address == "" || strings.TrimSpace(address) != address {
		return errors.New("must be a non-empty host or IP without a port")
	}
	if strings.ContainsAny(address, "[]/\\") {
		return errors.New("must be a host or IP without a port")
	}
	if _, _, err := net.SplitHostPort(address); err == nil {
		return errors.New("must not include a port")
	}
	if strings.Contains(address, ":") {
		if net.ParseIP(address) == nil {
			return errors.New("must be a host or IP without a port")
		}
		return nil
	}
	if net.ParseIP(address) != nil || validHostname(address) {
		return nil
	}
	return errors.New("must be a host or IP without a port")
}

func validHostname(host string) bool {
	if len(host) > 253 {
		return false
	}
	for _, label := range strings.Split(host, ".") {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, char := range label {
			if (char < 'a' || char > 'z') && (char < 'A' || char > 'Z') &&
				(char < '0' || char > '9') && char != '-' {
				return false
			}
		}
	}
	return true
}

func logLoadedConfig(path string, cfg ControllerConfig) {
	transports := make([]string, 0, 2)
	attrs := []any{
		"config_path", path,
		"database_path", cfg.DatabasePath,
	}
	if cfg.HTTPEnabled {
		transports = append(transports, "http")
		attrs = append(attrs, "http_listen_address", net.JoinHostPort(cfg.HTTPBindAddress, strconv.Itoa(cfg.HTTPPort)))
	}
	if cfg.HTTPSEnabled {
		transports = append(transports, "https")
		attrs = append(attrs, "https_listen_address", net.JoinHostPort(cfg.HTTPSBindAddress, strconv.Itoa(cfg.HTTPSPort)))
	}
	attrs = append(attrs, "enabled_transports", strings.Join(transports, ","))
	slog.Info(EventAppConfigLoaded, attrs...)
}

func configFailure(phase string, cause error) error {
	return configFailureFor("app.LoadControllerConfig", phase, cause)
}

func configFailureFor(op, phase string, cause error) error {
	if cause == nil {
		cause = errors.New("unknown controller configuration failure")
	}
	slog.Error(EventAppConfigFailed, "phase", phase, "error", cause)
	return derrors.New(CodeAppConfigFailed, "controller configuration failed").
		WithOp(op).
		WithContext("event", EventAppConfigFailed, "phase", phase).
		WithWrap(cause)
}
