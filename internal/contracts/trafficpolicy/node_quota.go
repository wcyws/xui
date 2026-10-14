package trafficpolicy

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

const NodeQuotaCommand = "traffic.policy.apply"

type ReceivedNodeQuota struct {
	PolicyID           string            `json:"policy_id"`
	NodeQuotaBytes     int64             `json:"node_quota_bytes"`
	NodeUsageMode      NodeUsageMode     `json:"node_usage_mode"`
	ResetPolicy        *FixedResetPolicy `json:"reset_policy,omitempty"`
	ResetPolicyPresent bool              `json:"-"`
}
type NodeQuotaRequest struct {
	NodeID string `json:"node_id"`
	ReceivedNodeQuota
}

func NodeQuotaContentID(quota int64, mode NodeUsageMode, reset ...*FixedResetPolicy) string {
	values := []any{quota, mode}
	if len(reset) > 0 {
		values = append(values, reset[0])
	}
	return contentID(values)
}
func contentID(values []any) string {
	raw, _ := json.Marshal(values)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}
func (r ReceivedNodeQuota) Validate() error {
	if r.NodeQuotaBytes < 0 || !r.NodeUsageMode.Valid() {
		return errors.New("invalid Node quota or mode")
	}
	expected := NodeQuotaContentID(r.NodeQuotaBytes, r.NodeUsageMode)
	if r.ResetPolicyPresent {
		if r.ResetPolicy != nil {
			if err := r.ResetPolicy.Validate(); err != nil {
				return err
			}
		}
		expected = NodeQuotaContentID(r.NodeQuotaBytes, r.NodeUsageMode, r.ResetPolicy)
	}
	if r.PolicyID != expected {
		return errors.New("Node quota content ID mismatch")
	}
	return nil
}
func DecodeNodeQuotaRequest(raw []byte) (NodeQuotaRequest, error) {
	var r NodeQuotaRequest
	if err := decodeNodeQuota(raw, &r, true); err != nil {
		return r, err
	}
	if strings.TrimSpace(r.NodeID) == "" {
		return r, errors.New("node_id is required")
	}
	return r, r.Validate()
}
func DecodeReceivedNodeQuota(raw []byte) (ReceivedNodeQuota, error) {
	var r ReceivedNodeQuota
	if err := decodeNodeQuota(raw, &r, false); err != nil {
		return r, err
	}
	return r, r.Validate()
}
func (r ReceivedNodeQuota) MarshalJSON() ([]byte, error) {
	type legacy struct {
		PolicyID       string        `json:"policy_id"`
		NodeQuotaBytes int64         `json:"node_quota_bytes"`
		NodeUsageMode  NodeUsageMode `json:"node_usage_mode"`
	}
	old := legacy{r.PolicyID, r.NodeQuotaBytes, r.NodeUsageMode}
	if !r.ResetPolicyPresent {
		return json.Marshal(old)
	}
	return json.Marshal(struct {
		legacy
		ResetPolicy *FixedResetPolicy `json:"reset_policy"`
	}{old, r.ResetPolicy})
}

// Marshal the outer request explicitly so the embedded value does not hide NodeID.
func (r NodeQuotaRequest) MarshalJSON() ([]byte, error) {
	raw, err := r.ReceivedNodeQuota.MarshalJSON()
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err = json.Unmarshal(raw, &fields); err != nil {
		return nil, err
	}
	fields["node_id"], err = json.Marshal(r.NodeID)
	if err != nil {
		return nil, err
	}
	return json.Marshal(fields)
}
func decodeNodeQuota(raw []byte, dst any, node bool) error {
	allowed := []string{"policy_id", "node_quota_bytes", "node_usage_mode", "reset_policy"}
	if node {
		allowed = append(allowed, "node_id")
	}
	fields, err := StrictObject(raw, allowed...)
	if err != nil {
		return err
	}
	for _, key := range allowed {
		if key == "reset_policy" {
			continue
		}
		v, found := fields[key]
		if !found || bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
			return fmt.Errorf("%s is required and must not be null", key)
		}
	}
	if err = json.Unmarshal(raw, dst); err != nil {
		return err
	}
	_, present := fields["reset_policy"]
	switch r := dst.(type) {
	case *NodeQuotaRequest:
		r.ResetPolicyPresent = present
	case *ReceivedNodeQuota:
		r.ResetPolicyPresent = present
	}
	return nil
}

type NodeQuotaResponse struct {
	NodeID        string                  `json:"node_id"`
	PolicyID      string                  `json:"policy_id"`
	Saved         bool                    `json:"saved"`
	Applicability string                  `json:"applicability"`
	Execution     string                  `json:"execution"`
	Enforcement   *EligibilityEnforcement `json:"enforcement"`
	Recovery      *EligibilityRecovery    `json:"recovery"`
	FailurePhase  string                  `json:"failure_phase"`
}
