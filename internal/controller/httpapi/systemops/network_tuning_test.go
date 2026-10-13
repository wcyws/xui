package systemops

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

type tuningHTTPService struct {
	calls        int
	node, preset string
	err          error
}

func (s *tuningHTTPService) ApplyNetworkTuning(_ context.Context, node, preset string) (contracttask.Task, error) {
	s.calls++
	s.node, s.preset = node, preset
	return contracttask.Task{ID: "accepted-tuning", NodeID: &node, Kind: "node.network.tuning", Status: contracttask.StatusQueued, Payload: json.RawMessage(`{"outcome":"queued"}`)}, s.err
}

func TestNetworkTuningStrictRequestAndOriginalEnvelope(t *testing.T) {
	for _, body := range []string{`{"preset":"bbr-fq-tfo"}`, `{}`, `null`, `[]`, `{"preset":null}`, `{"preset":3}`, `{"preset":""}`, `{"preset":"BBR"}`, `{"preset":"bbr-fq-tfo","preset":"bbr-fq-tfo"}`, `{"preset":"bbr-fq-tfo","extra":1}`, `{"extra":1,"preset":"bbr-fq-tfo"}`, `{"preset":"bbr-fq-tfo"}{}`, `{"preset":`, ""} {
		s := &tuningHTTPService{}
		r := httptest.NewRequest("POST", "/", strings.NewReader(body))
		r.SetPathValue("id", "exact / %2F node")
		r = r.WithContext(common.WithRequestID(r.Context(), "tuning-request"))
		w := httptest.NewRecorder()
		err := NewNetworkTuningHandler(s).HandleApplyNetworkTuning(w, r)
		if body != `{"preset":"bbr-fq-tfo"}` {
			if err == nil || w.Code != 400 || s.calls != 0 {
				t.Fatal(body, w.Code, err, s)
			}
			continue
		}
		if err != nil || w.Code != 202 || s.calls != 1 || s.node != "exact / %2F node" || s.preset != "bbr-fq-tfo" || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(w.Code, err, s)
		}
		var envelope struct {
			OK        bool           `json:"ok"`
			RequestID string         `json:"request_id"`
			Data      map[string]any `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &envelope); err != nil || !envelope.OK || envelope.RequestID != "tuning-request" || len(envelope.Data) != 9 || envelope.Data["status"] != "queued" {
			t.Fatal(w.Body.String(), err)
		}
	}
}

func TestNetworkTuningOriginalErrorsAndUnavailable(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
	}{{derrors.New(derrors.CodeNotFound, "missing"), 404}, {derrors.New(derrors.CodeUnavailable, "unavailable"), 503}, {errors.New("private cause"), 500}} {
		s := &tuningHTTPService{err: tc.err}
		w := httptest.NewRecorder()
		err := NewNetworkTuningHandler(s).HandleApplyNetworkTuning(w, httptest.NewRequest("POST", "/", strings.NewReader(`{"preset":"bbr-fq-tfo"}`)))
		if !errors.Is(err, tc.err) || w.Code != tc.status || strings.Contains(w.Body.String(), "private cause") {
			t.Fatal(w.Code, err)
		}
	}
	for _, provider := range []NetworkTuner{nil, (*tuningHTTPService)(nil)} {
		w := httptest.NewRecorder()
		NewNetworkTuningHandler(provider).ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"preset":"bbr-fq-tfo"}`)))
		if w.Code != 503 {
			t.Fatal(w.Code)
		}
	}
}
