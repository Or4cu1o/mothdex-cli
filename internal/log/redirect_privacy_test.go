package log

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Or4cu1o/mothdex-cli/pkg/mothdex"
)

func TestRedirectMetadataUsesAllSinkRedaction(t *testing.T) {
	dir := logDir(t)
	const api = "https://api.internal.example/v1"
	s := startAt(t, 0)
	if err := s.Attach(AttachOptions{Dir: dir, Secrets: []string{api}}); err != nil {
		t.Fatal(err)
	}
	var console bytes.Buffer
	logger, closer, err := New(Options{Level: "debug", File: true, Console: true, Dir: dir, MaxSizeMB: 1, MaxFiles: 1, Stderr: &console, Session: s, Secrets: []string{api}})
	if err != nil {
		t.Fatal(err)
	}
	e := &mothdex.Error{Kind: mothdex.KindUntrustedRedirect, Host: "outside.example", Message: "redirect to outside.example refused; source " + api}
	logger.Error("redirect failed", "target_host", e.Host, "cause", e)
	if err := closer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{console.String(), readFile(t, filepath.Join(dir, FileName)), readFile(t, s.SessionPath()), readFile(t, filepath.Join(dir, LatestName))} {
		if strings.Contains(text, "api.internal.example") || !strings.Contains(text, "outside.example") {
			t.Fatalf("sink privacy regression: %s", text)
		}
	}
	options := s.BundleOptions()
	result, err := Bundle(context.Background(), options)
	if err != nil {
		t.Fatal(err)
	}
	for name, text := range unzip(t, result.Path) {
		if strings.Contains(text, "api.internal.example") {
			t.Fatalf("API host in bundle %s", name)
		}
	}
}
