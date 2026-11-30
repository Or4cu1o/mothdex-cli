package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Or4cu1o/mothdex-cli/internal/app"
	"github.com/Or4cu1o/mothdex-cli/internal/cache"
	"github.com/Or4cu1o/mothdex-cli/pkg/mothdex"
)

func TestAPIErrorMessagesThroughCLI(t *testing.T) {
	for _, tc := range []struct {
		name                           string
		status                         int
		location, english, human, body string
	}{
		{"upstream", 503, "", "The server had a problem (HTTP 503).", "O servidor teve um problema (HTTP 503).", ""},
		{"external redirect", 302, "https://outside.example/path?token=private", "The server redirected to outside.example, which is not trusted.", "O servidor redirecionou para outside.example, que não é confiável.", ""},
		{"private redirect", 302, "/again", "The server redirected to an untrusted address.", "O servidor redirecionou para um endereço não confiável.", ""},
		{"invalid request", 400, "", "The server rejected the request.", "O servidor recusou a requisição.", ""},
		{"application database error", 200, "", "The server could not complete the request.", "O servidor não conseguiu concluir a requisição.", `{"info":{"error":"DB_ERROR"}}`},
		{"application unknown error", 200, "", "The server could not complete the request.", "O servidor não conseguiu concluir a requisição.", `{"info":{"error":"HTTP_ERROR"}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if tc.location != "" {
					w.Header().Set("Location", tc.location)
				}
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()
			client, err := mothdex.New(mothdex.WithBaseURL(server.URL), mothdex.WithMaxRetries(0))
			if err != nil {
				t.Fatal(err)
			}
			clock := sizeClock{}
			store, err := cache.Open(filepath.Join(t.TempDir(), "cache"), cache.Config{}, clock, nil)
			if err != nil {
				t.Fatal(err)
			}
			svc, err := app.New(app.Options{Client: client, Cache: store, Clock: clock, BaseURL: server.URL})
			if err != nil {
				t.Fatal(err)
			}
			d, _ := helpDeps(t)
			var stdout, stderr bytes.Buffer
			d.Stdout, d.Stderr = &stdout, &stderr
			d.Open = func(context.Context, Globals) (*Session, error) {
				return &Session{Svc: svc, T: d.Translator("pt_br")}, nil
			}
			wantExit := 4
			if tc.status == 400 {
				wantExit = 2
			}
			if code := Execute(context.Background(), d, []string{"--lang", "pt_br", "db-info", "--json", "--verbose"}); code != wantExit {
				t.Fatalf("exit=%d stderr=%s", code, stderr.String())
			}
			var e envelope
			if err := json.Unmarshal(stdout.Bytes(), &e); err != nil {
				t.Fatal(err)
			}
			if e.Error.Message != tc.english || !strings.Contains(stderr.String(), tc.human) {
				t.Fatalf("out=%s stderr=%s", stdout.String(), stderr.String())
			}
			if strings.Contains(stdout.String(), "127.0.0.1") || strings.Contains(stderr.String(), "127.0.0.1") {
				t.Fatal("API hostname exposed")
			}
		})
	}
}
