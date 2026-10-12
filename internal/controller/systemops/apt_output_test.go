package systemops

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/sshtransport"
)

func TestAptOutputStreamsUTF8AndUserinfo(t *testing.T) {
	type record struct {
		stream contracttask.LogStream
		text   string
	}
	var records []record
	o := newAptOutput(func(s contracttask.LogStream, m string) error { records = append(records, record{s, m}); return nil })
	raw := []byte("Get:1 https://login:private@repo.example/ 索引\n")
	for _, b := range raw {
		if err := o.Write(sshtransport.StreamStdout, []byte{b}); err != nil {
			t.Fatal(err)
		}
	}
	if err := o.Write(sshtransport.StreamStderr, []byte("warning: "+strings.Repeat("界", 25000)+"\n")); err != nil {
		t.Fatal(err)
	}
	if err := o.Write(sshtransport.StreamStdout, []byte{'x', 0xff}); err != nil {
		t.Fatal(err)
	}
	if err := o.Finish(); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr string
	for _, r := range records {
		if !utf8.ValidString(r.text) || len(r.text) > contracttask.MaxLogInputBytes {
			t.Fatal("invalid log chunk")
		}
		switch r.stream {
		case contracttask.StreamStdout:
			stdout += r.text
		case contracttask.StreamStderr:
			stderr += r.text
		}
	}
	if stdout != "Get:1 https://[userinfo removed]@repo.example/ 索引\nx\\xff" {
		t.Fatal(stdout)
	}
	if stderr != "warning: "+strings.Repeat("界", 25000)+"\n" {
		t.Fatal("lost stderr")
	}
	if records[len(records)-1].stream != contracttask.StreamSystem {
		t.Fatal("missing invalid-byte explanation")
	}
}
func TestAptOutputFailureKeepsCommittedPrefix(t *testing.T) {
	cause := errors.New("sqlite append failed")
	calls := 0
	o := newAptOutput(func(contracttask.LogStream, string) error {
		calls++
		if calls == 2 {
			return cause
		}
		return nil
	})
	if err := o.Write(sshtransport.StreamStdout, []byte("first\nsecond\nthird\n")); !errors.Is(err, cause) {
		t.Fatal(err)
	}
	if err := o.Finish(); !errors.Is(err, cause) {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatal("unexpected replay")
	}
}
