package transport

import (
	"net/url"
	"strings"
)

const (
	CodeUnsupportedHysteriaMasqueradeType = "transport.hysteria_masquerade_type_unsupported"
	CodeMissingHysteriaMasqueradeDir      = "transport.hysteria_masquerade_dir_missing"
	CodeInvalidHysteriaMasqueradeURL      = "transport.hysteria_masquerade_url_invalid"
	CodeInvalidHysteriaMasqueradeStatus   = "transport.hysteria_masquerade_status_code_invalid"
	CodeUnsupportedHysteriaMasqueradeSide = "transport.hysteria_masquerade_side_unsupported"
)

// HysteriaMasqueradeSettings preserves authored optional inbound fields.
type HysteriaMasqueradeSettings struct {
	Type        *string            `json:"Type,omitempty"`
	Dir         *string            `json:"Dir,omitempty"`
	URL         *string            `json:"URL,omitempty"`
	RewriteHost *bool              `json:"RewriteHost,omitempty"`
	Insecure    *bool              `json:"Insecure,omitempty"`
	Content     *string            `json:"Content,omitempty"`
	Headers     *map[string]string `json:"Headers,omitempty"`
	StatusCode  *int32             `json:"StatusCode,omitempty"`
}

// HysteriaMasqueradeJSON is the independent Core wire representation.
type HysteriaMasqueradeJSON struct {
	Type        *string            `json:"type,omitempty"`
	Dir         *string            `json:"dir,omitempty"`
	URL         *string            `json:"url,omitempty"`
	RewriteHost *bool              `json:"rewriteHost,omitempty"`
	Insecure    *bool              `json:"insecure,omitempty"`
	Content     *string            `json:"content,omitempty"`
	Headers     *map[string]string `json:"headers,omitempty"`
	StatusCode  *int32             `json:"statusCode,omitempty"`
}

// CloneHysteriaSettings detaches the arm, object, scalar pointers and headers.
func CloneHysteriaSettings(settings HysteriaSettings) HysteriaSettings {
	clone := settings
	if settings.Masquerade != nil {
		m := *settings.Masquerade
		m.Type = cloneHysteriaValue(m.Type)
		m.Dir = cloneHysteriaValue(m.Dir)
		m.URL = cloneHysteriaValue(m.URL)
		m.RewriteHost = cloneHysteriaValue(m.RewriteHost)
		m.Insecure = cloneHysteriaValue(m.Insecure)
		m.Content = cloneHysteriaValue(m.Content)
		m.StatusCode = cloneHysteriaValue(m.StatusCode)
		if m.Headers != nil {
			var headers map[string]string
			if *m.Headers != nil {
				headers = make(map[string]string, len(*m.Headers))
				for key, value := range *m.Headers {
					headers[key] = value
				}
			}
			m.Headers = &headers
		}
		clone.Masquerade = &m
	}
	return clone
}

func cloneHysteriaValue[T any](value *T) *T {
	if value == nil {
		return nil
	}
	clone := *value
	return &clone
}

func renderHysteriaMasquerade(settings *HysteriaMasqueradeSettings) *HysteriaMasqueradeJSON {
	if settings == nil {
		return nil
	}
	m := CloneHysteriaSettings(HysteriaSettings{Masquerade: settings}).Masquerade
	return &HysteriaMasqueradeJSON{
		Type: m.Type, Dir: m.Dir, URL: m.URL, RewriteHost: m.RewriteHost,
		Insecure: m.Insecure, Content: m.Content, Headers: m.Headers, StatusCode: m.StatusCode,
	}
}

func validateHysteriaMasquerade(m *HysteriaMasqueradeSettings, findings *[]Validation) {
	if m == nil {
		return
	}
	typeName := ""
	if m.Type != nil {
		typeName = strings.ToLower(*m.Type)
	}
	switch typeName {
	case "", "404":
	case "file":
		if m.Dir == nil || *m.Dir == "" {
			*findings = append(*findings, Validation{Code: CodeMissingHysteriaMasqueradeDir, Path: "config.hysteria.masquerade.dir"})
		}
	case "proxy":
		valid := false
		if m.URL != nil {
			u, err := url.Parse(*m.URL)
			valid = err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
		}
		if !valid {
			*findings = append(*findings, Validation{Code: CodeInvalidHysteriaMasqueradeURL, Path: "config.hysteria.masquerade.url"})
		}
	case "string":
		if m.StatusCode != nil && *m.StatusCode != 0 && (*m.StatusCode < 100 || *m.StatusCode > 999) {
			*findings = append(*findings, Validation{Code: CodeInvalidHysteriaMasqueradeStatus, Path: "config.hysteria.masquerade.statusCode"})
		}
	default:
		*findings = append(*findings, Validation{Code: CodeUnsupportedHysteriaMasqueradeType, Path: "config.hysteria.masquerade.type"})
	}
}
