package traffic

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"time"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
)

const NodeResetCommand = "traffic.reset"

type NodeResetRequest struct {
	NodeID string `json:"node_id"`
}

// NodeResetResponse separates the transaction from its subsequent execution.
// CycleUsage is the value at the commit point, never a current observation.
type NodeResetResponse struct {
	NodeID         string                                `json:"node_id"`
	ResetCommitted *bool                                 `json:"reset_committed"`
	ResetEpoch     *time.Time                            `json:"reset_epoch"`
	NodeCycleUsage *int64                                `json:"node_cycle_usage"`
	Execution      string                                `json:"execution"`
	Enforcement    *trafficpolicy.EligibilityEnforcement `json:"enforcement"`
	Recovery       *trafficpolicy.EligibilityRecovery    `json:"recovery"`
	FailurePhase   string                                `json:"failure_phase"`
}

func DecodeNodeResetRequest(raw []byte) (NodeResetRequest, error) {
	var r NodeResetRequest
	d := json.NewDecoder(bytes.NewReader(raw))
	start, err := d.Token()
	if err != nil {
		return r, err
	}
	if start != json.Delim('{') {
		return r, errors.New("Node reset object required")
	}
	if !d.More() {
		return r, errors.New("node_id required")
	}
	key, err := d.Token()
	if err != nil {
		return r, err
	}
	if key != "node_id" {
		return r, errors.New("only node_id is accepted")
	}
	var id *string
	if err := d.Decode(&id); err != nil {
		return r, err
	}
	if id == nil || strings.TrimSpace(*id) == "" {
		return r, errors.New("node_id must be a nonempty string")
	}
	if d.More() {
		return r, errors.New("only one node_id is accepted")
	}
	if _, err := d.Token(); err != nil {
		return r, err
	}
	if _, err := d.Token(); err != io.EOF {
		return r, errors.New("single Node reset object required")
	}
	r.NodeID = *id
	return r, nil
}
