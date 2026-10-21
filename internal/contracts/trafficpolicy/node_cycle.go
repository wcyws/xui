package trafficpolicy

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// FixedResetPolicy retains the original carrier for fixed and calendar plans.
// Calendar plans contain only kind and the explicit UTC anchor on the wire.
type FixedResetPolicy struct {
	Kind            string    `json:"kind"`
	FirstResetAt    time.Time `json:"first_reset_at"`
	IntervalSeconds int64     `json:"interval_seconds"`
}

func (p FixedResetPolicy) Validate() error {
	_, offset := p.FirstResetAt.Zone()
	if p.FirstResetAt.IsZero() || p.FirstResetAt.Year() < 1 || p.FirstResetAt.Year() > 9999 || offset != 0 {
		return errors.New("reset requires an explicit UTC time")
	}
	switch p.Kind {
	case "daily", "weekly", "monthly":
		if p.IntervalSeconds != 0 {
			return errors.New("calendar reset must not contain interval seconds")
		}
		_, err := p.Next(p.FirstResetAt)
		return err
	case "fixed":
	default:
		return errors.New("invalid reset kind")
	}
	if p.IntervalSeconds <= 0 {
		return errors.New("fixed reset requires an explicit UTC time and positive integer seconds")
	}
	if p.IntervalSeconds > time.Date(9999, 12, 31, 23, 59, 59, 0, time.UTC).Unix()-p.FirstResetAt.Unix() {
		return errors.New("reset interval exceeds representable UTC time")
	}
	return nil
}
func (p *FixedResetPolicy) UnmarshalJSON(raw []byte) error {
	fields, err := StrictObject(raw, "kind", "first_reset_at", "interval_seconds")
	if err != nil {
		return err
	}
	var kind string
	if err = json.Unmarshal(fields["kind"], &kind); err != nil {
		return err
	}
	if fields["first_reset_at"] == nil || kind == "fixed" && len(fields) != 3 || kind != "fixed" && (len(fields) != 2 || fields["interval_seconds"] != nil) {
		return errors.New("reset fields do not match kind")
	}
	for _, v := range fields {
		if bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
			return errors.New("fixed reset fields must not be null")
		}
	}
	type plain FixedResetPolicy
	*p = FixedResetPolicy{}
	if err = json.Unmarshal(raw, (*plain)(p)); err != nil {
		return err
	}
	_, offset := p.FirstResetAt.Zone()
	if offset != 0 {
		return errors.New("first_reset_at must be UTC")
	}
	p.FirstResetAt = p.FirstResetAt.UTC()
	return p.Validate()
}
func (p FixedResetPolicy) MarshalJSON() ([]byte, error) {
	if p.Kind == "fixed" {
		type plain FixedResetPolicy
		return json.Marshal(plain(p))
	}
	return json.Marshal(struct {
		Kind         string    `json:"kind"`
		FirstResetAt time.Time `json:"first_reset_at"`
	}{p.Kind, p.FirstResetAt.UTC()})
}
func (p *FixedResetPolicy) ID() string {
	if p == nil {
		return ""
	}
	if p.Kind == "fixed" {
		return contentID([]any{p.Kind, p.FirstResetAt.UTC(), p.IntervalSeconds})
	}
	return contentID([]any{p.Kind, p.FirstResetAt.UTC()})
}
func SameResetPolicy(a, b *FixedResetPolicy) bool { return a.ID() == b.ID() }
func (p FixedResetPolicy) Next(after time.Time) (time.Time, error) {
	if p.Kind != "fixed" {
		return p.nextCalendar(after.UTC())
	}
	t := time.Unix(after.Unix()+p.IntervalSeconds, int64(after.Nanosecond())).UTC()
	if t.Year() > 9999 {
		return time.Time{}, errors.New("next reset exceeds representable UTC time")
	}
	return t, nil
}
func (p FixedResetPolicy) LatestDue(now time.Time) (time.Time, bool) {
	if now.Before(p.FirstResetAt) {
		return time.Time{}, false
	}
	if p.Kind != "fixed" {
		return p.latestCalendarDue(now.UTC())
	}
	seconds := now.Unix() - p.FirstResetAt.Unix()
	if now.Nanosecond() < p.FirstResetAt.Nanosecond() {
		seconds--
	}
	steps := seconds / p.IntervalSeconds
	return time.Unix(p.FirstResetAt.Unix()+steps*p.IntervalSeconds, int64(p.FirstResetAt.Nanosecond())).UTC(), true
}

