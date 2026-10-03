package trafficpolicy

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const EligibilityCommand = "traffic.eligibility.apply"

// ReceivedEligibility identifies content, not a version or an execution receipt.
type ReceivedEligibility struct {
	ClientID  string     `json:"client_id"`
	PolicyID  string     `json:"policy_id"`
	Eligible  bool       `json:"eligible"`
	Reason    string     `json:"reason"`
	ExpiresAt *time.Time `json:"expires_at"`
}
type EligibilityRequest struct {
	NodeID string `json:"node_id"`
	ReceivedEligibility
}

func EligibilityContentID(e ClientEligibility) string {
	var expiry any
	if e.ExpiresAt != nil {
		expiry = e.ExpiresAt.UTC().Format(time.RFC3339Nano)
	}
	raw, _ := json.Marshal([]any{e.ClientID, e.Eligible, e.Reason, expiry})
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}
func (e ReceivedEligibility) Eligibility() ClientEligibility {
	return ClientEligibility{ClientID: e.ClientID, Eligible: e.Eligible, Reason: e.Reason, ExpiresAt: e.ExpiresAt}
}
func (e ReceivedEligibility) Validate() error {
	if strings.TrimSpace(e.ClientID) == "" {
		return errors.New("client_id is required")
	}
	if e.Eligible && e.Reason != "" || !e.Eligible && e.Reason != "disabled" && e.Reason != "expired" && e.Reason != "quota_exhausted" {
		return errors.New("invalid eligibility reason")
	}
	if e.ExpiresAt != nil && e.ExpiresAt.Format(time.RFC3339Nano) != e.ExpiresAt.UTC().Format(time.RFC3339Nano) {
		return errors.New("expires_at must be UTC")
	}
	if e.PolicyID != EligibilityContentID(e.Eligibility()) {
		return errors.New("eligibility content ID mismatch")
	}
	return nil
}

// DecodeEligibilityRequest rejects missing, null (except expiry), additional,
// duplicate and trailing fields before any Node state is changed.
func DecodeEligibilityRequest(raw []byte) (EligibilityRequest, error) {
	var r EligibilityRequest
	if err := decodeEligibilityObject(raw, &r, true); err != nil {
		return r, err
	}
	if strings.TrimSpace(r.NodeID) == "" {
		return r, errors.New("node_id is required")
	}
	return r, r.ReceivedEligibility.Validate()
}
func DecodeReceivedEligibility(raw []byte) (ReceivedEligibility, error) {
	var r ReceivedEligibility
	if err := decodeEligibilityObject(raw, &r, false); err != nil {
		return r, err
	}
	return r, r.Validate()
}
func decodeEligibilityObject(raw []byte, dst any, node bool) error {
	fields := map[string]bool{"client_id": false, "policy_id": false, "eligible": false, "reason": false, "expires_at": false}
	if node {
		fields["node_id"] = false
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	if token != json.Delim('{') {
		return errors.New("eligibility object required")
	}
	for decoder.More() {
		token, err = decoder.Token()
		if err != nil {
			return err
		}
		key, ok := token.(string)
		if !ok {
			return errors.New("field name required")
		}
		seen, known := fields[key]
		if !known || seen {
			return fmt.Errorf("unexpected eligibility field %q", key)
		}
		fields[key] = true
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return err
		}
		if bytes.Equal(value, []byte("null")) && key != "expires_at" {
			return fmt.Errorf("%s must not be null", key)
		}
		if key == "expires_at" && !bytes.Equal(value, []byte("null")) {
			var s string
			if err := json.Unmarshal(value, &s); err != nil {
				return err
			}
			t, err := time.Parse(time.RFC3339Nano, s)
			if err != nil {
				return err
			}
			if s != t.UTC().Format(time.RFC3339Nano) {
				return errors.New("expires_at must be UTC RFC3339Nano")
			}
		}
	}
	if _, err := decoder.Token(); err != nil {
		return err
	}
	for k, seen := range fields {
		if !seen {
			return fmt.Errorf("%s is required", k)
		}
	}
	return json.Unmarshal(raw, dst)
}

type EligibilityResponse struct {
	NodeID        string                  `json:"node_id"`
	ClientID      string                  `json:"client_id"`
	PolicyID      string                  `json:"policy_id"`
	Saved         bool                    `json:"saved"`
	Applicability string                  `json:"applicability"`
	Execution     string                  `json:"execution"`
	Enforcement   *EligibilityEnforcement `json:"enforcement"`
	Recovery      *EligibilityRecovery    `json:"recovery"`
	FailurePhase  string                  `json:"failure_phase"`
}
type EligibilityEnforcement struct {
	NodeID         string              `json:"node_id"`
	RevisionID     string              `json:"revision_id"`
	CoreType       string              `json:"core_type"`
	CoreBootID     string              `json:"core_boot_id"`
	Complete       bool                `json:"complete"`
	CoreRebuilt    bool                `json:"core_rebuilt"`
	ConfigReplaced bool                `json:"config_replaced"`
	Actions        []EligibilityAction `json:"actions"`
	Recorded       []EligibilityRecord `json:"recorded"`
}
type EligibilityAction struct {
	Kind      string `json:"kind"`
	InboundID string `json:"inbound_id"`
	ClientID  string `json:"client_id"`
}
type EligibilityScope struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}
type EligibilityRecord struct {
	Scope   EligibilityScope `json:"scope"`
	Allowed bool             `json:"allowed"`
	Reason  string           `json:"reason"`
}
type EligibilityRecovery struct {
	Restored     bool                    `json:"restored"`
	Enforcement  *EligibilityEnforcement `json:"enforcement"`
	FailurePhase string                  `json:"failure_phase"`
}
