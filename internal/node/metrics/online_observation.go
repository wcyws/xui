//go:build linux

package metrics

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
)

const XrayOnlineSource = "xray.stats.GetAllOnlineUsers"

// XrayOnline is one generation-checked identity observation, not a connection
// count or a promise that an identity is online when this value is read later.
type XrayOnline struct {
	NodeID      string    `json:"node_id"`
	Source      string    `json:"source"`
	RevisionID  string    `json:"revision_id"`
	CoreType    string    `json:"core_type"`
	CoreVersion string    `json:"core_version"`
	ObservedAt  time.Time `json:"observed_at"`
	ClientIDs   []string  `json:"client_ids"`
}

type XrayOnlineError struct {
	Reason string
	Cause  error
}

func (e *XrayOnlineError) Error() string { return "xray_online." + e.Reason }
func (e *XrayOnlineError) Unwrap() error { return e.Cause }
func XrayOnlineReason(err error) string {
	var e *XrayOnlineError
	if errors.As(err, &e) {
		switch e.Reason {
		case "source_unavailable", "not_enabled", "unsupported", "generation_changed", "read_failed", "identity_unknown":
			return e.Reason
		}
	}
	return "read_failed"
}

// ParseXrayOnline validates only the optional successful extension. A broken
// extension is isolated by the enclosing parser, without weakening raw checks.
func ParseXrayOnline(raw []byte) (XrayOnline, error) {
	var v XrayOnline
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&v); err != nil {
		return v, err
	}
	_, supported := catalog.Lookup(catalog.Xray, v.CoreVersion)
	if v.NodeID == "" || v.RevisionID == "" || v.Source != XrayOnlineSource || v.CoreType != catalog.Xray || !supported || v.ObservedAt.IsZero() || v.ClientIDs == nil || !sort.StringsAreSorted(v.ClientIDs) {
		return XrayOnline{}, fmt.Errorf("invalid online observation")
	}
	for i, id := range v.ClientIDs {
		if id == "" || i > 0 && id == v.ClientIDs[i-1] {
			return XrayOnline{}, fmt.Errorf("invalid online identities")
		}
	}
	return v, nil
}
