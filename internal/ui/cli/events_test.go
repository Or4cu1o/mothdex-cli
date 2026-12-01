package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Or4cu1o/mothdex-cli/internal/testutil/fakeclock"
)

type eventWriter struct {
	bytes.Buffer
	writes, flushes    int
	writeErr, flushErr error
	short              bool
	onWrite            func([]byte)
}

func (w *eventWriter) Write(p []byte) (int, error) {
	w.writes++
	if w.writeErr != nil {
		return 0, w.writeErr
	}
	if w.short {
		return len(p) - 1, nil
	}
	n, err := w.Buffer.Write(p)
	if err == nil && w.onWrite != nil {
		w.onWrite(p)
	}
	return n, err
}
func (w *eventWriter) Flush() error { w.flushes++; return w.flushErr }

func decodeEvents(t *testing.T, text string) []map[string]any {
	t.Helper()
	if text == "" || !strings.HasSuffix(text, "\n") {
		t.Fatalf("missing event or final newline: %q", text)
	}
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	out := make([]map[string]any, len(lines))
	for i, line := range lines {
		decoder := json.NewDecoder(strings.NewReader(line))
		if token, err := decoder.Token(); err != nil || token != json.Delim('{') {
			t.Fatal(token, err)
		}
		for _, key := range []string{"schema_version", "seq", "ts", "type"} {
			token, err := decoder.Token()
			if err != nil || token != key {
				t.Fatalf("header order: want %s, got %v (%v)", key, token, err)
			}
			var value any
			if err := decoder.Decode(&value); err != nil {
				t.Fatal(err)
			}
		}
		if err := json.Unmarshal([]byte(line), &out[i]); err != nil {
			t.Fatalf("line %d: %v", i+1, err)
		}
		if out[i]["seq"] != float64(i+1) || out[i]["schema_version"] != float64(1) {
			t.Fatalf("header: %v", out[i])
		}
		ts, err := time.Parse("2006-01-02T15:04:05.000Z", out[i]["ts"].(string))
		if err != nil || ts.Location() != time.UTC {
			t.Fatalf("timestamp: %v %v", out[i], err)
		}
	}
	return out
}

func TestEventLinesSerializeAndEscapeWithoutChangingValues(t *testing.T) {
	clock := fakeclock.New(time.Date(2026, 12, 1, 12, 0, 0, 250000000, time.UTC))
	w := &eventWriter{}
	stream := newEventStream(w, "search", clock.Now, func() {})
	raw := "title\n\x1b\u0085\u202e\u200b\ufeff\u2028\u2029\U000e0001"
	if err := stream.write("start", map[string]any{"query": raw}); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			for range 4 {
				if err := stream.write("warning", map[string]any{"code": "warning", "message": "warning"}); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()
	if err := stream.write("done", map[string]any{"exit_code": 0}); err != nil {
		t.Fatal(err)
	}
	if err := stream.write("warning", nil); err != nil {
		t.Fatal(err)
	}
	events := decodeEvents(t, w.String())
	if len(events) != 10 || w.writes != 10 || w.flushes != 10 {
		t.Fatalf("events=%d writes=%d flushes=%d", len(events), w.writes, w.flushes)
	}
	for _, event := range events {
		if event["ts"] != "2026-12-01T12:00:00.250Z" || event["command"] != "search" {
			t.Fatalf("header: %v", event)
		}
	}
	if events[0]["query"] != raw || events[9]["type"] != "done" {
		t.Fatalf("roundtrip/terminal: %v", events)
	}
	for _, r := range []rune{'\x1b', '\u0085', '\u202e', '\u200b', '\ufeff', '\u2028', '\u2029', '\U000e0001'} {
		if strings.ContainsRune(w.String(), r) {
			t.Fatalf("raw control %U", r)
		}
	}
}

func TestEventWriteFailureCancelsAndPermanentlyStopsOutput(t *testing.T) {
	for _, kind := range []string{"write", "short", "flush"} {
		t.Run(kind, func(t *testing.T) {
			w := &eventWriter{}
			switch kind {
			case "write":
				w.writeErr = io.ErrClosedPipe
			case "short":
				w.short = true
			case "flush":
				w.flushErr = io.ErrClosedPipe
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			stream := newEventStream(w, "download", func() time.Time { return time.Time{} }, cancel)
			if err := stream.write("start", nil); err == nil {
				t.Fatal("write succeeded")
			}
			if !errors.Is(ctx.Err(), context.Canceled) {
				t.Fatal("run not canceled")
			}
			_ = stream.write("error", nil)
			if w.writes != 1 || stream.failure() == nil {
				t.Fatalf("writes=%d failure=%v", w.writes, stream.failure())
			}
		})
	}
}

func TestEncodeEventLineRejectsHeaderFieldsInData(t *testing.T) {
	for _, key := range []string{"schema_version", "seq", "ts", "type", "command"} {
		t.Run(key, func(t *testing.T) {
			line, err := encodeEventLine(eventHeader{}, map[string]any{key: "override"})
			if err == nil || line != nil {
				t.Fatalf("header key %s accepted: %s (%v)", key, line, err)
			}
		})
	}
	// Catalog fields inside the payload are data, even when their names match header keys.
	line, err := encodeEventLine(eventHeader{SchemaVersion: 1}, map[string]any{"data": map[string]any{"type": "Game"}})
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(line, &decoded); err != nil || decoded["data"].(map[string]any)["type"] != "Game" {
		t.Fatal(decoded, err)
	}
}
