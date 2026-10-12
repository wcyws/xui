package tasks_test

import (
	"context"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/app"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	tasks "github.com/wcyws/xui/internal/controller/tasks"
)

func TestFeedbackUTF8ChunksPreserveCommittedPrefix(t *testing.T) {
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: t.TempDir() + "/db", DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := app.RunControllerMigrations(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	repo := storetasks.NewRepository(db, storecore.NewTransactor(db))
	if _, err := repo.Create(context.Background(), contracttask.Task{ID: "chunks", Kind: "probe", Payload: []byte(`{}`), Status: contracttask.StatusQueued}); err != nil {
		t.Fatal(err)
	}
	feedback := tasks.NewFeedback(repo)
	message := strings.Repeat("中", 2700)
	if _, err := feedback.AppendLog(context.Background(), "chunks", contracttask.StreamSystem, contracttask.SourceRunner, message); err != nil {
		t.Fatal(err)
	}
	logs, err := repo.ListLogs(context.Background(), "chunks", 0)
	if err != nil || len(logs) != 2 {
		t.Fatalf("chunks %d %v", len(logs), err)
	}
	var combined string
	for _, log := range logs {
		if len(log.Message) > 4096 || !utf8.ValidString(log.Message) {
			t.Fatal("split UTF-8")
		}
		combined += log.Message
	}
	if combined != message {
		t.Fatal("chunk content changed")
	}
	if _, err := db.Exec(`CREATE TRIGGER fail_second_chunk AFTER INSERT ON task_logs WHEN NEW.sequence=4 BEGIN SELECT RAISE(ABORT,'chunk abort'); END`); err != nil {
		t.Fatal(err)
	}
	last, err := feedback.AppendLog(context.Background(), "chunks", contracttask.StreamSystem, contracttask.SourceRunner, message)
	if err == nil || last != 3 {
		t.Fatalf("committed prefix %d %v", last, err)
	}
	logs, err = repo.ListLogs(context.Background(), "chunks", 2)
	if err != nil || len(logs) != 1 || logs[0].Sequence != 3 {
		t.Fatal("partial write misrepresented")
	}
	last, err = feedback.AppendLog(context.Background(), "chunks", contracttask.StreamSystem, contracttask.SourceRunner, strings.Repeat("a", 65537))
	if err == nil || last != 0 {
		t.Fatal("oversized input was written")
	}
}
