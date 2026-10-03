package traffic

import "testing"

func TestNodeResetRequestExactTarget(t *testing.T) {
	for _, raw := range []string{`{}`, `null`, `{"node_id":null}`, `{"node_id":3}`, `{"node_id":"a","node_id":"b"}`, `{"node_id":"a","epoch":"now"}`, `{"id":"a"}`, `{"node_id":"a"} {}`} {
		if _, err := DecodeNodeResetRequest([]byte(raw)); err == nil {
			t.Fatalf("accepted %s", raw)
		}
	}
	r, err := DecodeNodeResetRequest([]byte(`{"node_id":" a "}`))
	if err != nil || r.NodeID != " a " {
		t.Fatalf("exact identity changed: %+v %v", r, err)
	}
}
