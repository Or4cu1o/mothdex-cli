package cli

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Or4cu1o/mothdex-cli/internal/app"
	"github.com/Or4cu1o/mothdex-cli/internal/cache"
	"github.com/Or4cu1o/mothdex-cli/pkg/mothdex"
)

type sizeClock struct{}

func (sizeClock) Now() time.Time { return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) }

type sizeAPI struct{ app.APIClient }

func (sizeAPI) Entry(context.Context, string) (mothdex.Entry, error) {
	return mothdex.Entry{Slug: "fixture", Links: []mothdex.Link{
		{Type: "Game", Filename: "small.zip", URL: "https://proxy.mothdex.net/small", Size: 10 << 20},
		{Type: "Game", Filename: "large.zip", URL: "https://proxy.mothdex.net/large", Size: 700 << 20},
	}}, nil
}

type sizeService struct {
	Service
	catalog *app.Service
	t       *testing.T
}

func (s sizeService) Links(ctx context.Context, ref app.Ref, sel app.LinkSelector) ([]app.LinkChoice, error) {
	return s.catalog.Links(ctx, ref, sel)
}
func (s sizeService) Enqueue(context.Context, []app.DownloadRequest) ([]app.JobID, error) {
	s.t.Fatal("download queued after declined confirmation")
	return nil, nil
}

// #124: the API's first link is small, while an actual preference ranks the large
// second link first. The CLI must confirm the size of the link it will download.
func TestSizeConfirmationUsesPreferredLink(t *testing.T) {
	clock := sizeClock{}
	store, err := cache.Open(filepath.Join(t.TempDir(), "cache"), cache.Config{}, clock, nil)
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := app.New(app.Options{Client: sizeAPI{}, Cache: store, Clock: clock, AllowedHosts: []string{"proxy.mothdex.net"}})
	if err != nil {
		t.Fatal(err)
	}
	d, _ := helpDeps(t)
	var out bytes.Buffer
	d.Stdout, d.Stderr = &out, &out
	d.Stdin = strings.NewReader("n\n")
	d.IsTerminal = func(any) bool { return true }
	d.Open = func(context.Context, Globals) (*Session, error) {
		return &Session{Svc: sizeService{catalog: catalog, t: t}, T: d.Translator("en_us"), Confirm: true}, nil
	}
	if code := Execute(context.Background(), d, []string{"download", "fixture", "--prefer", "size=largest"}); code != 130 {
		t.Fatalf("exit %d: %s", code, out.String())
	}
	if !strings.Contains(out.String(), "700.0 MB") || strings.Contains(out.String(), "10.0 MB") {
		t.Fatal(out.String())
	}
}
