package systemops

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/controller/tasks"
)

func TestCustomCommandOutputPreservesReceivedTextAndChunks(t *testing.T) {
	store := &defaultTaskStore{tasks: map[string]contracttask.Task{}}
	feedback := tasks.NewFeedback(store)
	o := newCustomCommandOutput(func(stream contracttask.LogStream, message string) error {
		_, err := feedback.AppendLog(t.Context(), "output", stream, contracttask.SourceCustomCommand, message)
		return err
	})
	input := " \nhttps://literal:ordinary@host/path\n" + strings.Repeat("界", 23000) + " tail"
	for _, chunk := range [][]byte{[]byte(input[:2]), []byte(input[2:41]), []byte(input[41:])} {
		if err := o.Write(sshtransport.StreamStdout, chunk); err != nil {
			t.Fatal(err)
		}
	}
	if len(store.logs) == 0 {
		t.Fatal("waited for end of line")
	}
	if err := o.Write(sshtransport.StreamStderr, []byte("stderr without LF")); err != nil {
		t.Fatal(err)
	}
	if err := o.Finish(); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr strings.Builder
	for _, log := range store.logs {
		if len(log.Message) > contracttask.MaxLogMessageBytes || !utf8.ValidString(log.Message) {
			t.Fatal("invalid persisted chunk")
		}
		if log.Stream == contracttask.StreamStdout {
			stdout.WriteString(log.Message)
		}
		if log.Stream == contracttask.StreamStderr {
			stderr.WriteString(log.Message)
		}
	}
	if stdout.String() != input || stderr.String() != "stderr without LF" {
		t.Fatal("changed text or duplicated aggregate")
	}
}

func TestCustomCommandOutputSplitUTF8InvalidBytesAndFeedbackPrefix(t *testing.T) {
	var text strings.Builder
	var system string
	o := newCustomCommandOutput(func(stream contracttask.LogStream, message string) error {
		if stream == contracttask.StreamSystem {
			system += message
		} else {
			text.WriteString(message)
		}
		return nil
	})
	for _, chunk := range [][]byte{{0xe7}, {0x95}, {0x8c, 0xff, ' ', 0xe2}, {0x82}} {
		if err := o.Write(sshtransport.StreamStdout, chunk); err != nil {
			t.Fatal(err)
		}
		if len(o.tails[sshtransport.StreamStdout]) >= utf8.UTFMax {
			t.Fatal("unbounded retained tail")
		}
	}
	if err := o.Finish(); err != nil {
		t.Fatal(err)
	}
	if text.String() != `界\xff \xe2\x82` || !strings.Contains(system, `\xNN`) {
		t.Fatal(text.String(), system)
	}
	failure := errors.New("disk feedback failed")
	calls := 0
	o = newCustomCommandOutput(func(_ contracttask.LogStream, message string) error {
		calls++
		if calls == 2 {
			return failure
		}
		return nil
	})
	if err := o.Write(sshtransport.StreamStdout, []byte(strings.Repeat("a", 70000))); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	if err := o.Write(sshtransport.StreamStderr, []byte("later")); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	if err := o.Finish(); !errors.Is(err, failure) || calls != 2 {
		t.Fatal("retried lost output", calls, err)
	}
}
