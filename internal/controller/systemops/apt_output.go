package systemops

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"unicode/utf8"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/sshtransport"
)

// apt's standard Get/Hit/Err descriptions omit URI authentication, but error
// text supplied by an acquire method can contain a complete URI. Keep only
// the unfinished line so userinfo split between SSH Writes cannot escape.
var aptURIUserinfo = regexp.MustCompile(`([A-Za-z][A-Za-z0-9+.-]*://)[^\s/?#]*@`)

type aptOutput struct {
	mu      sync.Mutex
	lines   map[sshtransport.Stream][]byte
	emit    func(contracttask.LogStream, string) error
	failed  error
	invalid bool
}

func newAptOutput(emit func(contracttask.LogStream, string) error) *aptOutput {
	return &aptOutput{lines: make(map[sshtransport.Stream][]byte), emit: emit}
}

func (o *aptOutput) Write(stream sshtransport.Stream, data []byte) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.failed != nil {
		return o.failed
	}
	o.lines[stream] = append(o.lines[stream], data...)
	for {
		end := bytes.IndexByte(o.lines[stream], '\n')
		if end < 0 {
			return nil
		}
		line := o.lines[stream][:end+1]
		o.lines[stream] = o.lines[stream][end+1:]
		if err := o.append(stream, line); err != nil {
			o.failed = err
			return err
		}
	}
}

func (o *aptOutput) append(stream sshtransport.Stream, raw []byte) error {
	var text strings.Builder
	for len(raw) > 0 {
		r, size := utf8.DecodeRune(raw)
		if r == utf8.RuneError && size == 1 {
			// Preserve an illegal byte visibly instead of silently replacing or
			// discarding it. A system record explains the representation.
			fmt.Fprintf(&text, `\x%02x`, raw[0])
			o.invalid = true
		} else {
			text.Write(raw[:size])
		}
		raw = raw[size:]
	}
	message := aptURIUserinfo.ReplaceAllString(text.String(), "${1}[userinfo removed]@")
	for len(message) > 0 {
		end := min(len(message), contracttask.MaxLogInputBytes)
		for end < len(message) && !utf8.RuneStart(message[end]) {
			end--
		}
		if err := o.emit(contracttask.LogStream(stream), message[:end]); err != nil {
			return err
		}
		message = message[end:]
	}
	return nil
}

func (o *aptOutput) Finish() error {
	if o.failed != nil {
		return o.failed
	}
	for _, stream := range []sshtransport.Stream{sshtransport.StreamStdout, sshtransport.StreamStderr} {
		raw := o.lines[stream]
		delete(o.lines, stream)
		if err := o.append(stream, raw); err != nil {
			return err
		}
	}
	if o.invalid {
		return o.emit(contracttask.StreamSystem, `Apt output contained invalid UTF-8 bytes; each is shown as \xNN.`)
	}
	return nil
}
