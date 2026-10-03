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
	PolicyID       string        `json:"policy_id"`
	NodeQuotaBytes int64         `json:"node_quota_bytes"`
	NodeUsageMode  NodeUsageMode `json:"node_usage_mode"`
}
type NodeQuotaRequest struct {
	NodeID string `json:"node_id"`
	ReceivedNodeQuota
}

func NodeQuotaContentID(quota int64, mode NodeUsageMode) string {
	raw, _ := json.Marshal([]any{quota, mode})
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}
func (r ReceivedNodeQuota) Validate() error {
	if r.NodeQuotaBytes < 0 || !r.NodeUsageMode.Valid() {
		return errors.New("invalid Node quota or mode")
	}
	if r.PolicyID != NodeQuotaContentID(r.NodeQuotaBytes, r.NodeUsageMode) {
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
func decodeNodeQuota(raw []byte, dst any, node bool) error {
	fields := map[string]bool{"policy_id": false, "node_quota_bytes": false, "node_usage_mode": false}
	if node {
		fields["node_id"] = false
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	token, err := d.Token()
	if err != nil {
		return err
	}
	if token != json.Delim('{') {
		return errors.New("Node quota object required")
	}
	for d.More() {
		token, err := d.Token()
		if err != nil {
			return err
		}
		key, ok := token.(string)
		if !ok {
			return errors.New("field name required")
		}
		seen, known := fields[key]
		if !known || seen {
			return fmt.Errorf("unexpected Node quota field %q", key)
		}
		fields[key] = true
		var value json.RawMessage
		if err := d.Decode(&value); err != nil {
			return err
		}
		if bytes.Equal(value, []byte("null")) {
			return fmt.Errorf("%s must not be null", key)
		}
	}
	if _, err := d.Token(); err != nil {
		return err
	}
	for key, seen := range fields {
		if !seen {
			return fmt.Errorf("%s is required", key)
		}
	}
	return json.Unmarshal(raw, dst)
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
