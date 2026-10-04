package drafts_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/drafts"
	httpdrafts "github.com/wcyws/xui/internal/controller/httpapi/drafts"
)

type failingDiffer struct{ err error }

func (d failingDiffer) DiffAgainstApplied(context.Context, string) (drafts.DraftDiff, error) {
	return drafts.DraftDiff{}, d.err
}

type diffBrokenWriter struct {
	header http.Header
	err    error
}

func (w *diffBrokenWriter) Header() http.Header       { return w.header }
func (w *diffBrokenWriter) WriteHeader(int)           {}
func (w *diffBrokenWriter) Write([]byte) (int, error) { return 0, w.err }

func TestDiffHandlerErrorMappingAndObservableCauses(t *testing.T) {
	for _, tc := range []struct {
		code   derrors.Code
		status int
		wire   string
	}{
		{derrors.CodeInvalid, 400, "INVALID_ARGUMENT"},
		{derrors.CodeUnavailable, 503, "UNAVAILABLE"},
	} {
		cause := errors.New("original-provider-cause")
		providerErr := derrors.New(tc.code, "safe message").WithWrap(cause)
		handler := httpdrafts.NewDiffHandler(failingDiffer{providerErr})
		r := httptest.NewRequest(http.MethodGet, "/", strings.NewReader("ignored body"))
		r.SetPathValue("id", "diff-node")
		w := httptest.NewRecorder()
		err := handler.HandleDiffDraft(w, r)
		if !errors.Is(err, cause) || w.Code != tc.status {
			t.Fatal("provider cause or HTTP status lost")
		}
		var envelope struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &envelope); err != nil {
			t.Fatal(err)
		}
		if envelope.Error.Code != tc.wire {
			t.Fatal("wrong common mapping")
		}
		writer := &diffBrokenWriter{header: http.Header{}, err: io.ErrClosedPipe}
		err = handler.HandleDiffDraft(writer, r)
		if !errors.Is(err, cause) || !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal("combined writer/provider failure lost cause")
		}
	}
}
