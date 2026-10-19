package templates

import (
	"context"
	"encoding/json"
	"errors"
	domain "github.com/wcyws/xui/internal/controller/templates"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNodeStrictRequestArms(t *testing.T) {
	create := `{"type":"node","name":" literal ","source_node_id":" source "}`
	instantiate := `{"type":"node","target_node_id":" target ","api_address":" explicit literal "}`
	var c templateRequest
	if err := json.Unmarshal([]byte(create), &c); err != nil || c.Invalid || c.Input.Name != " literal " || c.Input.SourceNodeID != " source " {
		t.Fatalf("node create literal lost: %+v %v", c, err)
	}
	var i instantiateRequest
	if err := json.Unmarshal([]byte(instantiate), &i); err != nil || i.Invalid || i.Input.APIAddress != " explicit literal " || i.Input.TargetNodeID != " target " {
		t.Fatalf("node instantiate literal lost: %+v %v", i, err)
	}
	for _, body := range []string{
		`{"type":"node","name":"n"}`,
		`{"type":"node","name":"n","source_node_id":null}`,
		strings.TrimSuffix(create, "}") + `,"source_outbound_id":null}`,
		strings.TrimSuffix(create, "}") + `,"source_inbound_id":"i"}`,
		strings.TrimSuffix(create, "}") + `,"document":{}}`,
	} {
		var request templateRequest
		if err := json.Unmarshal([]byte(body), &request); err != nil || !request.Invalid {
			t.Fatalf("node mixed or missing field accepted: %s %v", body, err)
		}
	}
	for _, body := range []string{
		`{"type":"node","target_node_id":"n"}`,
		`{"type":"node","target_node_id":"n","api_address":null}`,
		strings.TrimSuffix(instantiate, "}") + `,"tag":null}`,
		strings.TrimSuffix(instantiate, "}") + `,"port":1}`,
		strings.TrimSuffix(instantiate, "}") + `,"dialer_proxy_outbound_id":""}`,
	} {
		var request instantiateRequest
		if err := json.Unmarshal([]byte(body), &request); err != nil || !request.Invalid {
			t.Fatalf("node mixed or missing field accepted: %s %v", body, err)
		}
	}
	var wrong instantiateRequest
	if err := json.Unmarshal([]byte(`{"type":"node","target_node_id":"n","api_address":3}`), &wrong); err == nil {
		t.Fatal("wrong node field type accepted")
	}
}

type stub struct {
	calls   int
	failure error
	input   domain.InstantiateInput
}

func (s *stub) CreateTemplate(context.Context, domain.TemplateInput) (domain.TemplateView, error) {
	s.calls++
	return domain.TemplateView{ID: "actual"}, s.failure
}
func (s *stub) UpdateTemplate(context.Context, string, domain.TemplateInput) (domain.TemplateView, error) {
	s.calls++
	return domain.TemplateView{}, s.failure
}
func (s *stub) DeleteTemplate(context.Context, string) (domain.DeleteReport, error) {
	s.calls++
	return domain.DeleteReport{TemplateID: "actual"}, s.failure
}
func (s *stub) ListTemplates(context.Context) ([]domain.TemplateView, error) {
	s.calls++
	return []domain.TemplateView{}, s.failure
}
func (s *stub) GetTemplate(context.Context, string) (domain.TemplateView, error) {
	s.calls++
	return domain.TemplateView{ID: "actual"}, s.failure
}
func (s *stub) InstantiateTemplate(_ context.Context, _ string, input domain.InstantiateInput) (domain.InstantiateResult, error) {
	s.calls++
	s.input = input
	return domain.InstantiateResult{}, s.failure
}

func TestNodeReplacementSelectorPresenceAndType(t *testing.T) {
	base := `{"type":"node","target_node_id":" target ","api_address":" literal "`
	for _, tc := range []struct{ suffix, code string }{
		{`}`, ""}, {`,"replace_document":true}`, ""},
		{`,"replace_document":false}`, "INVALID_ARGUMENT"}, {`,"replace_document":null}`, "INVALID_ARGUMENT"},
		{`,"replace_document":"true"}`, "API_BAD_JSON"}, {`,"replace_document":1}`, "API_BAD_JSON"},
		{`,"replace_document":{}}`, "API_BAD_JSON"}, {`,"replace_document":[]}`, "API_BAD_JSON"},
		{`,"replace_document":true,"tag":null}`, "INVALID_ARGUMENT"},
	} {
		t.Run(tc.suffix, func(t *testing.T) {
			s := &stub{}
			r := httptest.NewRequest("POST", "/", strings.NewReader(base+tc.suffix))
			r.SetPathValue("id", "template")
			w := httptest.NewRecorder()
			NewHandler(s).ServeHTTP(w, r)
			if tc.code == "" {
				if w.Code != 200 || s.calls != 1 || s.input.ReplaceDocument != strings.Contains(tc.suffix, "true") || s.input.TargetNodeID != " target " || s.input.APIAddress != " literal " {
					t.Fatal("selector/literals lost", w.Code, s.input)
				}
			} else if w.Code != 400 || s.calls != 0 || !strings.Contains(w.Body.String(), tc.code) || strings.Contains(w.Body.String(), `"data"`) {
				t.Fatal("invalid selector reached service or wrong envelope", w.Code, w.Body)
			}
		})
	}
	for _, body := range []string{
		`{"target_node_id":"n","tag":"t","dependency_outbound_id":"","dialer_proxy_outbound_id":"","replace_document":null}`,
		`{"type":"inbound","target_node_id":"n","tag":"t","port":1,"default_outbound_id":"","dialer_proxy_outbound_id":"","replace_document":true}`,
	} {
		var request instantiateRequest
		if err := json.Unmarshal([]byte(body), &request); err != nil || !request.Invalid {
			t.Fatal("selector mixed into legacy arm", err)
		}
	}
}
func TestBodyfulSchemaAndBodylessDoNotRead(t *testing.T) {
	s := &stub{}
	h := NewHandler(s)
	for _, tc := range []struct{ body, code string }{
		{`{}`, "INVALID_ARGUMENT"}, {`null`, "INVALID_ARGUMENT"}, {`{"type":"outbound","name":null,"source_node_id":"n","source_outbound_id":"o"}`, "INVALID_ARGUMENT"},
		{`{"type":"outbound","name":"n","source_node_id":"n","source_outbound_id":"o","payload":"secret"}`, "INVALID_ARGUMENT"},
		{`[]`, "API_BAD_JSON"}, {`1`, "API_BAD_JSON"}, {`{"type":3}`, "API_BAD_JSON"}, {`{`, "API_BAD_JSON"}, {`{} {}`, "API_BAD_JSON"},
	} {
		r := httptest.NewRequest("POST", "/", strings.NewReader(tc.body))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 400 || !strings.Contains(w.Body.String(), tc.code) {
			t.Fatalf("schema response %d %s", w.Code, w.Body)
		}
		if s.calls != 0 {
			t.Fatal("bad request reached service")
		}
	}
	for _, method := range []string{"GET", "DELETE"} {
		r := httptest.NewRequest(method, "/", nil)
		r.SetPathValue("id", "actual")
		r.Body = neverRead{}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatal(w.Code)
		}
	}
	r := httptest.NewRequest("GET", "/", nil)
	r.Body = neverRead{}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"data":[]`) {
		t.Fatal("bodyless empty list differs")
	}
}

type neverRead struct{}

func (neverRead) Read([]byte) (int, error) { panic("bodyless read") }
func (neverRead) Close() error             { return nil }

type brokenWriter struct{ cause error }

func (w brokenWriter) Header() http.Header       { return make(http.Header) }
func (w brokenWriter) WriteHeader(int)           {}
func (w brokenWriter) Write([]byte) (int, error) { return 0, w.cause }
func TestHandlerRetainsDomainAndWriterCauses(t *testing.T) {
	cause := errors.New("private SQL cause")
	writer := errors.New("writer cause")
	s := &stub{failure: cause}
	r := httptest.NewRequest("GET", "/", nil)
	err := NewHandler(s).Handle(brokenWriter{writer}, r)
	if !errors.Is(err, cause) || !errors.Is(err, writer) {
		t.Fatal("cause lost")
	}
}

func TestInboundAndLegacyStrictArms(t *testing.T) {
	create := `{"type":"inbound","name":"n","source_node_id":"node","source_inbound_id":"i"}`
	inst := `{"type":"inbound","target_node_id":"node","tag":"tag","port":1,"default_outbound_id":"","dialer_proxy_outbound_id":""}`
	for _, tc := range []struct {
		body, code string
		instance   bool
	}{
		{create, "", false}, {inst, "", true},
		{strings.Replace(create, `"source_inbound_id":"i"`, `"source_inbound_id":null`, 1), "INVALID_ARGUMENT", false},
		{strings.TrimSuffix(create, "}") + `,"source_outbound_id":3}`, "INVALID_ARGUMENT", false},
		{strings.Replace(create, `"name":"n"`, `"name":3`, 1), "API_BAD_JSON", false},
		{strings.TrimSuffix(inst, "}") + `,"dependency_outbound_id":3}`, "INVALID_ARGUMENT", true},
		{strings.Replace(inst, `"port":1`, `"port":null`, 1), "INVALID_ARGUMENT", true},
		{strings.Replace(inst, `"port":1`, `"port":"1"`, 1), "API_BAD_JSON", true},
		{strings.Replace(inst, `"port":1`, `"port":1.5`, 1), "API_BAD_JSON", true},
		{strings.Replace(inst, `"port":1`, `"port":9223372036854775808`, 1), "API_BAD_JSON", true},
		{strings.Replace(inst, `"default_outbound_id":""`, `"default_outbound_id":false`, 1), "API_BAD_JSON", true},
		{`{"target_node_id":"node","tag":"tag","dependency_outbound_id":"","dialer_proxy_outbound_id":"","type":3}`, "INVALID_ARGUMENT", true},
		{`{"target_node_id":"node","tag":"tag","dependency_outbound_id":"","dialer_proxy_outbound_id":"","port":"wrong"}`, "INVALID_ARGUMENT", true},
		{`{"type":"outbound","name":"n","source_node_id":"node","source_outbound_id":"o","source_inbound_id":3}`, "INVALID_ARGUMENT", false},
	} {
		t.Run(tc.body, func(t *testing.T) {
			s := &stub{}
			r := httptest.NewRequest("POST", "/", strings.NewReader(tc.body))
			if tc.instance {
				r.SetPathValue("id", "saved")
			}
			w := httptest.NewRecorder()
			NewHandler(s).ServeHTTP(w, r)
			if tc.code == "" {
				if w.Code != 200 || s.calls != 1 {
					t.Fatalf("valid arm: %d %s calls%d", w.Code, w.Body, s.calls)
				}
			} else if w.Code != 400 || !strings.Contains(w.Body.String(), tc.code) || s.calls != 0 {
				t.Fatalf("invalid arm: %d %s calls%d", w.Code, w.Body, s.calls)
			}
		})
	}
}

func TestOutboundDownloadOptionalWire(t *testing.T) {
	base := `{"target_node_id":" target ","tag":" tag ","dependency_outbound_id":"","dialer_proxy_outbound_id":""`
	for _, tc := range []struct{ suffix, code string }{{`}`, ""}, {`,"download_dialer_proxy_outbound_id":" download "}`, ""}, {`,"download_dialer_proxy_outbound_id":null}`, "INVALID_ARGUMENT"}, {`,"download_dialer_proxy_outbound_id":7}`, "API_BAD_JSON"}, {`,"unknown":null,"download_dialer_proxy_outbound_id":7}`, "INVALID_ARGUMENT"}} {
		s := &stub{}
		r := httptest.NewRequest("POST", "/", strings.NewReader(base+tc.suffix))
		r.SetPathValue("id", "template")
		w := httptest.NewRecorder()
		NewHandler(s).ServeHTTP(w, r)
		if tc.code == "" {
			if w.Code != 200 || s.calls != 1 || (strings.Contains(tc.suffix, "download ") && s.input.DownloadDialerProxyOutboundID != " download ") {
				t.Fatal("optional literal lost", w.Code)
			}
		} else if w.Code != 400 || s.calls != 0 || !strings.Contains(w.Body.String(), tc.code) {
			t.Fatal("bad optional reached service", w.Code, w.Body.String())
		}
	}
	for _, body := range []string{`{"type":"node","target_node_id":"n","api_address":"a","download_dialer_proxy_outbound_id":null}`, `{"type":"inbound","target_node_id":"n","tag":"t","port":1,"default_outbound_id":"","dialer_proxy_outbound_id":"","download_dialer_proxy_outbound_id":null}`} {
		var p instantiateRequest
		if err := json.Unmarshal([]byte(body), &p); err != nil || !p.Invalid {
			t.Fatal("download mixed into nonoutbound arm", err)
		}
	}
}
