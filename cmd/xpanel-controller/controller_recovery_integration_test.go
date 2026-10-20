package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

// This exercises the real process entry, listeners/router and caller-owned
// DB. The separately shipped proof also runs the normal executable/SPA with
// actual SSH/Agent/Core, active holders and independent external inputs.
func TestControllerRecoveryRootRetainsTaskAndRestoresState(t *testing.T) {
	root := t.TempDir()
	key := filepath.Join(root, "key.b64")
	if err := os.WriteFile(key, []byte(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{47}, 32))), 0600); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()
	base := "http://127.0.0.1:" + strconv.Itoa(port)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- runController(ctx, nil, []string{"XUI_CONTROLLER_DB_PATH=" + filepath.Join(root, "controller.db"), "XUI_CONTROLLER_SECRET_KEY_FILE=" + key, "XUI_CONTROLLER_HTTP_BIND_ADDRESS=127.0.0.1", "XUI_CONTROLLER_HTTP_PORT=" + strconv.Itoa(port)})
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(10 * time.Second):
			t.Error("real Controller did not drain")
		}
	})
	client := &http.Client{Timeout: 5 * time.Second}
	deadline := time.Now().Add(10 * time.Second)
	for {
		response, err := client.Get(base + "/system")
		if err == nil {
			response.Body.Close()
			if response.StatusCode == 200 {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("normal embedded Controller did not start")
		}
		time.Sleep(10 * time.Millisecond)
	}
	call := func(method, path string, body []byte, contentType string, status int) json.RawMessage {
		t.Helper()
		req, err := http.NewRequest(method, base+path, bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		response, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		raw, err := io.ReadAll(response.Body)
		if err != nil {
			t.Fatal(err)
		}
		if response.StatusCode != status {
			t.Fatalf("%s %s: %d %s", method, path, response.StatusCode, raw)
		}
		if contentType == "attachment" || path == "/api/v1/backup/controller" {
			return raw
		}
		var envelope struct {
			OK   bool            `json:"ok"`
			Data json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(raw, &envelope); err != nil || !envelope.OK {
			t.Fatalf("envelope: %s, %v", raw, err)
		}
		return envelope.Data
	}
	call("POST", "/api/v1/clients", []byte(`{"id":"recovery-raven","name":"original Raven","email":"raven@example.test","vless_uuid":"1c2aa403-56ec-481a-975f-a4d9ab86f277","hy2_auth":"own-fixture-auth","xray_user_stat_identity":"raven-stat"}`), "application/json", 200)
	call("PATCH", "/api/v1/clients/recovery-raven/traffic-policy", []byte(`{"quota_bytes":7654321,"enabled":true}`), "application/json", 200)
	archive := call("POST", "/api/v1/backup/controller", nil, "", 200)
	call("PATCH", "/api/v1/clients/recovery-raven", []byte(`{"name":"post-backup edit"}`), "application/json", 200)
	var upload bytes.Buffer
	mw := multipart.NewWriter(&upload)
	file, err := mw.CreateFormFile("file", "original.tar.gz")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = file.Write(archive); err != nil {
		t.Fatal(err)
	}
	if err = mw.Close(); err != nil {
		t.Fatal(err)
	}
	call("POST", "/api/v1/restore/controller/preview", upload.Bytes(), mw.FormDataContentType(), 200)
	var accepted map[string]json.RawMessage
	if err := json.Unmarshal(call("POST", "/api/v1/restore/controller", upload.Bytes(), mw.FormDataContentType(), 202), &accepted); err != nil {
		t.Fatal(err)
	}
	var id string
	if err := json.Unmarshal(accepted["id"], &id); err != nil {
		t.Fatal(err)
	}
	var current map[string]json.RawMessage
	deadline = time.Now().Add(10 * time.Second)
	for {
		response, err := client.Get(base + "/api/v1/tasks/" + id)
		if err == nil {
			var envelope struct {
				Data map[string]json.RawMessage `json:"data"`
			}
			decodeErr := json.NewDecoder(response.Body).Decode(&envelope)
			response.Body.Close()
			if decodeErr == nil && string(envelope.Data["status"]) == `"succeeded"` {
				current = envelope.Data
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("original restore Task did not become available and succeeded")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if len(current) != 9 || !bytes.Equal(current["id"], accepted["id"]) || !bytes.Equal(current["created_at"], accepted["created_at"]) {
		t.Fatalf("Task receipt changed: %s", current)
	}
	var payload struct {
		Outcome   string `json:"outcome"`
		Installed bool   `json:"database_installed"`
	}
	if err := json.Unmarshal(current["payload"], &payload); err != nil || payload.Outcome != "complete" || !payload.Installed {
		t.Fatalf("restore result: %s %v", current["payload"], err)
	}
	var restored struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(call("GET", "/api/v1/clients/recovery-raven", nil, "", 200), &restored); err != nil || restored.Name != "original Raven" {
		t.Fatalf("restored center: %+v %v", restored, err)
	}
}
