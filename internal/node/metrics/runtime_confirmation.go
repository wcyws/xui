//go:build linux

package metrics

import (
	"bytes"
	"encoding/json"
	"errors"
	"time"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
)

// RuntimeConfirmation is a fresh, safe observation from the continuous owner.
// It is independent of the persistent running row and of an Apply receipt.
type RuntimeConfirmation struct {
	NodeID      string         `json:"node_id"`
	RevisionID  string         `json:"revision_id"`
	CoreType    string         `json:"core_type"`
	CoreVersion string         `json:"core_version"`
	CoreBootID  string         `json:"core_boot_id"`
	ObservedAt  time.Time      `json:"observed_at"`
	Confirmed   bool           `json:"confirmed"`
	Reason      string         `json:"reason"`
	Limits      *RuntimeLimits `json:"limits"`
}
type RuntimeLimits struct {
	NodeUsageMode       trafficpolicy.NodeUsageMode `json:"node_usage_mode"`
	NodeQuotaBytes      int64                       `json:"node_quota_bytes"`
	NodeCycleUsage      int64                       `json:"node_cycle_usage"`
	ClientEligibilities []RuntimeEligibility        `json:"client_eligibilities"`
	Decisions           []RuntimeDecision           `json:"decisions"`
}
type RuntimeEligibility struct {
	ClientID  string     `json:"client_id"`
	Eligible  bool       `json:"eligible"`
	Reason    string     `json:"reason"`
	ExpiresAt *time.Time `json:"expires_at"`
}
type RuntimeScope struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}
type RuntimeDecision struct {
	Scope   RuntimeScope `json:"scope"`
	Allowed bool         `json:"allowed"`
	Reason  string       `json:"reason"`
}

// RuntimeConfirmationError exposes only a fixed phase while retaining the
// original cause for the Node caller. No path, configuration or stderr is wire.
type RuntimeConfirmationError struct {
	Phase string
	Cause error
}

func (e *RuntimeConfirmationError) Error() string { return "runtime_confirmation." + e.Phase }
func (e *RuntimeConfirmationError) Unwrap() error { return e.Cause }

// ParseRuntimeConfirmation requires the complete extension, including explicit
// false/zero/null fields. Malformed extensions are isolated by the caller.
func ParseRuntimeConfirmation(raw []byte) (RuntimeConfirmation, error) {
	bad := errors.New("invalid runtime confirmation")
	fields, ok := confirmationFields(raw, "node_id", "revision_id", "core_type", "core_version", "core_boot_id", "observed_at", "confirmed", "reason", "limits")
	if !ok {
		return RuntimeConfirmation{}, bad
	}
	var value RuntimeConfirmation
	if json.Unmarshal(raw, &value) != nil || value.NodeID == "" || value.ObservedAt.IsZero() || !confirmationUTC(fields["observed_at"], value.ObservedAt) {
		return RuntimeConfirmation{}, bad
	}
	if !value.Confirmed {
		if value.Limits != nil || value.RevisionID != "" || value.CoreType != "" || value.CoreVersion != "" || value.CoreBootID != "" {
			return RuntimeConfirmation{}, bad
		}
		switch value.Reason {
		case "no_live_window", "window_invalid", "limits_unconfirmed":
			return value, nil
		}
		return RuntimeConfirmation{}, bad
	}
	if value.RevisionID == "" || (value.CoreType != "xray" && value.CoreType != "sing-box") || value.CoreVersion == "" || value.CoreBootID == "" || value.Reason != "" || value.Limits == nil {
		return RuntimeConfirmation{}, bad
	}
	limits, ok := confirmationFields(fields["limits"], "node_usage_mode", "node_quota_bytes", "node_cycle_usage", "client_eligibilities", "decisions")
	if !ok || !value.Limits.NodeUsageMode.Valid() || value.Limits.NodeQuotaBytes < 0 || value.Limits.NodeCycleUsage < 0 {
		return RuntimeConfirmation{}, bad
	}
	var entries []json.RawMessage
	if json.Unmarshal(limits["client_eligibilities"], &entries) != nil || entries == nil {
		return RuntimeConfirmation{}, bad
	}
	for i, entry := range entries {
		ef, ok := confirmationFields(entry, "client_id", "eligible", "reason", "expires_at")
		if !ok {
			return RuntimeConfirmation{}, bad
		}
		e := value.Limits.ClientEligibilities[i]
		if e.ExpiresAt != nil && !confirmationUTC(ef["expires_at"], *e.ExpiresAt) {
			return RuntimeConfirmation{}, bad
		}
		if e.ClientID == "" || (e.Eligible && e.Reason != "") {
			return RuntimeConfirmation{}, bad
		}
		if !e.Eligible && e.Reason != "disabled" && e.Reason != "expired" && e.Reason != "quota_exhausted" {
			return RuntimeConfirmation{}, bad
		}
	}
	if json.Unmarshal(limits["decisions"], &entries) != nil || len(entries) == 0 {
		return RuntimeConfirmation{}, bad
	}
	for i, entry := range entries {
		f, ok := confirmationFields(entry, "scope", "allowed", "reason")
		if !ok {
			return RuntimeConfirmation{}, bad
		}
		if _, ok = confirmationFields(f["scope"], "type", "id"); !ok {
			return RuntimeConfirmation{}, bad
		}
		d := value.Limits.Decisions[i]
		if d.Scope.ID == "" || (d.Scope.Type != "node" && d.Scope.Type != "inbound" && d.Scope.Type != "client" && d.Scope.Type != "service") || (d.Allowed && d.Reason != "") || (!d.Allowed && d.Reason == "") {
			return RuntimeConfirmation{}, bad
		}
	}
	first := value.Limits.Decisions[0]
	if first.Scope.Type != "node" || first.Scope.ID != value.NodeID {
		return RuntimeConfirmation{}, bad
	}
	return value, nil
}
func confirmationFields(raw []byte, names ...string) (map[string]json.RawMessage, bool) {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || fields == nil {
		return nil, false
	}
	for _, name := range names {
		v, ok := fields[name]
		if !ok || (name != "limits" && name != "expires_at" && bytes.Equal(bytes.TrimSpace(v), []byte("null"))) {
			return nil, false
		}
	}
	return fields, true
}

func confirmationUTC(raw []byte, value time.Time) bool {
	var text string
	return json.Unmarshal(raw, &text) == nil && text == value.UTC().Format(time.RFC3339Nano)
}
