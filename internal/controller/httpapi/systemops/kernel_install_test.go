package systemops

import (
	"context"
	"encoding/json"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	domain "github.com/wcyws/xui/internal/controller/systemops"
	"net/http/httptest"
	"strings"
	"testing"
)

type kernelHTTPService func(context.Context, string, domain.KernelSelection) (contracttask.Task, error)

func (f kernelHTTPService) InstallKernel(c context.Context, id string, p domain.KernelSelection) (contracttask.Task, error) {
	return f(c, id, p)
}
func TestKernelInstallStrictBodyAndExactTarget(t *testing.T) {
	calls := 0
	p := domain.KernelSelection{Name: "linux-image-6.12.107+deb13-cloud-amd64", Version: "6.12.107-1", Architecture: "amd64"}
	h := NewKernelInstallHandler(kernelHTTPService(func(ctx context.Context, id string, selection domain.KernelSelection) (contracttask.Task, error) {
		calls++
		if id != "node / exact" || selection != p {
			t.Fatal(id, selection)
		}
		return contracttask.Task{ID: "opaque", Kind: domain.KernelInstallTaskKind, NodeID: &id, Status: contracttask.StatusQueued, Payload: json.RawMessage(`{}`)}, nil
	}))
	raw, _ := json.Marshal(p)
	req := httptest.NewRequest("POST", "/", strings.NewReader(string(raw)))
	req.SetPathValue("id", "node / exact")
	w := httptest.NewRecorder()
	if err := h.HandleKernelInstall(w, req); err != nil || w.Code != 202 || calls != 1 {
		t.Fatal(err, w.Code, calls)
	}
	for _, body := range []string{`null`, `{}`, `{"name":null,"version":"1","architecture":"amd64"}`, `{"name":1,"version":"1","architecture":"amd64"}`, `{"name":"x","version":"1","extra":"x"}`, string(raw) + `{}`, string(raw[:len(raw)-1]) + `,"command":"evil"}`} {
		req = httptest.NewRequest("POST", "/", strings.NewReader(body))
		w = httptest.NewRecorder()
		err := h.HandleKernelInstall(w, req)
		if err == nil || w.Code != 400 || calls != 1 {
			t.Fatal(body, err, w.Code, calls)
		}
	}
}
