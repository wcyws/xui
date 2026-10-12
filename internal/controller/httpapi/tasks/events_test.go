package tasks_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/httpapi"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	domaintasks "github.com/wcyws/xui/internal/controller/tasks"
)

func TestTaskEventsSQLitePageReplayAndReadFailure(t *testing.T) {
	ctx := context.Background()
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: t.TempDir() + "/controller.db", DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	repo := storetasks.NewRepository(db, storecore.NewTransactor(db))
	for _, id := range []string{"A", "B"} {
		if _, err := repo.Create(ctx, contracttask.Task{ID: id, Kind: "read-probe", Payload: []byte(`{"opaque":"safe"}`), Status: contracttask.StatusQueued}); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 1030; i++ {
		if _, err := repo.AppendLog(ctx, contracttask.TaskLog{TaskID: "A", Stream: contracttask.StreamSystem, Source: contracttask.SourceRunner, Message: "record\n真实"}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := repo.UpdateStatus(ctx, "A", contracttask.StatusSuccess, "completed", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.UpdateStatus(ctx, "B", contracttask.StatusFailed, "unknown", 0); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(httpapi.BuildRouter(httpapi.Services{TaskReader: domaintasks.NewTaskReader(repo), TaskLogReader: repo, SPA: http.NotFoundHandler()}))
	defer server.Close()
	get := func(path, cursor string) (int, string) {
		t.Helper()
		req, _ := http.NewRequest(http.MethodGet, server.URL+path, nil)
		if cursor != "" {
			req.Header.Set("Last-Event-ID", cursor)
		}
		response, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		if err != nil {
			t.Fatal(err)
		}
		return response.StatusCode, string(body)
	}
	code, first := get("/api/v1/tasks/A/events", "")
	if code != 200 || strings.Count(first, "event: log\n") != 1024 || !strings.Contains(first, "event: page\n") || strings.Contains(first, "event: end\n") || !strings.Contains(first, `"status":"succeeded"`) || !strings.Contains(first, `record\n真实`) {
		t.Fatalf("page framing/code/count %d/%d", code, strings.Count(first, "event: log\n"))
	}
	code, suffix := get("/api/v1/tasks/A/events?after=0", "1024")
	if code != 200 || strings.Count(suffix, "event: log\n") != 6 || !strings.Contains(suffix, "id: 1025\n") || !strings.Contains(suffix, "event: end\n") {
		t.Fatal("Last-Event-ID replay did not read exact suffix")
	}
	_, querySuffix := get("/api/v1/tasks/A/events?after=1024", "")
	if suffix != querySuffix {
		t.Fatal("after and Last-Event-ID differ")
	}
	_, empty := get("/api/v1/tasks/B/events", "")
	if strings.Contains(empty, "event: log") || !strings.Contains(empty, "event: end") {
		t.Fatal("empty Task logs manufactured")
	}
	for _, query := range []string{"after=", "after=-1", "after=+1", "after=1&after=2", "after=9223372036854775808", "after=1.2"} {
		if code, _ := get("/api/v1/tasks/A/events?"+query, ""); code != 400 {
			t.Fatalf("cursor accepted %s", query)
		}
	}
	if code, _ := get("/api/v1/tasks/missing/events", ""); code != 404 {
		t.Fatal("missing Task status")
	}
	if _, err := db.Exec(`ALTER TABLE task_logs RENAME TO preserved_task_logs`); err != nil {
		t.Fatal(err)
	}
	code, body := get("/api/v1/tasks/A/events", "")
	if code != 500 || strings.Contains(body, "event:") || !json.Valid([]byte(body)) {
		t.Fatal("initial SQLite failure hidden by SSE 200")
	}
}
