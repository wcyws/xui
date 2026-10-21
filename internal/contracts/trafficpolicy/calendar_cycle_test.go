package trafficpolicy

import (
	"encoding/json"
	"os"
	"testing"
	"time"
)

func calendarTime(t *testing.T, s string) time.Time {
	t.Helper()
	v, e := time.Parse(time.RFC3339Nano, s)
	if e != nil {
		t.Fatal(e)
	}
	return v
}

// The thin proof entry lets the manager supply independently frozen UTC
// oracles to this same real provider, without a second driver or clock.
func TestCalendarInputOracles(t *testing.T) {
	path := os.Getenv("XUI_CALENDAR_PROOF_INPUT")
	if path == "" {
		t.Skip("explicit external oracle input not selected")
	}
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	var input struct {
		Oracles []struct {
			Kind, First, Next, Now, Latest string
			AfterNext                      string `json:"after_next"`
			LatestNext                     string `json:"latest_next"`
		} `json:"calendar_oracles"`
	}
	if e = json.Unmarshal(raw, &input); e != nil || len(input.Oracles) == 0 {
		t.Fatal("explicit calendar oracles required", e)
	}
	for _, c := range input.Oracles {
		p := FixedResetPolicy{Kind: c.Kind, FirstResetAt: calendarTime(t, c.First)}
		if e = p.Validate(); e != nil {
			t.Fatal(e)
		}
		next, e := p.Next(p.FirstResetAt)
		if e != nil || next.Format(time.RFC3339Nano) != c.Next {
			t.Fatal(c, next, e)
		}
		if c.AfterNext != "" {
			v, e := p.Next(next)
			if e != nil || v.Format(time.RFC3339Nano) != c.AfterNext {
				t.Fatal(c, v, e)
			}
		}
		if c.Now != "" {
			v, ok := p.LatestDue(calendarTime(t, c.Now))
			if !ok || v.Format(time.RFC3339Nano) != c.Latest {
				t.Fatal(c, v, ok)
			}
			if c.LatestNext != "" {
				n, e := p.Next(v)
				if e != nil || n.Format(time.RFC3339Nano) != c.LatestNext {
					t.Fatal(c, n, e)
				}
			}
		}
		t.Logf("external oracle literal=%s kind=%s next=%s PASS", c.First, c.Kind, c.Next)
	}
}
func TestCalendarBoundariesAndFixedOracle(t *testing.T) {
	for _, c := range []struct{ kind, first, next, third, now, latest string }{
		{"monthly", "2027-01-31T04:05:06.123456789Z", "2027-02-28T04:05:06.123456789Z", "2027-03-31T04:05:06.123456789Z", "2027-06-15T00:00:00Z", "2027-05-31T04:05:06.123456789Z"},
		{"monthly", "2028-01-31T14:15:16.987654321Z", "2028-02-29T14:15:16.987654321Z", "2028-03-31T14:15:16.987654321Z", "2032-03-01T00:00:00Z", "2032-02-29T14:15:16.987654321Z"},
		{"weekly", "2026-12-29T08:09:10.222333444Z", "2027-01-05T08:09:10.222333444Z", "2027-01-12T08:09:10.222333444Z", "2027-01-14T00:00:00Z", "2027-01-12T08:09:10.222333444Z"},
		{"daily", "2026-12-31T09:10:11.444333222Z", "2027-01-01T09:10:11.444333222Z", "2027-01-02T09:10:11.444333222Z", "2027-01-06T08:00:00Z", "2027-01-05T09:10:11.444333222Z"},
	} {
		t.Run(c.kind+c.first, func(t *testing.T) {
			p := FixedResetPolicy{Kind: c.kind, FirstResetAt: calendarTime(t, c.first)}
			if e := p.Validate(); e != nil {
				t.Fatal(e)
			}
			n, e := p.Next(p.FirstResetAt)
			if e != nil || n.Format(time.RFC3339Nano) != c.next {
				t.Fatal(n, e)
			}
			n, e = p.Next(n)
			if e != nil || n.Format(time.RFC3339Nano) != c.third {
				t.Fatal(n, e)
			}
			due, ok := p.LatestDue(calendarTime(t, c.now))
			if !ok || due.Format(time.RFC3339Nano) != c.latest {
				t.Fatal(due, ok)
			}
			if _, ok = p.LatestDue(p.FirstResetAt.Add(-time.Nanosecond)); ok {
				t.Fatal("before first")
			}
			for _, at := range []time.Time{p.FirstResetAt, calendarTime(t, c.next), calendarTime(t, c.third)} {
				got, ok := p.LatestDue(at)
				if !ok || !got.Equal(at) {
					t.Fatal(got, at)
				}
				prior, ok := p.LatestDue(at.Add(-time.Nanosecond))
				if ok && !prior.Before(at) {
					t.Fatal("nanosecond boundary", prior)
				}
			}
			raw, e := json.Marshal(p)
			if e != nil || string(raw) != `{"kind":"`+c.kind+`","first_reset_at":"`+c.first+`"}` {
				t.Fatal(string(raw), e)
			}
			var back FixedResetPolicy
			if e = json.Unmarshal(raw, &back); e != nil || !SameResetPolicy(&p, &back) {
				t.Fatal(back, e)
			}
			t.Logf("wire=%s id=%s latest=%s", raw, p.ID(), due.Format(time.RFC3339Nano))
		})
	}
	fixed := FixedResetPolicy{Kind: "fixed", FirstResetAt: calendarTime(t, "2026-10-14T12:30:00Z"), IntervalSeconds: 149}
	raw, _ := json.Marshal(fixed)
	if string(raw) != `{"kind":"fixed","first_reset_at":"2026-10-14T12:30:00Z","interval_seconds":149}` || fixed.ID() != "4b0e13f95ee2ae114bca2e22e8f176dbcd42675900068f0aa23d93d6b50d9572" {
		t.Fatal(string(raw), fixed.ID())
	}
	if NodeQuotaContentID(5, NodeUsageModeOutboundOnly) != "55a4aa4c0ae4a0c600b4619ca0bcea63342230ce71ebfce634b6915deb79f219" || NodeQuotaContentID(5, NodeUsageModeOutboundOnly, &fixed) != "4548960bce76ec9bad9ca3f8b770aeabfbd1297cf64f76444d79986c1516c4ad" {
		t.Fatal("fixed quota ID changed")
	}
}
func TestCalendarStrictWireAndRepresentableRange(t *testing.T) {
	for _, raw := range []string{
		`{"kind":"daily"}`, `{"kind":"daily","first_reset_at":null}`, `{"kind":null,"first_reset_at":"2027-01-01T00:00:00Z"}`,
		`{"kind":"daily","first_reset_at":"2027-01-01T00:00:00Z","interval_seconds":0}`, `{"kind":"weekly","first_reset_at":"2027-01-01T00:00:00Z","interval_seconds":null}`,
		`{"kind":"monthly","first_reset_at":"2027-01-01T00:00:00Z","day":31}`, `{"kind":"daily","kind":"daily","first_reset_at":"2027-01-01T00:00:00Z"}`,
		`{"kind":"daily","first_reset_at":"2027-01-01T00:00:00+08:00"}`, `{"kind":"other","first_reset_at":"2027-01-01T00:00:00Z"}`,
	} {
		if json.Unmarshal([]byte(raw), &FixedResetPolicy{}) == nil {
			t.Fatal("accepted", raw)
		}
	}
	for _, kind := range []string{"daily", "weekly", "monthly"} {
		p := FixedResetPolicy{Kind: kind, FirstResetAt: calendarTime(t, "0001-01-31T01:02:03.123456789Z")}
		now := calendarTime(t, "9999-12-31T23:59:59.999999999Z")
		due, ok := p.LatestDue(now)
		if !ok || due.After(now) || due.Year() != 9999 {
			t.Fatal(kind, due)
		}
		if _, e := p.Next(now); e == nil {
			t.Fatal("overflow accepted", kind)
		}
	}
}
