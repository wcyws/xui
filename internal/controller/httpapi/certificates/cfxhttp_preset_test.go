package certificates_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/certificates"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/httpapi"
	storecert "github.com/wcyws/xui/internal/controller/store/certificates"
	storecf "github.com/wcyws/xui/internal/controller/store/cloudflare"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
)

func TestCFXHTTPPresetProductionRouteAndCommonErrors(t *testing.T) {
	ctx := context.Background()
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: filepath.Join(t.TempDir(), "controller.db"), DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	for _, sql := range []string{
		`INSERT INTO ssh_credentials VALUES('credential','test','password','test',x'02','2026-10-27T00:00:00Z','2026-10-27T00:00:00Z')`,
		`INSERT INTO nodes(id,alias,host,ssh_port,credential_id,created_at,updated_at) VALUES('node','test','ssh.test',22,'credential','2026-10-27T00:00:00Z','2026-10-27T00:00:00Z')`,
	} {
		if _, err = db.Exec(sql); err != nil {
			t.Fatal(err)
		}
	}
	tx := storecore.NewTransactor(db)
	service := certificates.NewService(storecf.NewRepository(db, tx), storecert.NewRepository(db, tx), storenodes.NewRepository(db, tx), credentials.NewSecretCodec(bytes.Repeat([]byte{1}, 32)).Value(), nil, nil, nil, nil)
	provider, err := service.CreateCloudflareProvider(ctx, certificates.CreateProviderInput{Name: "local", ZoneID: "local", Token: "local"})
	if err != nil {
		t.Fatal(err)
	}
	h, err := service.CreateHostname(ctx, certificates.CreateHostnameInput{NodeID: "node", ProviderID: provider.ID, FQDN: "proxy.test"})
	if err != nil {
		t.Fatal(err)
	}
	p, err := service.CreateCertificateProfile(ctx, certificates.CreateProfileInput{Name: "chosen", HostnameID: h.ID, CADirectory: "https://ca.test/directory", CertificatePath: "/node/cert.pem", PrivateKeyPath: "/node/key.pem"})
	if err != nil {
		t.Fatal(err)
	}
	spa, err := app.LoadEmbeddedSPA()
	if err != nil {
		t.Fatal(err)
	}
	router := httpapi.BuildRouter(httpapi.Services{Certificates: service, SPA: spa})
	in := certificates.CFXHTTPPresetInput{HostnameID: h.ID, ProfileID: p.ID, InboundID: "new", Tag: "new", Port: 443, Decryption: "enabled", Path: "/cf", Mode: "auto"}
	call := func(handler http.Handler, node string, body []byte, want int, code string) {
		t.Helper()
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "/api/v1/nodes/"+node+"/cfxhttp-preset", bytes.NewReader(body))
		handler.ServeHTTP(w, r)
		var out struct {
			OK        bool                       `json:"ok"`
			RequestID string                     `json:"request_id"`
			Data      certificates.CFXHTTPPreset `json:"data"`
			Error     struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		if w.Code != want || out.RequestID == "" || w.Header().Get("Cache-Control") != "no-store" || out.Error.Code != code {
			t.Fatalf("common result mismatch: status=%d code=%s", w.Code, out.Error.Code)
		}
		if want == 200 && (!out.OK || out.Data.ProfileID != p.ID || out.Data.Inbound.ID != in.InboundID || out.Data.FQDN != h.FQDN) {
			t.Fatal("typed success differs")
		}
	}
	body, _ := json.Marshal(in)
	call(router, "node", body, 200, "")
	call(router, "missing", body, 404, "NOT_FOUND")
	call(router, "node", []byte(`{"port":"443"}`), 400, "API_BAD_JSON")
	in.Decryption = "none"
	body, _ = json.Marshal(in)
	call(router, "node", body, 400, "INVALID_ARGUMENT")
	missing := httpapi.BuildRouter(httpapi.Services{SPA: spa})
	call(missing, "node", body, 503, "UNAVAILABLE")
}
