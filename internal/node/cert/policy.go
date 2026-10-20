package cert

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	PolicyCommand = "cert.policy.apply"
	IssueCommand  = "cert.issue"
	RenewCommand  = "cert.renew"
)

// Policy is private execution input, never a public response or Task payload.
type Policy struct {
	ProfileID       string  `json:"profile_id"`
	NodeID          string  `json:"node_id"`
	Hostname        string  `json:"hostname"`
	ProviderID      string  `json:"provider_id"`
	ZoneID          string  `json:"zone_id"`
	Token           string  `json:"token"`
	CADirectory     string  `json:"ca_directory"`
	AccountEmail    *string `json:"account_email,omitempty"`
	CertificatePath string  `json:"certificate_path"`
	PrivateKeyPath  string  `json:"private_key_path"`
}
type SavedPolicy struct {
	Policy     Policy    `json:"policy"`
	ReceivedAt time.Time `json:"received_at"`
}
type PolicyReceipt struct {
	ProfileID  string    `json:"profile_id"`
	NodeID     string    `json:"node_id"`
	ReceivedAt time.Time `json:"received_at"`
	Received   bool      `json:"received"`
}
type ProfileRequest struct {
	ProfileID string `json:"profile_id"`
}
type RenewRequest struct {
	ProfileID string `json:"profile_id"`
	Force     *bool  `json:"force"`
}

func DecodePolicy(raw []byte) (Policy, error) {
	var value Policy
	if err := decodeCertificateJSON(raw, &value); err != nil {
		return value, err
	}
	return value, value.Validate()
}
func DecodeProfileRequest(raw []byte) (ProfileRequest, error) {
	var value ProfileRequest
	if err := decodeCertificateJSON(raw, &value); err != nil {
		return value, err
	}
	if strings.TrimSpace(value.ProfileID) == "" {
		return value, errors.New("profile_id is required")
	}
	return value, nil
}
func DecodeRenewRequest(raw []byte) (RenewRequest, error) {
	var value RenewRequest
	if err := decodeCertificateJSON(raw, &value); err != nil {
		return value, err
	}
	if strings.TrimSpace(value.ProfileID) == "" || value.Force == nil || !*value.Force {
		return value, errors.New("profile_id and force:true are required")
	}
	return value, nil
}
func decodeCertificateJSON(raw []byte, value any) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(value); err != nil {
		return errors.New("invalid certificate request")
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return errors.New("invalid certificate request")
	}
	return nil
}
func (p Policy) Validate() error {
	if strings.TrimSpace(p.ProfileID) == "" || strings.TrimSpace(p.NodeID) == "" || strings.TrimSpace(p.ProviderID) == "" || strings.TrimSpace(p.ZoneID) == "" || strings.TrimSpace(p.Token) == "" {
		return errors.New("certificate policy requires explicit identity and provider")
	}
	if !ValidHostname(p.Hostname) {
		return errors.New("invalid hostname")
	}
	u, err := url.Parse(p.CADirectory)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
		return errors.New("explicit HTTPS ACME directory URL is required")
	}
	if !filepath.IsAbs(p.CertificatePath) || !filepath.IsAbs(p.PrivateKeyPath) || filepath.Clean(p.CertificatePath) == filepath.Clean(p.PrivateKeyPath) {
		return errors.New("distinct absolute certificate paths are required")
	}
	return nil
}
func ValidHostname(name string) bool {
	if name != strings.TrimSpace(name) || net.ParseIP(name) != nil {
		return false
	}
	name = strings.TrimPrefix(name, "*.")
	if len(name) > 253 || !strings.Contains(name, ".") {
		return false
	}
	for _, label := range strings.Split(name, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, c := range label {
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-') {
				return false
			}
		}
	}
	return true
}
func profileDirectory(root, id string) string {
	hash := sha256.Sum256([]byte(id))
	return filepath.Join(root, hex.EncodeToString(hash[:]))
}
func writePrivateJSON(path string, value any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	staged, err := stageFile(path, raw, 0600)
	if err != nil {
		return err
	}
	if err := os.Rename(staged, path); err != nil {
		_ = os.Remove(staged)
		return err
	}
	return nil
}
func readJSONFile(path string, value any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, value); err != nil {
		return fmt.Errorf("decode certificate state: %w", err)
	}
	return nil
}
