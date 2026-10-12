package tasks_test

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/app"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
)

func TestTaskLogsConcurrentOrderReplayAndRollback(t *testing.T) {
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: t.TempDir() + "/controller.db", DatabaseBusyTimeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := app.RunControllerMigrations(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	repo := storetasks.NewRepository(db, storecore.NewTransactor(db))
	ctx := context.Background()
	for _, id := range []string{" exact A ", "B"} {
		if _, err := repo.Create(ctx, contracttask.Task{ID: id, Kind: "log-probe", Payload: []byte(`{}`), Status: contracttask.StatusQueued}); err != nil {
			t.Fatal(err)
		}
	}
	const count = 270
	var wg sync.WaitGroup
	failures := make(chan error, count)
	writers := make(chan struct{}, 8)
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			writers <- struct{}{}
			defer func() { <-writers }()
			_, err := repo.AppendLog(ctx, contracttask.TaskLog{TaskID: " exact A ", Stream: contracttask.StreamSystem, Source: contracttask.SourceRunner, Message: "真实\n<text>"})
			if err != nil {
				failures <- err
			}
		}()
	}
	wg.Wait()
	close(failures)
	for err := range failures {
		t.Fatal(err)
	}
	logs, err := repo.ListLogs(ctx, " exact A ", 0)
	if err != nil || len(logs) != 256 {
		t.Fatalf("batch length %d: %v", len(logs), err)
	}
	for i, log := range logs {
		if log.Sequence != int64(i+1) || log.Message != "真实\n<text>" || log.CreatedAt.IsZero() || log.CreatedAt.Location().String() != "UTC" {
			t.Fatalf("unexpected record %#v", log)
		}
	}
	suffix, err := repo.ListLogs(ctx, " exact A ", 256)
	if err != nil || len(suffix) != count-256 || suffix[len(suffix)-1].Sequence != count {
		t.Fatalf("suffix %#v %v", suffix, err)
	}
	b, err := repo.ListLogs(ctx, "B", 0)
	if err != nil || len(b) != 0 {
		t.Fatalf("task B changed: %#v %v", b, err)
	}
	if _, err := db.Exec(`CREATE TRIGGER fail_log AFTER INSERT ON task_logs BEGIN SELECT RAISE(ABORT, 'actual append abort'); END`); err != nil {
		t.Fatal(err)
	}
	sequence, err := repo.AppendLog(ctx, contracttask.TaskLog{TaskID: " exact A ", Stream: contracttask.StreamSystem, Source: contracttask.SourceRunner, Message: "must roll back"})
	if sequence != 0 || err == nil || !strings.Contains(err.Error(), "actual append abort") {
		t.Fatalf("failure sequence/cause %d %v", sequence, err)
	}
	if _, err := db.Exec(`DROP TRIGGER fail_log`); err != nil {
		t.Fatal(err)
	}
	sequence, err = repo.AppendLog(ctx, contracttask.TaskLog{TaskID: " exact A ", Stream: contracttask.StreamSystem, Source: contracttask.SourceRunner, Message: "after abort"})
	if err != nil || sequence != count+1 {
		t.Fatalf("rollback did not preserve next sequence: %d %v", sequence, err)
	}
	if _, err := repo.ListLogs(ctx, "exact A", 0); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("opaque ID was normalized: %v", err)
	}
	before, _ := repo.Get(ctx, " exact A ")
	if _, err := db.Exec(`ALTER TABLE task_logs RENAME TO preserved_task_logs`); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.ListLogs(ctx, " exact A ", 0); err == nil {
		t.Fatal("real DB read failure hidden")
	}
	after, _ := repo.Get(ctx, " exact A ")
	if !reflect.DeepEqual(before, after) {
		t.Fatal("logs changed public Task")
	}
}

func TestTaskLogValidationBeforeWrite(t *testing.T) {
	db, _ := openTaskDB(t)
	defer db.Close()
	repo := storetasks.NewRepository(db, storecore.NewTransactor(db))
	for _, log := range []contracttask.TaskLog{
		{TaskID: "", Stream: contracttask.StreamSystem, Source: contracttask.SourceRunner},
		{TaskID: "x", Stream: "terminal", Source: contracttask.SourceRunner},
		{TaskID: "x", Stream: contracttask.StreamSystem, Source: ""},
		{TaskID: "x", Stream: contracttask.StreamSystem, Source: contracttask.SourceRunner, Message: string([]byte{0xff})},
		{TaskID: "x", Stream: contracttask.StreamSystem, Source: contracttask.SourceRunner, Message: strings.Repeat("x", 4097)},
	} {
		sequence, err := repo.AppendLog(context.Background(), log)
		code, _ := derrors.CodeOf(err)
		if sequence != 0 || code != derrors.CodeInvalid {
			t.Fatalf("invalid input %#v: %d %v", log, sequence, err)
		}
	}
}
