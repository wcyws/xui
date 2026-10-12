package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/app"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
)

// The normal command owns embedded SPA, default polling, the shared DB and SSE
// cancellation. The already-running reader fixture is never dispatched.
func TestRunControllerTaskFeedbackOpenSSEShutdown(t *testing.T) {
	if _, err := app.LoadEmbeddedSPA(); err != nil {
		t.Fatal("build normal production SPA first", err)
	}
	dbPath := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: dbPath, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.RunControllerMigrations(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	repo := storetasks.NewRepository(db, storecore.NewTransactor(db))
	if _, err := repo.Create(context.Background(), contracttask.Task{ID: "live-reader", Kind: "feedback.reader.fixture", Payload: json.RawMessage(`{}`), Status: contracttask.StatusQueued}); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.UpdateStatus(context.Background(), "live-reader", contracttask.StatusRunning, "actual-reader", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.AppendLog(context.Background(), contracttask.TaskLog{TaskID: "live-reader", Stream: contracttask.StreamSystem, Source: contracttask.SourceRunner, Message: "recorded reader fixture"}); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	_, port, _ := net.SplitHostPort(address)
	_ = listener.Close()
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	done := make(chan error, 1)
	env := []string{"XUI_CONTROLLER_DB_PATH=" + dbPath, "XUI_CONTROLLER_HTTP_BIND_ADDRESS=127.0.0.1", "XUI_CONTROLLER_HTTP_PORT=" + port, "XUI_CONTROLLER_HTTPS_ENABLED=false", "XUI_CONTROLLER_SECRET_KEY=" + base64.StdEncoding.EncodeToString(make([]byte, 32))}
	go func() { done <- runController(ctx, nil, env) }()
	client := &http.Client{Timeout: 4 * time.Second}
	var response *http.Response
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		response, err = client.Get("http://" + address + "/api/v1/tasks/live-reader/events")
		if err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err != nil || response == nil {
		t.Fatal("normal events route not ready", err)
	}
	defer response.Body.Close()
	if response.StatusCode != 200 || !strings.HasPrefix(response.Header.Get("Content-Type"), "text/event-stream") {
		t.Fatal("normal events route missing")
	}
	first := make([]byte, 512)
	n, err := response.Body.Read(first)
	if err != nil || !strings.Contains(string(first[:n]), "event: task") {
		t.Fatal("normal stream not opened", err)
	}
	started := time.Now()
	stop()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal("normal shutdown cause", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("active SSE was not collected with process context")
	}
	if _, err := io.ReadAll(response.Body); err != nil {
		t.Fatal("stream did not end normally", err)
	}
	if time.Since(started) >= 3*time.Second {
		t.Fatal("SSE waited for HTTP shutdown timeout")
	}
}
