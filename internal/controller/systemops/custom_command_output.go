package systemops

import (
	"fmt"
	"strings"
	"sync"
	"unicode/utf8"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/sshtransport"
)

// customCommandOutput persists received text immediately. Only a possible
// split UTF-8 rune is retained between Writes; lines and URIs are unchanged.
type customCommandOutput struct {
	mu      sync.Mutex
	tails   map[sshtransport.Stream][]byte
	emit    func(contracttask.LogStream, string) error
	failed  error
	invalid bool
}

func newCustomCommandOutput(emit func(contracttask.LogStream, string) error) *customCommandOutput {
	return &customCommandOutput{tails: make(map[sshtransport.Stream][]byte), emit: emit}
}

func (o *customCommandOutput) Write(stream sshtransport.Stream, data []byte) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.failed != nil {
		return o.failed
	}
	raw := append(o.tails[stream], data...)
	delete(o.tails, stream)
	var text strings.Builder
	for len(raw) > 0 {
		if !utf8.FullRune(raw) {
			o.tails[stream] = append([]byte(nil), raw...)
			break
		}
		r, size := utf8.DecodeRune(raw)
		if r == utf8.RuneError && size == 1 {
			fmt.Fprintf(&text, `\x%02x`, raw[0])
			o.invalid = true
		} else {
			text.Write(raw[:size])
		}
		raw = raw[size:]
	}
	o.failed = o.append(contracttask.LogStream(stream), text.String())
	return o.failed
}

func (o *customCommandOutput) append(stream contracttask.LogStream, message string) error {
	for len(message) > 0 {
		end := min(len(message), contracttask.MaxLogInputBytes)
		for end < len(message) && !utf8.RuneStart(message[end]) {
			end--
		}
		if err := o.emit(stream, message[:end]); err != nil {
			return err
		}
		message = message[end:]
	}
	return nil
}

// Finish is called after RunStream has stopped delivering either stream.
func (o *customCommandOutput) Finish() error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.failed != nil {
		return o.failed
	}
	for _, stream := range []sshtransport.Stream{sshtransport.StreamStdout, sshtransport.StreamStderr} {
		var text strings.Builder
		for _, b := range o.tails[stream] {
			fmt.Fprintf(&text, `\x%02x`, b)
			o.invalid = true
		}
		delete(o.tails, stream)
		if err := o.append(contracttask.LogStream(stream), text.String()); err != nil {
			o.failed = err
			return err
		}
	}
	if o.invalid {
		o.failed = o.emit(contracttask.StreamSystem, `Command output contained invalid or incomplete UTF-8 bytes; each is shown as \xNN. This is a text representation.`)
	}
	return o.failed
}
