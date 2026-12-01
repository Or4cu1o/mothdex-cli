package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf16"
)

// eventStream owns framing and serialization. The production writer is os.Stdout (unbuffered);
// injected buffered writers are flushed before the next line can be written.
type eventStream struct {
	mu       sync.Mutex
	out      io.Writer
	command  string
	now      func() time.Time
	cancel   context.CancelFunc
	seq      int
	terminal bool
	begun    bool
	err      error
}

func newEventStream(out io.Writer, command string, now func() time.Time, cancel context.CancelFunc) *eventStream {
	if now == nil {
		now = time.Now
	}
	return &eventStream{out: out, command: command, now: now, cancel: cancel}
}

func (s *eventStream) write(kind string, fields map[string]any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil || s.terminal {
		return s.err
	}
	s.seq++
	line := map[string]any{"schema_version": schemaVersion, "seq": s.seq, "ts": s.now().UTC().Format("2006-01-02T15:04:05.000Z"), "type": kind, "command": s.command}
	for key, value := range fields {
		line[key] = value
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	err := enc.Encode(line)
	if err == nil {
		data := escapeEventText(buf.String())
		var n int
		n, err = s.out.Write([]byte(data))
		if err == nil && n != len(data) {
			err = io.ErrShortWrite
		}
		if err == nil {
			if f, ok := s.out.(interface{ Flush() error }); ok {
				err = f.Flush()
			}
		}
	}
	if err != nil {
		s.err = err
		if s.cancel != nil {
			s.cancel()
		}
		return err
	}
	s.terminal = kind == "done" || kind == "error"
	if kind == "start" {
		s.begun = true
	}
	return nil
}

func (s *eventStream) failure() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.err
}

// JSON already escapes C0 and the line separators; additionally escape C1 and all Cf runes.
// Supplementary Cf code points use a surrogate pair so decoding preserves the exact value.
func escapeEventText(text string) string {
	var out strings.Builder
	for _, r := range text {
		if r >= 0x80 && r <= 0x9f || unicode.Is(unicode.Cf, r) || r == 0x2028 || r == 0x2029 {
			if r > 0xffff {
				a, b := utf16.EncodeRune(r)
				fmt.Fprintf(&out, "\\u%04x\\u%04x", a, b)
			} else {
				fmt.Fprintf(&out, "\\u%04x", r)
			}
		} else {
			out.WriteRune(r)
		}
	}
	return out.String()
}

func (s *eventStream) hasStarted() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.begun
}