// StrictObject preserves presence and rejects duplicate or unknown fields.
func StrictObject(raw []byte, allowed ...string) (map[string]json.RawMessage, error) {
	d := json.NewDecoder(bytes.NewReader(raw))
	t, err := d.Token()
	if err != nil {
		return nil, err
	}
	if t != json.Delim('{') {
		return nil, errors.New("object required")
	}
	fields := map[string]json.RawMessage{}
	for d.More() {
		t, err = d.Token()
		if err != nil {
			return nil, err
		}
		key := t.(string)
		known := false
		for _, a := range allowed {
			if a == key {
				known = true
				break
			}
		}
		if _, seen := fields[key]; seen || !known {
			return nil, fmt.Errorf("unexpected field %q", key)
		}
		var v json.RawMessage
		if err = d.Decode(&v); err != nil {
			return nil, err
		}
		fields[key] = v
	}
	if _, err = d.Token(); err != nil {
		return nil, err
	}
	if d.More() {
		return nil, errors.New("unexpected trailing value")
	}
	// Unmarshal also rejects non-whitespace trailing data.
	var object map[string]json.RawMessage
	if err = json.Unmarshal(raw, &object); err != nil {
		return nil, err
	}
	return fields, nil
}

// NodeACycleObservation describes a received plan and its latest committed
// boundary. Execution belongs to that boundary, not the current Core window.
type NodeACycleObservation struct {
	NodeID          string            `json:"node_id"`
	ResetPolicy     *FixedResetPolicy `json:"reset_policy"`
	PlanID          *string           `json:"plan_id"`
	NextResetAt     *time.Time        `json:"next_reset_at"`
	LastResetAt     *time.Time        `json:"last_reset_at"`
	LastCommittedAt *time.Time        `json:"last_committed_at"`
	Execution       *string           `json:"execution"`
	FailurePhase    *string           `json:"failure_phase"`
	ObservedAt      time.Time         `json:"observed_at"`
}

func ParseNodeACycleObservation(raw []byte) (NodeACycleObservation, error) {
	var o NodeACycleObservation
	fields, err := StrictObject(raw, "node_id", "reset_policy", "plan_id", "next_reset_at", "last_reset_at", "last_committed_at", "execution", "failure_phase", "observed_at")
	if err != nil {
		return o, err
	}
	if len(fields) != 9 {
		return o, errors.New("incomplete Node A cycle observation")
	}
	if err = json.Unmarshal(raw, &o); err != nil {
		return o, err
	}
	if o.NodeID == "" || o.ObservedAt.IsZero() {
		return o, errors.New("Node A observation identity/time required")
	}
	if o.ResetPolicy == nil && o.NextResetAt != nil {
		return o, errors.New("disabled plan cannot have an arranged boundary")
	}
	if o.ResetPolicy != nil && (o.PlanID == nil || *o.PlanID != o.ResetPolicy.ID() || o.NextResetAt == nil) {
		return o, errors.New("received plan/progress association mismatch")
	}
	if o.LastResetAt == nil {
		if o.LastCommittedAt != nil || o.Execution != nil || o.FailurePhase != nil {
			return o, errors.New("execution without committed boundary")
		}
	} else {
		if o.PlanID == nil || o.LastCommittedAt == nil || o.LastCommittedAt.Before(*o.LastResetAt) || o.Execution == nil {
			return o, errors.New("incomplete committed boundary")
		}
		switch *o.Execution {
		case "pending", "complete", "partial", "unavailable":
		default:
			return o, errors.New("invalid cycle execution")
		}
		if (*o.Execution == "complete" || *o.Execution == "pending") && o.FailurePhase != nil {
			return o, errors.New("unexpected failure phase")
		}
	}
	if o.FailurePhase != nil {
		switch *o.FailurePhase {
		case "owner", "source", "collection", "pairing", "evaluate", "enforcement", "recovery":
		default:
			return o, errors.New("invalid cycle failure phase")
		}
	}
	return o, nil
}
