//go:build linux

package bootstrap

import (
	"context"
	"strings"
	"testing"
)

func TestConfirmedBootstrapRetainsCommonHealthAndSnapshotRequirements(t *testing.T) {
	f := newExistingCoreFixture(t)
	out, err := NewService(nil, nil, f, nil, nil, nil).ConfirmExistingCore(context.Background(), "new-operation", f.plan, f.input, func(Result, int) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	for _, which := range []string{"unhealthy", "wrong-node"} {
		t.Run(which, func(t *testing.T) {
			r := *out.Receipt
			if which == "unhealthy" {
				health := *r.Health
				health.CoreHealthy = false
				r.Health = &health
			} else {
				r.Snapshot = []byte(strings.Replace(string(r.Snapshot), f.plan.NodeID, "wrong-node", 1))
			}
			if VerifyConfirmedBootstrap(f.plan, r, *out.Confirmation) == nil {
				t.Fatal("confirmation bypassed original management facts")
			}
		})
	}
}
