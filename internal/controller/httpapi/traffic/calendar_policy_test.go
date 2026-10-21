package traffic_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/clients"
	api "github.com/wcyws/xui/internal/controller/httpapi/traffic"
	"github.com/wcyws/xui/internal/controller/nodes"
	sc "github.com/wcyws/xui/internal/controller/store/clients"
	core "github.com/wcyws/xui/internal/controller/store/core"
	st "github.com/wcyws/xui/internal/controller/store/traffic"
	d "github.com/wcyws/xui/internal/controller/traffic"
)

type calendarNodeReader struct{}

func (calendarNodeReader) Get(_ context.Context, id string) (nodes.Node, error) {
	return nodes.Node{ID: id}, nil
}

type calendarSync struct{ calls int }

func (s *calendarSync) SyncNodeQuota(_ context.Context, p d.NodeQuotaPolicy) (d.NodeQuotaSyncResult, error) {
	s.calls++
	return d.NodeQuotaSyncResult{NodeID: p.NodeID}, errors.New("old strict node rejects calendar")
}
func (s *calendarSync) SyncClientEligibility(_ context.Context, id string) (d.ClientEligibilitySyncResult, error) {
	s.calls++
	return d.ClientEligibilitySyncResult{ClientID: id, Nodes: []d.PerNodeEnforcementResult{}}, errors.New("actual unavailable transport")
}

func TestCalendarPolicyHTTPRealSQLite(t *testing.T) {
	ctx := context.Background()
	db, e := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: t.TempDir() + "/controller.db", DatabaseBusyTimeout: time.Second})
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if _, e = app.RunControllerMigrations(ctx, db); e != nil {
		t.Fatal(e)
	}
	tx := core.NewTransactor(db)
	cr := sc.NewRepository(db, tx)
	if _, e = cr.Create(ctx, clients.GlobalClient{ID: "plover", Name: "Plover", Email: "plover@proof.test", VLESSUUID: "d41e8f41-85bc-4f49-a87b-638165214160", HY2Auth: "plover", XrayUserStatIdentity: "plover@stats.test"}); e != nil {
		t.Fatal(e)
	}
	repo := st.NewRepository(db)
	sync := &calendarSync{}
	s := d.NewTransactionalPolicyService(repo, calendarNodeReader{}, cr, sync, sync, tx)
	for _, node := range []bool{true, false} {
		h := api.NewPolicyHandler(s, node)
		request := func(method, body string) *httptest.ResponseRecorder {
			r := httptest.NewRequest(method, "/", strings.NewReader(body))
			r.SetPathValue("id", "plover")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			return w
		}
		for _, kind := range []string{"daily", "weekly", "monthly"} {
			first := time.Now().UTC().Add(time.Hour).Format(time.RFC3339Nano)
			plan := fmt.Sprintf(`{"kind":%q,"first_reset_at":%q}`, kind, first)
			fields := `"quota_bytes":524288,"node_usage_mode":"outbound_only"`
			if !node {
				fields = `"quota_bytes":393216,"enabled":true`
			}
			w := request(http.MethodPatch, `{`+fields+`,"reset_policy":`+plan+`}`)
			if w.Code != 200 {
				t.Fatal(w.Code, w.Body.String())
			}
			var body struct {
				Data struct {
					Saved  bool
					Policy struct {
						ResetPolicy json.RawMessage `json:"reset_policy"`
					}
					SyncError *d.PolicySyncError `json:"sync_error"`
				}
			}
			if e = json.Unmarshal(w.Body.Bytes(), &body); e != nil || !body.Data.Saved || body.Data.SyncError == nil || string(body.Data.Policy.ResetPolicy) != plan {
				t.Fatal(w.Body.String(), e)
			}
			calls := sync.calls
			w = request(http.MethodGet, "ignored")
			if w.Code != 200 || sync.calls != calls || !strings.Contains(w.Body.String(), plan) {
				t.Fatal("GET mutated/synchronized", w.Body.String())
			}
			for _, bad := range []string{`{"kind":"` + kind + `","first_reset_at":"` + first + `","interval_seconds":0}`, `{"kind":"` + kind + `","first_reset_at":null}`, `{"kind":"` + kind + `","kind":"daily","first_reset_at":"` + first + `"}`, `{"kind":"` + kind + `","first_reset_at":"2030-01-01T01:00:00+01:00"}`, `{"kind":"` + kind + `","first_reset_at":"2020-01-01T00:00:00Z"}`} {
				w = request(http.MethodPatch, `{"reset_policy":`+bad+`}`)
				if w.Code != 400 {
					t.Fatal("accepted invalid", w.Code, w.Body.String())
				}
			}
			w = request(http.MethodPatch, `{"quota_bytes":655360}`)
			if w.Code != 200 || !strings.Contains(w.Body.String(), plan) {
				t.Fatal("absent changed plan", w.Body.String())
			}
			w = request(http.MethodPatch, `{"reset_policy":null}`)
			if w.Code != 200 || !strings.Contains(w.Body.String(), `"reset_policy":null`) {
				t.Fatal(w.Body.String())
			}
			w = request(http.MethodPatch, `{"reset_policy":`+plan+`}`)
			if w.Code != 200 {
				t.Fatal("recent restore", w.Body.String())
			}
			t.Logf("%v %s save/read SQLite with truthful sync failure: %s", node, kind, w.Body.String())
		}
	}
}
