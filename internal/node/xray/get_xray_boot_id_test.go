package xray_test

import (
	"testing"

	"github.com/wcyws/xui/internal/node/xray"
)

func TestGetXrayBootIDIsStableAndChangesWithProcessIdentity(t *testing.T) {
	const (
		pid       = 4242
		starttime = uint64(987654321)
	)

	identity := xray.GetXrayBootID(pid, starttime)
	if got := xray.GetXrayBootID(pid, starttime); got != identity {
		t.Fatalf("GetXrayBootID() = %q on repeat call, want %q", got, identity)
	}
	if got := xray.GetXrayBootID(pid+1, starttime); got == identity {
		t.Fatalf("GetXrayBootID() = %q after PID change, want a different identity", got)
	}
	if got := xray.GetXrayBootID(pid, starttime+1); got == identity {
		t.Fatalf("GetXrayBootID() = %q after starttime change, want a different identity", got)
	}
}
